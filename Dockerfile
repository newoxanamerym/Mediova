# Stage 1: Build Mediova with GoVex
FROM golang:1.24-bookworm AS builder

WORKDIR /src

# Install govex CLI from GoVex repository
RUN go install github.com/newoxanamerym/GoVex/cmd/govex@latest

COPY . .

# Remove local go.work / .gox if present so govex generates a clean container build
RUN rm -rf .gox go.work go.work.sum \
    && govex install \
    && govex build -o /mediova

# Stage 2: Minimal runtime with ffmpeg, yt-dlp, and optional local Redis
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    curl \
    ffmpeg \
    python3 \
    redis-server \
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
