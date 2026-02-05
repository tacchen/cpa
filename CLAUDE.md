# Project Guide

## Commands
- **Backend Run**: `go run cmd/server/main.go`
- **Backend Test**: `go test ./...`
- **Backend Build**: `go build -o server cmd/server/main.go`
- **Frontend Install**: `cd web && npm install`
- **Frontend Dev**: `cd web && npm run dev`
- **Frontend Build**: `cd web && npm run build`
- **Docs Generate**: `swag init -g cmd/server/main.go -o docs`

## Code Style Guidelines
- **Go**: Standard `gofmt` style.
- **Frontend**: Vue 3 with Composition API (implied by setup script syntax if used, otherwise standard Vue 3).
- **Indentation**: 
  - Go: Tabs
  - Frontend: 2 spaces

## Architecture
- **Backend**: Go + Gin + GORM (PostgreSQL)
  - `cmd/server`: Application entry point
  - `internal/api`: HTTP handlers and routing
  - `internal/model`: Data structures
  - `internal/service`: Business logic (RSS fetching, etc.)
  - `internal/task`: Background tasks (Cron)
- **Frontend**: Vue 3 + Vite + Ant Design Vue
