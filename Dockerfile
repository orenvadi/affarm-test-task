FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

RUN CGO_ENABLED=0 go build -ldflags="-w -s" -o /crypto-tracker ./cmd/api

FROM alpine:latest

LABEL org.opencontainers.image.source="https://your-repo-url-here"

WORKDIR /
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

COPY --from=builder /go/bin/goose /usr/local/bin/
COPY --from=builder /app/internal/db/migrations /migrations

COPY --from=builder /crypto-tracker /crypto-tracker

COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

USER appuser

EXPOSE 8080

ENTRYPOINT ["/docker-entrypoint.sh"]
