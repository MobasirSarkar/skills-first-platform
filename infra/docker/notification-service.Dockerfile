FROM golang:1.26-alpine AS builder
WORKDIR /build

COPY go.work go.work.sum ./
COPY gen/proto/go/ gen/proto/go/
COPY backend/pkg/ pkg/
COPY backend/services/notification-service/ services/notification-service/

RUN go build -ldflags="-s -w" -o /notification-service ./backend/services/notification-service/cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /notification-service .
COPY backend/services/notification-service/sql/migrations/ sql/migrations/
EXPOSE 8086
USER nobody
CMD ["./notification-service"]
