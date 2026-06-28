FROM golang:1.26-alpine AS builder
WORKDIR /build

COPY go.work go.work.sum ./
COPY gen/proto/go/ gen/proto/go/
COPY backend/pkg/ pkg/
COPY backend/services/assessment-service/ services/assessment-service/

RUN go build -ldflags="-s -w" -o /assessment-service ./backend/services/assessment-service/cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /assessment-service .
COPY backend/services/assessment-service/sql/migrations/ sql/migrations/
EXPOSE 8083
USER nobody
CMD ["./assessment-service"]
