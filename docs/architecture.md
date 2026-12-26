# Architecture

GoBridge is a **modular monolith**: one Go binary, packages split by responsibility.
Handlers never contain business logic, services never depend on Gin, and Windows-specific
code will live under `internal/platform/windows` when it exists. No database in the MVP —
storage is the local filesystem.

## Structure

```text
cmd/gobridge/        entry point only (calls internal/app.Run)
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
(`POST /pairing`, device list/revoke, host WebSocket) are **LAN-trusted** in Phase 2 —
anyone on the local network can call them. A host credential (PIN/token) is the planned
hardening. Tokens (pairing and session) are 256-bit `crypto/rand`, stored only as
SHA-256 hashes; pairing consume is atomic under the repository lock. All state is
in-memory: a restart forgets all pairings (by design for the MVP).

## Phase 3 additions (file transfers)

```text
internal/domain/transfer.go      Transfer record + statuses + sentinel errors
internal/storage/storage.go      FS storage: tmp/<id>.part → files/<id>.bin, startup sweep
internal/service/transfer.go     lifecycle, slot semaphore, upload/download streaming
internal/handler/transfer.go     8 endpoints (raw PUT upload, streamed download)
internal/middleware/actor.go     cookie device | LAN-trusted host pseudo-device
```

Transfers are host ↔ device only. State transitions are centralized in the service and
applied atomically via `Repository.MutateTransfer`. Uploads stream through a counting,
hashing reader (200ms-throttled progress events, participant-targeted via
`Hub.SendToParticipants`), verify declared size, then atomically rename into place;
cancel works through a per-upload `context.Context`. Completed files live until the
next startup sweep (records are memory-only). Content is **not encrypted in transit**
(plain LAN HTTP) — documented MVP limitation.

## Phase 4 additions (discovery & reliability)

```text
internal/discovery/network.go    LAN candidates + 5s change watcher
internal/discovery/mdns.go       _gobridge._tcp.local zeroconf advertisement
```

Pairing URLs are resolved per-request through a provider, so IP changes take effect
without regenerating sessions manually; the watcher broadcasts `host.network_changed`
to host clients only, and the dashboard refreshes its QR. WebSocket reliability:
server ping 15s / deadline 45s / 4KiB frame cap + app-level ping/pong; frontend uses
jittered exponential backoff, heartbeat-dead-peer detection, `online`/`visibilitychange`
reconnect triggers, full state resync on reconnect, and same-file upload retry.
