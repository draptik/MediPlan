# Build stage
FROM golang:1.26.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /mediplan ./cmd/server

# Run stage
FROM alpine:3.24

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /mediplan .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/static ./static

EXPOSE 8080

CMD ["./mediplan"]
