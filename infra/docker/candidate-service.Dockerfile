FROM golang:1.26-alpine AS builder
WORKDIR /build

COPY go.work go.work.sum ./
COPY gen/proto/go/ gen/proto/go/
COPY pkg/ pkg/
COPY services/candidate-service/ services/candidate-service/

RUN go build -ldflags="-s -w" -o /candidate-service ./services/candidate-service/cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /candidate-service .
COPY services/candidate-service/sql/migrations/ sql/migrations/
EXPOSE 8082
USER nobody
CMD ["./candidate-service"]
