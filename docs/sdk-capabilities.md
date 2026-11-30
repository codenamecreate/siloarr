# Silo plugin SDK — what you can build

This document summarizes **what Silo plugins can and cannot do** through the official contract, as of **[silo-plugin-sdk v0.35.0](https://github.com/Silo-Server/silo-plugin-sdk)** (the version pinned in this repo’s `go.mod`). Use it when deciding features for **siloarr** or related *arr tooling.

The SDK is the source of truth. This file is a **homelab-oriented map** with *arr-specific notes; when in doubt, read the SDK’s [README](https://github.com/Silo-Server/silo-plugin-sdk/blob/main/README.md) and `docs/*.md`.

---

## How a plugin fits in Silo

| Piece | Role |
|--------|------|
| **Binary** | Go process started by the host on first use (hash-checked manifest). |
| **`manifest.json`** | Identity, supported OS/arch, capabilities, admin config forms, HTTP route table. |
| **gRPC `Runtime`** | Host reads manifest, pushes **global config**, optional **configuration checks**. |
| **Capability servers** | One or more of the families below (`http_routes.v1`, `scheduled_task.v1`, …). |
| **`RuntimeHost` (callback)** | Optional client **from plugin → host** (libraries, catalog read, events, peer HTTP). |

**Lifecycle:** The host may **stop idle plugins** after a quiet period unless `stay_running: true` is set (SDK ≥ v0.33; needs a recent silo-server). Plugins that run timers or listeners between calls should set `stay_running` or accept cold starts. **Network access providers** are resident regardless.

**Persistence:**

- **Admin settings** — `global_config_schema` entries; host calls `Configure` on change.
- **Plugin-owned config** — `SetGlobalConfigEntry` (same installation only).
- **Encrypted instance state** — `ReadInstanceState` / `WriteInstanceState` (≤256 KiB/value, host-scoped; use for OAuth state, markers, not bulk caches unless intentional).

**Calling the host:** Embed `runtimedefault.Server` on your `Runtime` implementation so `runtime.Host()` / `sdkruntime.Host()` can dial `RuntimeHost`. **siloarr today does not embed that yet**; add it before using host callbacks ([SDK example](https://github.com/Silo-Server/silo-plugin-sdk/tree/main/examples/hello-runtime-host)).

---

## Capability families (plugin → host)

Each capability is declared in `manifest.json` and implemented as a gRPC service. Constants live in `pkg/pluginsdk/capability`.

| Capability | What the host asks the plugin to do | Typical *arr / siloarr angle |
|--------------|-------------------------------------|------------------------------|
| **`http_routes.v1`** | Serve HTTP under `/api/v1/plugins/{installation_id}/…` | **Current siloarr surface**: calendar UI + JSON API. Viewer context via `httproute.ViewerOf` (user id, profile id, admin). |
| **`scheduled_task.v1`** | Run jobs on interval/daily/weekly/startup schedules | Poll Arr calendars, send digests, warm cache, reconcile TMDB ids vs catalog (read-only). |
| **`event_consumer.v1`** | Handle subscribed **host events** (see [events.md](https://github.com/Silo-Server/silo-plugin-sdk/blob/main/docs/events.md)) | React to `catalog.library.changed`, `scan.completed`, publish plugin events for peers. |
| **`request_router.v1`** | Fulfill Silo **content requests** to Sonarr/Radarr/etc. | **Separate product** (e.g. [silo-plugins-requests-arr](https://github.com/Silo-Community/silo-plugins-requests-arr)). Host-driven lifecycle; not “push Arr calendar → requests”. |
| **`watch_sync_provider.v1`** | Sync watchlist/history/scrobble **with external providers** (Trakt, …) per connected profile | Not “mirror Sonarr calendar”; host owns credentials and desired state. |
| **`scan_source.v1`** | Tell Autoscan **which paths changed** | Bridge Arr download folders / inotify / Sonarr webhook log → library rescans. Does **not** import metadata or calendar rows. |
| **`notification_channel.v1`** | Deliver Silo’s **profile notifications** (next-up, requests, watchlist-in-library) | Push/email for **catalog-driven** alerts Silo already generates—not raw Arr calendar unless you generate content yourself. |
| **`metadata_provider.v1`** | Supply or enrich metadata during scan/refresh | Custom provider IDs, images, etc. Heavy; orthogonal to calendar UI. |
| **`marker_provider.v1`** | Intro/outro/skip markers | Playback UX, not scheduling. |
| **`media_analyzer.v1`** | Probe media files | Quality/analysis pipelines. |
| **`image_resolver.v1`** | Resolve poster/backdrop URLs | Artwork for metadata providers. |
| **`auth_provider.v1`** | OIDC/LDAP/OAuth sign-in | Account login, not Arr API keys. |
| **`network_access_provider.v1`** | Overlay VPN identity + ingress | Tailscale/NetBird-style; resident plugin. |
| **`audiobook_backend.v1` / `ebook_backend.v1`** | Alternate book backends | Out of scope for *arr TV/movies. |

A single binary may expose **multiple** capabilities (e.g. `http_routes` + `scheduled_task` + `event_consumer`).

---

## RuntimeHost (plugin → host)

Documented in [docs/runtime-host.md](https://github.com/Silo-Server/silo-plugin-sdk/blob/main/docs/runtime-host.md). Typed client: `pkg/pluginsdk/runtimehost`.

| RPC | Access | Use for *arr plugins |
|-----|--------|----------------------|
| `PublishEvent` / `PublishEventTo` / `PublishEventToInstallation` | Write (event bus) | Notify other plugins; cannot forge core catalog events. |
| `GetHostInfo` | Read | Build external links, callbacks; ingress token for network plugins. |
| `ListLibraries` | Read | Map Sonarr root paths to Silo library ids (names/types only). |
| `CheckMediaPresence` | Read | Batch TMDB ids → “in catalog?” (provider **`tmdb` only**, types `movie` \| `tv`, max **100** ids/call). |
| `ListLibraryMedia` | Read | Browse/search catalog metadata (no paths, no stream URLs). |
| `GetCatalogStats` | Read | Counts per library/type. |
| `ResolveCatalogImageURLs` | Read | Turn catalog image paths into browser URLs. |
| `ListInstalledPlugins` | Read | Discover peers by capability (`CallPluginJSON` → request router, etc.). |
| `CallPluginHTTP` | Invoke peer | Server-to-server plugin HTTP (**not** as end-user admin). |
| `SetGlobalConfigEntry` | Write | Persist plugin-owned manifest keys the admin did not set. |
| `MintScopedStream` | Write (narrow) | Short-lived public/guest streams—not general library import. |
| `ReadInstanceState` / `WriteInstanceState` | Read/write | Encrypted KV per installation. |
| `ReportNetworkAccessStatus` | Write | For `network_access_provider.v1` only. |

There is **no** RuntimeHost RPC to:

- Upsert catalog items, episode air dates, or libraries  
- Add/remove **watchlist** or **following** for a profile  
- Start library scans or change Sonarr/Radarr on the user’s behalf (except via a **`request_router.v1`** plugin the host invokes with request context)  
- Read or write arbitrary admin REST (`/api/v2/...`) as the logged-in user  

`CallPluginHTTP` is **not** a substitute for undocumented admin APIs.

---

## Host events (`event_consumer.v1`)

Subscribable catalog events (payload types in `pkg/pluginsdk/events`) include:

| Event | Access | *arr-relevant use |
|-------|--------|-------------------|
| `catalog.library.changed` | public | Invalidate calendar cache when catalog changes. |
| `catalog.item.changed` | public | Refresh badges when metadata updates. |
| `scan.started` / `scan.completed` / `scan.failed` / `scan.cancelled` | admin | Tie Arr releases to “now in library” messaging. |
| `session.*` | admin | Analytics, never for calendar injection. |
| `job.*` | admin | Admin job awareness. |
| `notification.created` | user_data | **Provisional**; prefer `notification_channel.v1` for outbound push. |

Plugin-published events are namespaced `plugin.<your_plugin_id>.<name>`.

Delivery is **at-least-once**, **unordered**, with retries; consumers must dedupe on `event_id` when side effects matter.

---

## Native Silo surfaces vs plugins

| Surface | Data source | Plugin can extend? |
|---------|-------------|-------------------|
| **Library Calendar** (`GET /api/v1/calendar`) | Postgres catalog: episodes with `air_date`, movies with **home** release dates, series/movies **in a library** | **No** — no calendar provider capability. |
| **Apple TV / silo-apple Calendar tab** | Same catalog API | **No** plugin Apps shell for arbitrary plugin UIs today. |
| **Apps → plugin pages** | `http_routes.v1` with `navigable: true` | **Yes** (web; mobile support depends on client). |
| **Content requests** | Host + `request_router.v1` | **Via separate router plugin**, not siloarr’s calendar HTTP. |
| **Watchlist / Following** | Host profile APIs | **No** plugin write path without acting as that user (not exposed on RuntimeHost). |
| **Notifications (next-up, request, watchlist available)** | Host rules on catalog | **`notification_channel.v1`** delivers them; content is Silo-generated, not Arr API. |

**Shared library folders** (Sonarr path = Silo library folder) improve **native** calendar coverage only for titles Silo already catalogs with air/release metadata. That path does **not** sync Sonarr’s calendar rules (monitored, theatrical, etc.). See [architecture.md](architecture.md) and README.

---

## What siloarr uses today

| SDK feature | Status |
|-------------|--------|
| `http_routes.v1` | Calendar page + `/api/calendar` |
| `global_config_schema` + `Configure` | Sonarr, Radarr, options |
| `configuration_check` + `ConfigurationChecks` | Ping `system/status` |
| `RuntimeHost` | **Wired** via SDK `BindHostBroker` (`CheckMediaPresence`, `GetHostInfo`, instance state for digest) |
| `scheduled_task.v1` | Digest cache refresh (5 min default) |

---

## Feature ideas grounded in the SDK

Legitimate next steps **without** unsupported host hacks:

| Idea | Capabilities / APIs | Notes |
|------|---------------------|--------|
| **“In library” badges** on Arr calendar rows | `http_routes` + `RuntimeHost.CheckMediaPresence` | Map Arr TMDB/TVDB to TMDB id; batch ≤100. |
| **Link to Silo detail** when `present` | `ListLibraryMedia` or presence `media_id` | Deep links use host `public_base_url` from `GetHostInfo`. |
| **Daily “upcoming Arr” digest** | `scheduled_task.v1` | Push via `notification_channel` only if you turn digest into Silo notifications yourself; simpler: plugin HTTP page or external webhook from task. |
| **Cache Arr responses** | `scheduled_task` or on-demand + `WriteInstanceState` | Respect idle stop or set `stay_running`. |
| **Rescan when Arr grabs a release** | `scan_source.v1` or `event_consumer` + external webhook | Plugin reports paths; host runs Autoscan. |
| **Arr-backed requests** | Separate **`request_router.v1`** plugin | Different binary/manifest; siloarr can **`CallPluginHTTP`** to it if documented routes exist. |
| **Faster library after download** | `scan_source.v1` | Common pattern with Autoscan + Sonarr. |

**Not achievable in-plugin today** (would need silo-server features or unsupported admin API abuse):

- Merge Arr rows into native Calendar or Apple TV Calendar  
- Auto watchlist / following from Arr calendar  
- Create catalog entries or air dates from Sonarr alone  
- Impersonate a viewer to call `PUT …/watchlist`  

---

## Authoring checklist

1. Pick capability(ies) from the table above.  
2. Declare them in `manifest.json`; implement gRPC servers on `runtime.CapabilityServers`.  
3. Run `ServeManifestWithOptions`; ship `manifest` subcommand support (SDK handles via same entrypoint pattern).  
4. Match **GOOS/GOARCH** to the Silo server (see root README).  
5. If using `RuntimeHost`, embed `runtimedefault.Server` and handle `Host() == nil` on early calls.  
6. For HTTP routes, use `httproute.ViewerOf` when behavior should depend on profile (still **cannot** mutate that profile’s watchlist via SDK).  
7. Pin SDK tags in `go.mod`; read [compatibility.md](https://github.com/Silo-Server/silo-plugin-sdk/blob/main/docs/compatibility.md) before using new manifest fields.

---

## Upstream references

| Topic | Location |
|-------|-----------|
| SDK overview | [github.com/Silo-Server/silo-plugin-sdk](https://github.com/Silo-Server/silo-plugin-sdk) |
| RuntimeHost | [docs/runtime-host.md](https://github.com/Silo-Server/silo-plugin-sdk/blob/main/docs/runtime-host.md) |
| Events | [docs/events.md](https://github.com/Silo-Server/silo-plugin-sdk/blob/main/docs/events.md) |
| Scheduled tasks | [docs/scheduled-task.md](https://github.com/Silo-Server/silo-plugin-sdk/blob/main/docs/scheduled-task.md) |
| Scan sources | [docs/scan-source.md](https://github.com/Silo-Server/silo-plugin-sdk/blob/main/docs/scan-source.md) |
| Notification channels | [docs/notification-channel.md](https://github.com/Silo-Server/silo-plugin-sdk/blob/main/docs/notification-channel.md) |
| Request routers | SDK README § Request routers |
| This repo’s layout | [architecture.md](architecture.md) |

When planning a feature, ask: **which capability implements it**, and **does RuntimeHost expose any write path the feature needs?** If the second answer is no, the feature belongs in a host change, a different plugin type, or remains read-only UX.