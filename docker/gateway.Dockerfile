FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git protoc bash curl

WORKDIR /app

RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest \
    && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

ENV PATH="$PATH:$(go env GOPATH)/bin"

RUN mkdir -p /usr/local/include/google/protobuf \
    && curl -L https://github.com/protocolbuffers/protobuf/releases/download/v26.0/protobuf-26.0.tar.gz | tar -xz \
    && cp -R protobuf-26.0/src/google/protobuf /usr/local/include/google/

COPY src/go.mod src/go.sum ./

RUN go mod download

COPY src/cmd/gateway ./cmd/gateway
COPY src/internal/services/gateway ./internal/services/gateway
COPY src/internal/transport/http/gateway ./internal/transport/http/gateway

COPY src/internal/transport/grpc/gateway/client/ ./internal/transport/grpc/gateway/client

COPY src/internal/transport/grpc/interceptor ./internal/transport/grpc/interceptor

#COPY src/internal/transport/kafka/config ./internal/transport/kafka/config
#COPY src/internal/transport/kafka/events ./internal/transport/kafka/events
#COPY src/internal/transport/kafka/consumer.go ./internal/transport/kafka/consumer.go
#COPY src/internal/transport/kafka/gateway ./internal/transport/kafka/gateway

COPY src/pkg/api/proto/rental ./pkg/api/proto/rental

COPY src/pkg/api/proto/user ./pkg/api/proto/user

COPY src/pkg/api/proto/geomap ./pkg/api/proto/geomap

COPY src/pkg/cache ./pkg/cache
COPY src/pkg/logger ./pkg/logger
COPY src/pkg/database ./pkg/database
COPY src/pkg/failover ./pkg/failover

COPY config/gateway/.env /app/config/.env

RUN protoc -I . -I /usr/local/include \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    pkg/api/proto/geomap/geomap.proto

RUN protoc -I . -I /usr/local/include \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    pkg/api/proto/rental/rental.proto

RUN protoc -I . \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    pkg/api/proto/user/userService.proto

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/bin/gateway \
    ./cmd/gateway/main.go


FROM alpine:latest

RUN addgroup -g 1000 appuser && adduser -D -u 1000 -G appuser appuser

WORKDIR /app

COPY --from=builder /app/bin/gateway /app/gateway

COPY --from=builder /app/config/.env /app/config/.env

USER appuser

CMD ["/app/gateway", "-env", "/app/config/.env"]