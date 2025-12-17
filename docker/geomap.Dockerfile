FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git protoc bash

WORKDIR /app

RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest \
    && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

ENV PATH="$PATH:$(go env GOPATH)/bin"

COPY src/go.mod src/go.sum ./

RUN go mod download

COPY src/cmd/geomap ./cmd/geomap
COPY src/internal/services/geomap ./internal/services/geomap
COPY src/internal/transport/grpc/geomap ./internal/transport/grpc/geomap

COPY src/internal/transport/grpc/interceptor ./internal/transport/grpc/interceptor

COPY src/internal/transport/kafka/config ./internal/transport/kafka/config
COPY src/internal/transport/kafka/events ./internal/transport/kafka/events
COPY src/internal/transport/kafka/consumer.go ./internal/transport/kafka/consumer.go
COPY src/internal/transport/kafka/geomap ./internal/transport/kafka/geomap

COPY src/pkg/api/proto/scooter ./pkg/api/proto/scooter
COPY src/pkg/api/proto/rating ./pkg/api/proto/rating

COPY src/pkg/api/proto/geomap ./pkg/api/proto/geomap
COPY src/pkg/cache ./pkg/cache
COPY src/pkg/logger ./pkg/logger
COPY src/pkg/database ./pkg/database

COPY config/geomap/.env /app/config/.env

RUN protoc -I . \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    pkg/api/proto/rating/rating.proto

RUN protoc -I . \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    pkg/api/proto/scooter/scooterService.proto

RUN protoc -I . \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    pkg/api/proto/geomap/geomap.proto

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/bin/geomap \
    ./cmd/geomap/main.go


FROM alpine:latest

RUN addgroup -g 1000 appuser && adduser -D -u 1000 -G appuser appuser

WORKDIR /app

COPY --from=builder /app/bin/geomap /app/geomap

COPY --from=builder /app/config/.env /app/config/.env

USER appuser

CMD ["/app/geomap", "-env", "/app/config/.env"]