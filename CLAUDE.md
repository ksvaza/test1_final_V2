# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

School assignment (task log in `plans/Eklases_uzd.txt`, in Latvian): a web API that receives sensor readings, stores them in MySQL, exposes an endpoint to select data by date range, and runs as a Docker container. It is a Go port of the teacher's Flask reference repo `ArtuursK/flask-demo-12-2026` (`app2.py`) — keep endpoint paths, query-parameter names, table and column names compatible with it. Identifiers and log text are partly Latvian.

## Commands

```bash
go run ./cmd/test1_final_V2          # run the server (needs MySQL, see DB_DSN below)
go build ./...
go vet ./...
go test ./...
go test ./internal/api -run TestFilterData   # single test
docker compose up --build            # MySQL (datubaze2, host port 3308) + app on :5000
docker compose up -d datubaze2       # only MySQL, then `go run` against localhost:3308
```

Config via env: `DB_DSN` (default `root:root@tcp(localhost:3308)/mydb?parseTime=true` — `parseTime=true` is required) and `PORT` (default `5000`).

## Architecture

- **Layout:** standard Go project layout. Entry point is `cmd/test1_final_V2/main.go` (config, DB wait-and-retry, migration, graceful shutdown). Don't put a `main.go` at the repo root.
- `internal/api`: HTTP handlers on Go 1.22+ method-pattern `ServeMux`. Depends on a small `Store` interface so tests use a fake store; there are no DB integration tests.
  - `POST /sensor/data` — body is a JSON object of sensor name → number (`{"light": 410.05, "temperature": 21.57}`); each key becomes one row.
  - `GET /filter/data?datums_no=…&datums_lidz=…` — inclusive range, dates like `2026-11-06 11:22:00` (also `T`-separated or date-only); returns a JSON array.
- `internal/sensor`: MySQL store. Table `sensoru_dati(id, sensora_nosaukums, merijums, datums)` is created on startup with `CREATE TABLE IF NOT EXISTS`; `datums` defaults to `CURRENT_TIMESTAMP`. Times are interpreted in UTC (driver default `loc=UTC`, MySQL container default time zone).
- **Delivery:** multi-stage `Dockerfile` (static binary on distroless). `.github/workflows/main.yml` runs vet/tests, then builds and pushes the image to `ghcr.io/<owner>/<repo>` on pushes to `main`, mirroring the teacher's workflow.
- The MySQL server at `10.152.33.88:3307` is shared (other people's databases on it) and has no `mydb`/`test` database — don't create databases or write test data there without asking.
