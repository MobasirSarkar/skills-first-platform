FROM golang:1.26-alpine AS builder
WORKDIR /build

COPY go.work go.work.sum ./
COPY gen/proto/go/ gen/proto/go/
COPY backend/pkg/ pkg/
COPY backend/services/scoring-service/ services/scoring-service/

RUN go build -ldflags="-s -w" -o /scoring-service ./backend/services/scoring-service/cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /scoring-service .
COPY backend/services/scoring-service/sql/migrations/ sql/migrations/
EXPOSE 8084
USER nobody
CMD ["./scoring-service"]
