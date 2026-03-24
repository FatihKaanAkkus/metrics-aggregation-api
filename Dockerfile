# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /metrics-aggregation-api ./cmd/server

# Runtime stage
FROM alpine:3.19

RUN adduser -D -g '' appuser

WORKDIR /app

COPY --from=builder /metrics-aggregation-api /app/metrics-aggregation-api

USER appuser

ENV PORT="3333"

EXPOSE 3333

ENTRYPOINT ["/app/metrics-aggregation-api"]
