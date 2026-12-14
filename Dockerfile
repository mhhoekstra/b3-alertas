FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /b3-alertas .
FROM alpine:3.21
RUN apk add --no-cache ca-certificates
RUN adduser -D -H appuser && mkdir -p /data && chown appuser:appuser /data
COPY --from=builder /b3-alertas /usr/local/bin/b3-alertas
USER appuser
ENTRYPOINT ["/usr/local/bin/b3-alertas"]
CMD ["-db", "/data/b3-alertas.db"]
