# Stage 1: Build Mediova with GoVex
FROM golang:1.24-bookworm AS builder

WORKDIR /src

# Install latest govex CLI from GoVex (ARG invalidates Depot cache when updated)
ARG GOVEX_REF=master
ARG GOVEX_CACHEBUST=1
RUN go install github.com/newoxanamerym/GoVex/cmd/govex@${GOVEX_REF}

COPY . .

# Remove local go.work / .gox if present, install icons package, then build
RUN rm -rf .gox go.work go.work.sum \
    && (govex install || (mkdir -p .gox/pkg && git clone --depth 1 --branch v0.1.1 https://github.com/newoxanamerym/govex-icons.git .gox/pkg/govex-icons-91f393a1@v0.1.1)) \
    && govex build -o /mediova

# Stage 2: Minimal runtime with ffmpeg, yt-dlp, and optional local Redis
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    curl \
    ffmpeg \
    python3 \
    redis-server \
    unzip \
    && curl -fsSL https://github.com/denoland/deno/releases/latest/download/deno-x86_64-unknown-linux-gnu.zip -o /tmp/deno.zip \
    && unzip -q /tmp/deno.zip -d /usr/local/bin \
    && rm -f /tmp/deno.zip \
    && chmod a+rx /usr/local/bin/deno \
    && apt-get purge -y --auto-remove unzip \
    && curl -fsSL https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp -o /usr/local/bin/yt-dlp \
    && chmod a+rx /usr/local/bin/yt-dlp \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /mediova /app/mediova
RUN chmod +x /app/mediova

ENV DOCKER_ENV=true
ENV PORT=8080
EXPOSE 8080

# Uses external REDIS_URL if provided (e.g. Upstash/Pxxl), otherwise starts local Redis
CMD ["sh", "-c", "if [ -z \"$REDIS_URL\" ]; then redis-server --daemonize yes; export REDIS_URL=redis://127.0.0.1:6379; fi && exec /app/mediova"]
