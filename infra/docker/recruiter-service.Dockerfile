FROM golang:1.26-alpine AS builder
WORKDIR /build

COPY go.work go.work.sum ./
COPY gen/proto/go/ gen/proto/go/
COPY pkg/ pkg/
COPY services/recruiter-service/ services/recruiter-service/

RUN go build -ldflags="-s -w" -o /recruiter-service ./services/recruiter-service/cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /recruiter-service .
COPY services/recruiter-service/sql/migrations/ sql/migrations/
EXPOSE 8085
USER nobody
CMD ["./recruiter-service"]
