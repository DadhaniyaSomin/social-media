# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

# Runtime stage
FROM alpine:3.21

RUN adduser -D -H appuser
USER appuser

COPY --from=builder /bin/api /usr/local/bin/api

ENV ADDR=:8000
EXPOSE 8000

ENTRYPOINT ["/usr/local/bin/api"]
