# syntax=docker/dockerfile:1

# Build the GHP CLI, compile the styles and build the application binary.
FROM golang:1.27-alpine AS builder
RUN apk add --no-cache git nodejs npm

# The installed GHP releases predate <go:require>/<go:methods>; build from source.
# The patch applies GHP PR #117 until it is merged upstream.
WORKDIR /tmp/ghp
RUN git clone --depth 1 https://github.com/GHP-GoLang-Framework/ghp.git .
COPY docker/ghp-route-alias.patch /tmp/ghp-route-alias.patch
RUN if git apply --check /tmp/ghp-route-alias.patch 2>/dev/null; then git apply /tmp/ghp-route-alias.patch; fi
RUN CGO_ENABLED=0 go build -o /usr/local/bin/ghp ./src/cmd

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund && npm run build:css
RUN CGO_ENABLED=0 sh -c 'printf "\n" | ghp build -p . -e app -o /out/app'

# Runtime: configuration comes exclusively from .env through Docker Compose.
FROM alpine:3.22
RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app \
    && mkdir -p /app/storage/uploads \
    && chown -R app:app /app/storage
WORKDIR /app
COPY --from=builder /out/app /app/app
COPY --chown=app:app app/public /app/public
COPY --chown=app:app internal/infrastructure/persistence/postgres/migrations /app/migrations
USER app
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD wget -q -O- "http://127.0.0.1:${APP_PORT:-3000}/healthz" >/dev/null || exit 1
ENTRYPOINT ["/app/app"]
