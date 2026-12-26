# Architecture

GoXend is a **modular monolith**: one Go binary, packages split by responsibility.
Handlers never contain business logic, services never depend on Gin, and Windows-specific
code will live under `internal/platform/windows` when it exists. No database in the MVP â€”
storage is the local filesystem.

## Structure

```text
cmd/goxend/        entry point only (calls internal/app.Run)
internal/
  app/               wiring, logger setup, graceful shutdown
  config/            Config struct, env overrides, validation
  server/            Gin engine, route + middleware registration, SPA static serving
  middleware/        request ID, structured logging, recovery, security headers
  handler/           HTTP handlers + standard response envelope (OK/Fail)
web/                 embed.FS of the built frontend (web/dist)
frontend/            React + Vite + TS + Tailwind app (builds into web/dist)
data/                local storage root (later phases)
```

## Deferred packages (created when their phase needs them)

`internal/domain` (models), `internal/service` (use cases), `internal/repository`
(persistence), `internal/storage` (filesystem), `internal/transport/websocket`,
`internal/discovery` (mDNS), `internal/platform/windows`. Empty boilerplate for these
is intentionally not generated in Phase 1.

## Request flow

```text
HTTP request
  -> middleware (request ID -> security headers -> logging -> recovery)
  -> handler (bind/validate, pick status, write envelope)
  -> service (later phases; no Gin dependency)
  -> storage/repository (later phases)
```

## Static serving

The Gin router serves `/api/v1/*` from handlers. All other paths serve the embedded
frontend from `web.FS`; unknown non-API paths fall back to `index.html` (SPA routing),
unknown `/api/` paths return the standard JSON 404 envelope.

## Phase 2 additions (pairing & authentication)

```text
internal/domain/                 Device, PairingSession, sentinel errors
internal/repository/memory.go    in-memory store (mutex-guarded, atomic consume)
internal/service/                pairing + device use cases (no Gin), token hashing
internal/transport/websocket/    Hub: connection registry, ping/pong, broadcast, revoke-close
internal/middleware/auth.go      session-cookie guard for device endpoints
internal/handler/{pairing,device,events}.go
```

Trust model: device endpoints require the HttpOnly session cookie; host endpoints
(`POST /pairing`, device list/revoke, host WebSocket) are **LAN-trusted** in Phase 2 â€”
anyone on the local network can call them. A host credential (PIN/token) is the planned
hardening. Tokens (pairing and session) are 256-bit `crypto/rand`, stored only as
SHA-256 hashes; pairing consume is atomic under the repository lock. (Phase 5
supersedes the original in-memory-only design: devices/sessions persist, see below.)

## Phase 3 additions (file transfers)

```text
internal/domain/transfer.go      Transfer record + statuses + sentinel errors
internal/storage/storage.go      FS storage: tmp/<id>.part â†’ files/<id>.bin, startup sweep
internal/service/transfer.go     lifecycle, slot semaphore, upload/download streaming
internal/handler/transfer.go     8 endpoints (raw PUT upload, streamed download)
internal/middleware/actor.go     cookie device | LAN-trusted host pseudo-device
```

Transfers are host â†” device only. State transitions are centralized in the service and
applied atomically via `Repository.MutateTransfer`. Uploads stream through a counting,
hashing reader (200ms-throttled progress events, participant-targeted via
`Hub.SendToParticipants`), verify declared size, then atomically rename into place;
cancel works through a per-upload `context.Context`. Content is encrypted in transit
with TLS dengan cipher AES-256-GCM (ECDHE) using a self-signed certificate pinned
by SHA-256 fingerprint in the pairing QR; files at rest remain plaintext.

## Phase 4 additions (discovery & reliability)

```text
internal/discovery/network.go    LAN candidates + 5s change watcher
internal/discovery/mdns.go       _goxend._tcp.local zeroconf advertisement
```

Pairing URLs are resolved per-request through a provider, so IP changes take effect
without regenerating sessions manually; the watcher broadcasts `host.network_changed`
to host clients only, and the dashboard refreshes its QR. WebSocket reliability:
server ping 15s / deadline 45s / 4KiB frame cap + app-level ping/pong; frontend uses
jittered exponential backoff, heartbeat-dead-peer detection, `online`/`visibilitychange`
reconnect triggers, full state resync on reconnect, and same-file upload retry.

## Phase 5 additions (UX polish, history & persistence)

```text
internal/repository/persist.go     versioned JSON state: atomic write-through, load + quarantine
internal/config (StatePath)        GOXEND_STATE_PATH, default state.json beside storage root
frontend: Radix Themes + lucide-react, single dark theme, Tabs (Active/History), AlertDialog confirms
```

Every repository mutation writes the full snapshot (temp file, fsync, atomic rename)
under the store lock; failures log and retry on the next mutation. Pairing sessions
are never persisted. On load, expired sessions and sessions for unknown devices are
dropped, non-terminal transfers become `failed` ("interrupted by restart"), and a
corrupt/unsupported file is quarantined to `state.corrupt-<timestamp>.json` before
starting clean. Startup storage sweep removes temp partials and stored files with no
completed transfer record (orphans); completed files and their history survive.
History is read-only in the UI except for Clear history (`DELETE /api/v1/history`),
which permanently deletes the actor's terminal transfers and their stored files
while keeping active transfers.

## Phase 6 additions (Windows packaging & release)

```text
packaging/windows/         goxend.ico, versioninfo.json, goxend.nsi, README.txt
scripts/build-windows.ps1  frontend + Go checks + goversioninfo + gui build + makensis + SHA256
cmd/goxend/resource.syso generated Windows icon/version resource (gitignored)
internal/platform/windows  MessageBoxW + default log path (windows build tag, no-op elsewhere)
internal/config.version    ldflags version stamp, also served by /api/v1/health
```

The release binary is a single `amd64` Windows GUI executable (`-H=windowsgui`,
`CGO_ENABLED=0`) with the frontend embedded via `web.FS`. On Windows it opens
the dashboard in an in-process Edge WebView2 window (`internal/platform/windows`,
`github.com/jchv/go-webview2`, loaded at `http://127.0.0.1:<port>`) instead of a
browser tab; closing the window shuts the server down. `GOXEND_WINDOW=0`
disables the window (headless/browser mode, also the fallback off Windows).
Logs are mirrored to `%LOCALAPPDATA%\GoXend\goxend.log` with 2 MB rotation;
startup failures show a MessageBox because no console is attached. The NSIS
installer runs elevated to add the port 8787 firewall rule and leaves
`%LOCALAPPDATA%\GoXend` intact on uninstall.

## Phase 7 additions (host PIN + multi-file UI)

```text
internal/service/hostauth.go   PIN setup/auth (scrypt hash, rate-limited), host sessions
internal/middleware/host.go    HostRequired guard; actor.go now requires host or device cookie
internal/handler/host.go       /api/v1/host/{status,setup,auth,logout}
internal/repository            host_pin_hash + host_sessions in state.json (no version bump)
frontend: HostPinPage gate, Lock button on dashboard, multi-file picker + Accept all
```

Host endpoints (`/pairing`, device list/revoke, host WebSocket and transfers)
now require a host session; without a cookie the actor is rejected (no LAN-trusted
fallback). The PIN is set on first run in the desktop window (or preset via
`GOXEND_HOST_PIN`) and only its scrypt hash is persisted. Device pairing from a
phone is unchanged. Multi-file sending is client-side: one transfer per file,
accepted in bulk with Accept all; no backend batch model.

