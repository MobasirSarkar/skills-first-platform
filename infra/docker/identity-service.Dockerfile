FROM golang:1.26-alpine AS builder
WORKDIR /build

COPY go.work go.work.sum ./
COPY gen/proto/go/ gen/proto/go/
COPY backend/pkg/ pkg/
COPY backend/services/identity-service/ services/identity-service/

RUN go build -ldflags="-s -w" -o /identity-service ./backend/services/identity-service/cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /identity-service .
COPY backend/services/identity-service/sql/migrations/ sql/migrations/
EXPOSE 8081
USER nobody
CMD ["./identity-service"]
