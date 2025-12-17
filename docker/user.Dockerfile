FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git protoc bash

WORKDIR /app

RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest \
    && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

ENV PATH="$PATH:$(go env GOPATH)/bin"

COPY src/go.mod src/go.sum ./

RUN go mod download

COPY src/cmd/user ./cmd/user
COPY src/internal/services/user ./internal/services/user
COPY src/internal/repositories/user ./internal/repositories/user
COPY src/internal/transport/grpc/user ./internal/transport/grpc/user

COPY src/internal/transport/grpc/interceptor ./internal/transport/grpc/interceptor

COPY src/pkg/api/proto/user ./pkg/api/proto/user
COPY src/pkg/cache ./pkg/cache
COPY src/pkg/logger ./pkg/logger
COPY src/pkg/database ./pkg/database

COPY config/user/.env /app/config/.env

RUN protoc -I . \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    pkg/api/proto/user/userService.proto

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/bin/user \
    ./cmd/user/main.go


FROM alpine:latest

RUN addgroup -g 1000 appuser && adduser -D -u 1000 -G appuser appuser

WORKDIR /app

COPY --from=builder /app/bin/user /app/user

COPY --from=builder /app/config/.env /app/config/.env

USER appuser

CMD ["/app/user", "-env", "/app/config/.env"]