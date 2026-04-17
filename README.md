# StreamForge (Go + Gin + FFmpeg + Redis + Postgres)

Cloudflare-Stream-inspired video platform with:

- VOD upload API
- background transcoding workers
- adaptive HLS output (`master.m3u8` + renditions)
- React TypeScript frontend with TanStack Router

## Tech

- Backend: Go 1.23, Gin, GORM, JWT
- Queue: Asynq + Redis
- DB: PostgreSQL
- Transcoding: FFmpeg + ffprobe
- Frontend: React 19, Vite, TanStack Router, React Query, hls.js
- Runtime: Docker Compose

## Architecture

1. Client uploads video to `/v1/videos/upload`
2. API stores raw source path + metadata in Postgres
3. API enqueues `video:transcode` job in Redis
4. Worker runs ffprobe + ffmpeg to create adaptive HLS + thumbnail
5. Worker updates DB status to `ready` with stream URLs
6. Frontend polls status and plays HLS when ready

Video statuses:

- `uploaded`
- `queued`
- `processing`
- `ready`
- `failed`

## Project Layout

- `cmd/api/main.go` API bootstrap
- `cmd/worker/main.go` worker bootstrap
- `internal/server` Gin routes
- `internal/handlers` HTTP handlers
- `internal/services` business logic
- `internal/transcode` FFmpeg pipeline
- `internal/queue` Asynq tasks/client
- `internal/repo` GORM repositories
- `internal/models` database models
- `frontend` React app

## Quick Start

1. Copy env:

```bash
cp .env.example .env
```

2. Start everything:

```bash
docker compose up --build
```

3. Open:

- Frontend: `http://localhost:5173`
- API health: `http://localhost:8080/v1/healthz`

## Local (without Docker)

You need local Postgres, Redis, FFmpeg installed.

Backend:

```bash
go run ./cmd/api
go run ./cmd/worker
```

Frontend:

```bash
cd frontend
npm install
npm run dev
```

## API Endpoints

- `POST /v1/auth/register`
- `POST /v1/auth/login`
- `GET /v1/auth/me`
- `POST /v1/videos/upload` (multipart form: `video`, optional `title`)
- `GET /v1/videos`
- `GET /v1/videos/:id`
- `GET /v1/videos/:id/status`
- `GET /v1/stream/:id/master.m3u8`
- `GET /v1/stream/:id/thumbnail.jpg`
- `GET /v1/stream/:id/*filepath`

## Notes

- Current storage is local filesystem mounted at `/app/media` in containers.
- `AutoMigrate` is used for schema bootstrapping.
- Upload validation currently accepts: `.mp4`, `.mov`, `.mkv`, `.webm`, `.avi`.
- For production, replace default JWT secret and add hardened auth controls.
