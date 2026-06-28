FROM golang:1.26-alpine AS builder
WORKDIR /build

COPY go.work go.work.sum ./
COPY gen/proto/go/ gen/proto/go/
COPY backend/pkg/ pkg/
COPY backend/services/recruiter-service/ services/recruiter-service/

RUN go build -ldflags="-s -w" -o /recruiter-service ./backend/services/recruiter-service/cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /recruiter-service .
COPY backend/services/recruiter-service/sql/migrations/ sql/migrations/
EXPOSE 8085
USER nobody
CMD ["./recruiter-service"]
