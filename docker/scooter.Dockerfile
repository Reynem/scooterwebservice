FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git protoc bash

WORKDIR /app

RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest \
    && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

ENV PATH="$PATH:$(go env GOPATH)/bin"

COPY src/go.mod src/go.sum ./

RUN go mod download

COPY src/cmd/scooter ./cmd/scooter
COPY src/internal/services/scooter ./internal/services/scooter
COPY src/internal/repositories/scooter ./internal/repositories/scooter
COPY src/internal/transport/grpc/scooter ./internal/transport/grpc/scooter

COPY src/internal/transport/kafka/config ./internal/transport/kafka/config
COPY src/internal/transport/kafka/events ./internal/transport/kafka/events
COPY src/internal/transport/kafka/consumer.go ./internal/transport/kafka/consumer.go
COPY src/internal/transport/kafka/scooter ./internal/transport/kafka/scooter

COPY src/internal/transport/grpc/interceptor ./internal/transport/grpc/interceptor

COPY src/pkg/api/proto/scooter ./pkg/api/proto/scooter
COPY src/pkg/cache ./pkg/cache
COPY src/pkg/logger ./pkg/logger
COPY src/pkg/database ./pkg/database

COPY config/scooter/.env /app/config/.env


RUN protoc -I . \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    pkg/api/proto/scooter/scooterService.proto

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/bin/scooter \
    ./cmd/scooter/main.go


FROM alpine:latest

RUN addgroup -g 1000 appuser && adduser -D -u 1000 -G appuser appuser

WORKDIR /app

COPY --from=builder /app/bin/scooter /app/scooter

COPY --from=builder /app/config/.env /app/config/.env

USER appuser

CMD ["/app/scooter", "-env", "/app/config/.env"]