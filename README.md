# Mediova

> Full-stack video, audio, captions, and photo downloader built in pure Go with **[GoVex](https://github.com/newoxanamerym/GoVex)**.

Repository: https://github.com/newoxanamerym/Mediova

## Features

- **Video, Audio, Captions & Photos**: Download videos, extract/convert audio (MP3 / M4A), fetch SRT captions, or download photo posts & carousels (individual or ZIP).
- **Time-Range Clipping & GIF Export**: Trim any video or audio to a custom start/end range, preview YouTube clips, or export short clips (≤ 15s) as looped GIFs.
- **100% GoVex UI**: Server-driven reactive UI over WebSockets (`/_gox/ws`), typed Go styles (`core/theme/styles.go`), `flow` Dark/Light theme store (`core/store/theme.go`), and Lucide icons via `govex-icons`.
- **Background Jobs & Streaming**: Concurrent-capped downloads with live progress, cancellation, disk caps, TTL cleanup, and resumable `/download/file` streaming.
- **Optional Telegram Bot**: Share the same lookup cache and download queue via `TELEGRAM_BOT_TOKEN`.

## Requirements

- **Go** 1.24+
- **GoVex CLI** (`govex`)
- **yt-dlp**
- **gallery-dl** (for photo posts/carousels)
- **ffmpeg**
- **Redis** (`REDIS_URL`, defaults to `redis://localhost:6379`)

## Getting Started

```bash
cp .env.example .env
govex dev
```

Or build a single production binary:

```bash
govex build -o mediova
./mediova
```

## Inspiration & Credits

**Mediova** is inspired by and adapted from **[SaveIt](https://github.com/samueltuoyo15/SaveIt)** by [Samuel Tuoyo](https://github.com/samueltuoyo15).  
The backend media extraction (`yt-dlp`, `gallery-dl`, `ffmpeg`, background job queue, Redis cache, and optional Telegram bot) builds on SaveIt's architecture, while the entire web UI, state management, theming, and icons are written with **GoVex** (`.gox` components, `flow` state, `govex/styles`, and `govex-icons`) compiled into a single Go binary.

## Disclaimer

Mediova is provided as-is for personal use with content you own or have permission to download. By submitting a link and downloading media, you accept full responsibility for complying with copyright laws, platform terms of service, and applicable regulations. The author assumes no liability for how downloaded media is used.
