FROM golang:1.27-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/wa-auto ./cmd/wa-auto

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -h /app appuser

WORKDIR /app
COPY --from=builder /out/wa-auto /usr/local/bin/wa-auto
COPY knowledge/ ./knowledge/
COPY .env.example ./.env.example

RUN mkdir -p /app/auth_info /app/logs && chown -R appuser:appuser /app
USER appuser

VOLUME ["/app/auth_info", "/app/logs", "/app/knowledge"]

ENTRYPOINT ["wa-auto"]
CMD ["bot"]
