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
docker compose up --build            # app on :5000 + Grafana on :3000 (admin/admin), both using the existing DB server
docker compose --profile local-db up -d datubaze2   # optional local MySQL (host port 3308, db mydb)
```

Config via env: `DB_DSN` (default `root:root@tcp(10.152.33.88:3307)/jacobsDB?parseTime=true` — `parseTime=true` is required) and `PORT` (default `5000`).

## Architecture

- **Layout:** standard Go project layout. Entry point is `cmd/test1_final_V2/main.go` (config, DB wait-and-retry, migration, graceful shutdown). Don't put a `main.go` at the repo root.
- `internal/api`: HTTP handlers on Go 1.22+ method-pattern `ServeMux`. Depends on a small `Store` interface so tests use a fake store; there are no DB integration tests.
  - `POST /sensor/data` — body is a JSON object of sensor name → number (`{"light": 410.05, "temperature": 21.57}`); each key becomes one row.
  - `GET /filter/data?datums_no=…&datums_lidz=…` — inclusive range, dates like `2026-11-06 11:22:00` (also `T`-separated or date-only); returns a JSON array.
- `internal/sensor`: MySQL store. Table `sensoru_dati(id, sensora_nosaukums, merijums, datums)` is created on startup with `CREATE TABLE IF NOT EXISTS`; `datums` is set explicitly from the app's clock on insert (UTC) — don't rely on MySQL's `CURRENT_TIMESTAMP`, the shared server's clock was found ~7 days behind. Times are interpreted in UTC (driver default `loc=UTC`; server `time_zone` is `SYSTEM` = UTC).
- **Grafana:** provisioned from `grafana/` — data source `sensor-mysql` (jacobsDB) and dashboard `grafana/dashboards/sensors.json` (one repeated time-series panel per sensor via the `$sensor` variable, plus a latest-value stat). Edit the JSON file to change the dashboard; DB connection details there must match `DB_DSN`.
- **Delivery:** multi-stage `Dockerfile` (static binary on distroless). `.github/workflows/main.yml` runs vet/tests, then builds and pushes the image to `ghcr.io/<owner>/<repo>` on pushes to `main`, mirroring the teacher's workflow.
- **Database:** the app uses `sensoru_dati` in the existing `jacobsDB` database on `10.152.33.88:3307` (user's choice). That server also hosts unrelated databases — never modify other tables, and clean up any test rows you insert.
