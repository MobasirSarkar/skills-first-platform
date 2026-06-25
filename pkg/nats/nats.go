// Package nats provides JetStream publisher and consumer helpers.
// All Protobuf event payloads are marshalled/unmarshalled here.
package nats

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"google.golang.org/protobuf/proto"
)

const (
	defaultConnectTimeout = 5 * time.Second
	defaultMaxReconnects  = 5
	defaultReconnectWait  = 2 * time.Second
	defaultAckWait        = 30 * time.Second
	defaultMaxDeliver     = 3
)

// Config holds NATS connection parameters.
type Config struct {
	URL            string
	ConnectTimeout time.Duration
	MaxReconnects  int
	ReconnectWait  time.Duration
}

// DefaultConfig returns sane defaults.
func DefaultConfig(url string) Config {
	return Config{
		URL:            url,
		ConnectTimeout: defaultConnectTimeout,
		MaxReconnects:  defaultMaxReconnects,
		ReconnectWait:  defaultReconnectWait,
	}
}

// Connect establishes a NATS connection.
// The caller must call nc.Close() when done.
func Connect(cfg Config) (*nats.Conn, error) {
	if cfg.URL == "" {
		return nil, fmt.Errorf("nats.Connect: URL must not be empty")
	}
	nc, err := nats.Connect(cfg.URL,
		nats.Timeout(cfg.ConnectTimeout),
		nats.MaxReconnects(cfg.MaxReconnects),
		nats.ReconnectWait(cfg.ReconnectWait),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			if err != nil {
				_ = err // caller observes via JetStream publish errors
			}
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("nats.Connect: %w", err)
	}
	return nc, nil
}

// StreamConfig returns a sensible JetStream stream config for a given stream name and subjects.
func StreamConfig(name string, subjects []string) jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:       name,
		Subjects:   subjects,
		Retention:  jetstream.LimitsPolicy,
		Storage:    jetstream.FileStorage,
		Replicas:   1,
		MaxAge:     7 * 24 * time.Hour,
		Duplicates: 5 * time.Minute,
	}
}

// EnsureStream creates the stream if it doesn't exist, or updates it if the config changed.
func EnsureStream(ctx context.Context, js jetstream.JetStream, cfg jetstream.StreamConfig) error {
	_, err := js.CreateOrUpdateStream(ctx, cfg)
	if err != nil {
		return fmt.Errorf("nats.EnsureStream %q: %w", cfg.Name, err)
	}
	return nil
}

// Publisher publishes Protobuf messages to a JetStream subject.
type Publisher struct {
	js jetstream.JetStream
}

// NewPublisher creates a Publisher backed by a JetStream context.
func NewPublisher(nc *nats.Conn) (*Publisher, error) {
	if nc == nil {
		return nil, fmt.Errorf("nats.NewPublisher: conn must not be nil")
	}
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, fmt.Errorf("nats.NewPublisher: create jetstream: %w", err)
	}
	return &Publisher{js: js}, nil
}

// Publish marshals msg and publishes it to subject.
// Returns an error if marshalling fails or the publish is rejected.
func (p *Publisher) Publish(ctx context.Context, subject string, msg proto.Message) error {
	data, err := proto.Marshal(msg)
	if err != nil {
		return fmt.Errorf("nats.Publish: marshal %T: %w", msg, err)
	}
	if _, err := p.js.Publish(ctx, subject, data); err != nil {
		return fmt.Errorf("nats.Publish: subject %q: %w", subject, err)
	}
	return nil
}

// ConsumerConfig returns a push-based durable consumer config for the given
// stream and consumer name.
func ConsumerConfig(streamName, consumerName string) jetstream.ConsumerConfig {
	return jetstream.ConsumerConfig{
		Durable:       consumerName,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       defaultAckWait,
		MaxDeliver:    defaultMaxDeliver,
		FilterSubject: "",
	}
}

// HandlerFunc processes a single JetStream message.
// Returning an error causes the message to be NAK'd (redelivered up to MaxDeliver times).
type HandlerFunc[T proto.Message] func(ctx context.Context, msg T) error

// Consume creates a durable consumer on js for streamName+consumerName+subject,
// then calls handler for each received message after unmarshalling it into a T.
// Consume blocks until ctx is cancelled.
func Consume[T proto.Message](
	ctx context.Context,
	js jetstream.JetStream,
	streamName, consumerName, subject string,
	newT func() T,
	handler HandlerFunc[T],
) error {
	cfg := ConsumerConfig(streamName, consumerName)
	cfg.FilterSubject = subject

	con, err := js.CreateOrUpdateConsumer(ctx, streamName, cfg)
	if err != nil {
		return fmt.Errorf("nats.Consume: create consumer %q: %w", consumerName, err)
	}

	msgs, err := con.Messages(jetstream.PullMaxMessages(1))
	if err != nil {
		return fmt.Errorf("nats.Consume: start pull: %w", err)
	}
	defer msgs.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		raw, err := msgs.Next()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("nats.Consume: fetch: %w", err)
		}

		msg := newT()
		if err := proto.Unmarshal(raw.Data(), msg); err != nil {
			_ = raw.Nak()
			continue
		}

		if err := handler(ctx, msg); err != nil {
			_ = raw.NakWithDelay(defaultAckWait)
			continue
		}
		_ = raw.Ack()
	}
}
