# Multi-stage Dockerfile for blog.thein3rovert.dev (Go single-binary server)

# ---- Build Stage ----
FROM golang:1.24.6-alpine AS builder
WORKDIR /app

RUN apk add --no-cache curl ca-certificates libstdc++ libgcc

# Install templ matching go.mod + Tailwind CSS v4 standalone CLI
RUN go install github.com/a-h/templ/cmd/templ@v0.3.943
RUN curl -fsSL https://github.com/tailwindlabs/tailwindcss/releases/download/v4.1.12/tailwindcss-linux-x64-musl -o /usr/local/bin/tailwindcss \
    && chmod +x /usr/local/bin/tailwindcss

COPY go.mod go.sum ./
RUN go mod download

COPY assets ./assets
COPY cmd ./cmd
COPY content ./content
COPY internal ./internal
COPY styles ./styles
COPY ui ./ui

RUN templ generate \
    && mkdir -p assets/static/css \
    && tailwindcss -i styles/tailwind.css -o assets/static/css/site.css --minify \
    && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /site ./cmd/site

# ---- Runtime Stage ----
FROM alpine:3.21 AS runtime
RUN apk add --no-cache ca-certificates tzdata libcap \
    && adduser -D -u 1000 site

COPY --from=builder /site /usr/local/bin/site
RUN setcap cap_net_bind_service=+ep /usr/local/bin/site

USER site
ENV SITE_ADDR=:80
EXPOSE 80

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:80/healthz || exit 1

ENTRYPOINT ["/usr/local/bin/site"]
CMD ["-mode", "serve"]
