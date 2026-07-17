FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/mailbox-api ./cmd/server

FROM alpine:3.22

RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/mailbox-api /app/mailbox-api
COPY --from=builder /src/db/migrations /app/db/migrations

USER app

EXPOSE 8080

ENTRYPOINT ["/app/mailbox-api"]
