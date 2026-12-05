# siloarr

Silo Server plugin that shows upcoming TV episodes and movies from **Sonarr** and **Radarr** in a dedicated calendar inside the Silo app.

Silo’s main library calendar only reflects metadata already in your catalog. This plugin reads each *arr instance’s own calendar API and presents a combined view under **Apps → Siloarr**.

## Features

- **Sonarr & Radarr** — one or more instances each (legacy single-instance config still works; add extras via **Additional Sonarr/Radarr instances** JSON)
- **Sonarr v5** — auto-detects version and uses `/api/v5` when appropriate
- **Calendar** — TV uses local `airDate` for grouping and shows local air time from `airDateUtc`; movies appear on each in-range release date (cinema / digital / physical)
- **Filters** — TV vs movies; downloaded / missing / downloading / unmonitored
- **Silo library badges** — `RuntimeHost.CheckMediaPresence` (TMDB ids, batched) plus deep links via `GetHostInfo`
- **Downloads** — read-only queue from Sonarr/Radarr; calendar rows show downloading status when matched
- **Missing** — monitored items from `/wanted/missing`
- **Health** — Sonarr, Radarr, and optional Prowlarr `/health`
- **Prowlarr** — read-only dashboard (indexers, status, stats, applications, health); no indexer search
- **Posters** — authenticated `/api/mediacover/...` proxy for relative cover URLs (API keys stay server-side)
- **Digest** — “airing today / this week” via `scheduled_task.v1` + `/api/digest` (cached)
- **Webhook** — optional `POST /api/webhook/refresh` (shared secret) for Connect apps to flush caches (separate from Silo autoscan)
- Admin **Check Connection** validates `system/status` (`appName`, version, wrong-app detection)
- Partial failure: one down instance does not hide the others

## Requirements

- A [Silo](https://github.com/Silo-Server/silo-server) server that supports plugin `http_routes.v1` app navigation
- Sonarr and/or Radarr with API keys (Settings → General)
- Go **1.23+** to build from source (the plugin SDK module may require a newer toolchain; use the latest stable Go)

## Build

Silo runs the uploaded file **on the server**. A binary built on an Apple Silicon Mac (`darwin/arm64`) cannot be installed on a typical **Linux amd64** Docker host — that mismatch shows as *“couldn't run the plugin to read its manifest”*.

### Recommended: GitHub Actions artifacts

On each push to `main` (and on version tags), the [Build plugin binaries](.github/workflows/build.yml) workflow uploads:

| Artifact | Use when |
|----------|-----------|
| `plugin-linux-amd64` | Most Silo Docker / x86_64 Linux servers |
| `plugin-linux-arm64` | ARM Linux (Raspberry Pi, some NAS, arm64 containers) |
| `plugin-darwin-arm64` | Silo running natively on Apple Silicon Mac |

1. Open **Actions** → **Build plugin binaries** → latest run.
2. Download the artifact for your server.
3. Upload that file in Silo admin (the binary can be named `plugin`).

Tagged releases (`v0.1.1`, …) also attach the same binaries under **Releases**.

### Build locally

```sh
make build          # current machine only → ./plugin
make build-all      # dist/plugin-linux-amd64, dist/plugin-linux-arm64, dist/plugin-darwin-arm64
```

Cross-compile example for a standard Linux server from any machine with Go:

```sh
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 make build
mv plugin dist/plugin-linux-amd64   # optional rename
```

Inspect the manifest (checksum is computed from the binary you built):

```sh
./plugin manifest
```

## Install on Silo

1. In Silo admin, upload the plugin binary (manual install).
2. Open the plugin settings:
   - Enable Sonarr and/or Radarr
   - Set base URL (e.g. `http://sonarr:8989`, `http://radarr:7878`)
   - Paste API keys
   - Adjust **Days ahead** and **Include unmonitored** as needed
3. Click **Check Connection**
4. (Optional) Enable **Prowlarr**, additional Sonarr/Radarr instances, webhook refresh, and cache TTL
5. In the Silo UI, open **Apps → Siloarr**

### Multiple Sonarr / Radarr instances

Keep the primary instance under **Sonarr** / **Radarr**. Add more in **Additional Sonarr instances** / **Additional Radarr instances** as a JSON array, for example:

```json
[{"enabled":true,"display_name":"Sonarr 4K","base_url":"http://sonarr4k:8989","api_key":"…"}]
```

Each instance label appears on calendar rows.

### Webhook cache refresh (optional)

Enable **Webhook refresh**, set a shared secret, then point a Sonarr/Radarr/Prowlarr Connect script at:

`POST /api/v1/plugins/{installation_id}/api/webhook/refresh`

Header: `X-Siloarr-Webhook-Secret: <secret>`

This invalidates short-lived caches only; it does **not** trigger Silo library scans.

## JSON API

Authenticated clients can call the plugin proxy:

`GET /api/v1/plugins/{installation_id}/api/calendar?start=YYYY-MM-DD&end=YYYY-MM-DD`

Response shape:

```json
{
  "events": [
    {
      "date": "2026-12-01",
      "items": [
        {
          "kind": "episode",
          "title": "Show Title",
          "episode_title": "Pilot",
          "season_number": 1,
          "episode_number": 1,
          "air_date": "2026-12-01",
          "monitored": true,
          "has_file": false,
          "source": "Sonarr",
          "poster_url": "https://…"
        }
      ]
    }
  ],
  "errors": [
    { "source": "Radarr", "message": "…" }
  ]
}
```

## Project layout

| Path | Responsibility |
|------|----------------|
| `manifest.json` | Plugin identity, admin forms, HTTP routes |
| `main.go` | Runtime wiring (`ServeManifestWithOptions`) |
| `internal/config` | Decode and store global settings |
| `internal/arr` | Sonarr/Radarr HTTP clients and `Source` registry |
| `internal/calendar` | Merge, sort, and group events |
| `internal/httpapi` | Plugin page + JSON handler |
| `internal/checks` | Settings connectivity tests |
| `docs/architecture.md` | Deeper design and extension guide |
| `docs/sdk-capabilities.md` | What the Silo plugin SDK allows (and does not) — for planning features |

## Development

```sh
make test
go vet ./...
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for pull requests and maintainer review.

## Extending

See [docs/architecture.md](docs/architecture.md) for adding Lidarr (or other *arr apps) and in-repo structure. For **what Silo plugins can and cannot do** (calendar, watchlist, RuntimeHost, other capabilities), see [docs/sdk-capabilities.md](docs/sdk-capabilities.md).

## License

MIT — see [LICENSE](LICENSE).