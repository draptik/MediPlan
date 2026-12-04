# Build stage
FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS builder

WORKDIR /app

ARG VERSION=dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-X github.com/draptik/mediplan/internal/version.Version=${VERSION}" \
    -o /mediplan ./cmd/server

# Run stage
FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf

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
