# Architecture

This document describes how the **siloarr** Silo plugin is structured, how it talks to Sonarr and Radarr, and how to extend it.

## Role in Silo

Silo plugins are Go binaries that expose one or more **capabilities** over gRPC. The host starts the binary, sends configuration, and proxies HTTP for `http_routes.v1`.

Silo’s built-in **Calendar** (`GET /api/v1/calendar`) only shows air dates already stored in the Silo catalog. There is no plugin API to inject external rows into that view. This plugin therefore adds **Siloarr** under **Apps → Siloarr**, which loads live data from your *arr instances.

```
Viewer → Silo web app → /api/v1/plugins/{id}/… → plugin HttpRoutes.Handle
                                                      → calendar.Service
                                                      → arr.Sonarr | arr.Radarr
```

## Capabilities

| Capability | ID | Purpose |
|------------|-----|---------|
| `http_routes.v1` | `calendar` | HTML calendar page + JSON API |
| (metadata) | — | `configuration_check: true` → admin **Check Connection** |

Future capabilities (for example `scheduled_task.v1` for notifications) can be added without changing the calendar types.

## Configuration

Global settings are defined in [`manifest.json`](../manifest.json) under `global_config_schema`:

- **`sonarr`** — `enabled`, `display_name`, `base_url`, `api_key`
- **`radarr`** — same shape
- **`options`** — `horizon_days` (1–90, default 14), `include_unmonitored`

The host calls `Runtime.Configure` with `ConfigEntry` values. [`internal/config`](../internal/config/config.go) decodes them into a thread-safe `Store`. Secrets arrive as plaintext on the RPC only; the plugin does not persist them to disk.

## *arr integration

[`internal/arr`](../internal/arr) owns all upstream HTTP:

- Shared [`Client`](../internal/arr/client.go) — `GET /api/v3/calendar` and `GET /api/v3/system/status` with `X-Api-Key`
- [`Sonarr`](../internal/arr/sonarr.go) — maps episodes + optional `series` to [`Item`](../internal/arr/item.go)
- [`Radarr`](../internal/arr/radarr.go) — maps movies; release date = digital → physical → in cinemas
- [`Registry`](../internal/arr/source.go) — builds active `Source` implementations from settings

Calendar merging lives in [`internal/calendar`](../internal/calendar/service.go): concurrent fetches, per-source errors, sort by `AirAt`, group by `AirDate`.

## HTTP surface

| Route | Access | Behaviour |
|-------|--------|-----------|
| `GET /` | authenticated, navigable | Embedded HTML (monthly calendar / list toggle) with an in-page Silo nav rail so users can return to the main UI (Silo opens plugin routes as a full document, not inside the React shell) |
| `GET /api/calendar` | authenticated | JSON `{ "events": [...], "errors": [...] }` (items include `status`, `arr_url`) |

Query parameters: `start` and `end` (`YYYY-MM-DD`). Omitted values use today through `horizon_days`.

## Entrypoint

[`main.go`](../main.go) wires:

- `runtime.ServeManifestWithOptions` with embedded manifest
- `WithConfigure` → `config.Store.Apply`
- `WithConfigurationChecks` → [`checks.Server`](../internal/checks/checks.go)
- `CapabilityServers.HttpRoutes` → [`httpapi.Server`](../internal/httpapi/server.go)

## Extending the plugin

### Add another *arr app (e.g. Lidarr)

1. Add a `config.Instance` block and manifest `global_config_schema` section (mirror Sonarr).
2. Implement `Source` in `internal/arr/lidarr.go` (calendar API for that app).
3. Register it in `arr.Registry`.
4. Extend `checks.Server` to ping the new instance when enabled.

No changes are required in `httpapi` or the HTML page if responses use the same `arr.Item` shape.

### Add background behaviour

1. Declare `scheduled_task.v1` in `manifest.json` (optional `default_trigger`).
2. Implement `ScheduledTask.Run` (for example digest or cache warmup).
3. Register the server on `CapabilityServers.ScheduledTask`.

Keep calendar fetching on-demand unless you introduce a shared cache with clear TTL.

### Contribute to Silo’s native calendar

That requires a new host capability (for example an external calendar provider) and changes in [silo-server](https://github.com/Silo-Server/silo-server). This plugin is intentionally scoped to the supported `http_routes.v1` app surface until such a contract exists.

### SDK capability map

For a full list of plugin capability families, `RuntimeHost` RPCs, host events, native UI limits (Calendar / Apple TV), and *arr-oriented feature ideas that stay within the contract, see [sdk-capabilities.md](sdk-capabilities.md).

## Build and SDK version

Pin [`github.com/Silo-Server/silo-plugin-sdk`](https://github.com/Silo-Server/silo-plugin-sdk) in `go.mod` (currently **v0.35.0**). Release builds should set `GOWORK=off` and consume tagged SDK versions, not local `go.work` overrides.

See the [root README](../README.md) for install steps on a Silo server.