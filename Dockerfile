# syntax=docker/dockerfile:1.7

FROM golang:1.26.4-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
RUN --mount=type=cache,target=/go/pkg/mod GOBIN=/out go install github.com/pressly/goose/v3/cmd/goose@v3.24.3
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o /app/hatergotchi ./cmd/bot

FROM alpine:3.23
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /app/hatergotchi /app/hatergotchi
COPY --from=builder /out/goose /usr/local/bin/goose
COPY migrations /app/migrations
ENTRYPOINT ["sh", "-c", "goose -dir /app/migrations postgres \"postgres://$DB_HOST:$DB_PORT/$DB_NAME?sslmode=$DB_SSLMODE\" up > /tmp/goose.log 2>&1 || { cat /tmp/goose.log >&2; exit 1; }; echo 'Миграции PostgreSQL применены'; exec /app/hatergotchi"]
