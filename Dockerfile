# Build stage
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder

WORKDIR /app

ARG VERSION=dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-X github.com/draptik/mediplan/internal/version.Version=${VERSION}" \
    -o /mediplan ./cmd/server

# Run stage
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

# apk upgrade pulls Alpine security fixes released after the pinned base image
# (publish.yml's Trivy scan blocks a release on fixable HIGH/CRITICAL CVEs).
RUN apk --no-cache upgrade \
    && apk --no-cache add ca-certificates tzdata \
    && addgroup -S -g 10001 mediplan \
    && adduser -S -u 10001 -G mediplan -H mediplan

WORKDIR /app

COPY --from=builder /mediplan .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/static ./static

EXPOSE 8080

USER 10001:10001

CMD ["./mediplan"]
