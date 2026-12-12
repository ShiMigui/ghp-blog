# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS ghp-builder
RUN apk add --no-cache git
WORKDIR /src/ghp
RUN git clone --depth 1 https://github.com/GHP-GoLang-Framework/ghp.git .
# GHP PR #117 fixes colliding package-name imports in generated routes.
# Apply the local patch until that fix is merged upstream.
COPY docker/ghp-route-alias.patch /tmp/ghp-route-alias.patch
RUN if git apply --check /tmp/ghp-route-alias.patch 2>/dev/null; then git apply /tmp/ghp-route-alias.patch; fi
RUN CGO_ENABLED=0 go build -o /usr/local/bin/ghp ./src/cmd

FROM node:22-alpine AS css-builder
WORKDIR /assets
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY styles ./styles
RUN npm run build:css

FROM golang:1.27-alpine AS app-builder
ENV CGO_ENABLED=0
COPY --from=ghp-builder /usr/local/bin/ghp /usr/local/bin/ghp
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=css-builder /assets/app/public/css/style.css /src/app/public/css/style.css
RUN printf '\n' | ghp build -p . -e app -o /out/app

FROM alpine:3.22
RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app
WORKDIR /app
COPY --from=app-builder /out/app /app/app
COPY --chown=app:app app/public /app/public
COPY --chown=app:app internal/infrastructure/persistence/postgres/migrations /app/migrations
RUN mkdir -p /app/storage/uploads && chown -R app:app /app/storage
USER app
ENV APP_ENV=production \
    APP_PORT=3000 \
    PUBLIC_PATH=/app/public \
    MIGRATIONS_PATH=/app/migrations \
    STORAGE_PATH=/app/storage/uploads
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD wget -q -O- http://127.0.0.1:3000/healthz >/dev/null || exit 1
ENTRYPOINT ["/app/app"]
