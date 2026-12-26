# API

Base: `http://<host>:8787/api/v1` (default port 8787).

## Standard response envelope

Success:

```json
{
  "success": true,
  "message": "Request successful",
  "data": {},
  "meta": null
}
```

Error:

```json
{
  "success": false,
  "message": "Internal server error",
  "error": { "code": "INTERNAL_SERVER_ERROR" }
}
```

Error codes in use: `INTERNAL_SERVER_ERROR` (500), `NOT_FOUND` (404, unknown `/api/` path).
No internal filesystem paths are ever exposed in responses.

## Endpoints

### `GET /api/v1/health`

```json
{
  "success": true,
  "message": "GoXend is running",
  "data": { "status": "healthy", "name": "GoXend", "version": "0.1.0" }
}
```

Every response carries `X-Request-ID` and security headers
(`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`).

## Host authentication (PIN)

Host endpoints require a host session (HttpOnly `goxend_host` cookie). On first
run no PIN is set; the desktop window shows a setup gate. The PIN (4-8 digits)
is stored only as a scrypt hash in `state.json`; wrong PINs are rate-limited
(5 attempts/minute per remote). Device pairing from a phone is unchanged.

- `GET /api/v1/host/status` → `{ "pin_set": bool, "authenticated": bool }`
- `POST /api/v1/host/setup` `{ "pin": "1234" }` → sets PIN (409 `PIN_ALREADY_SET`
  if set), returns authenticated host session cookie.
- `POST /api/v1/host/auth` `{ "pin": "1234" }` → `INVALID_PIN` (401) /
  `RATE_LIMITED` (429) on failure; sets the host cookie on success.
- `POST /api/v1/host/logout` → revokes the host session and clears the cookie.

## Pairing & devices

### `POST /api/v1/pairing` (host session required)

Creates the single active pairing session (3-min expiry, single-use, 256-bit token;
only its SHA-256 hash is stored). Regenerating replaces the previous session.

```json
{ "success": true, "message": "Pairing session created",
  "data": { "pairing_url": "http://192.168.1.5:8787/pair?token=…", "expires_at": "…" } }
```

### `POST /api/v1/pairing/join`

Body: `{ "token": "…", "name": "Pixel", "platform": "android", "device_type": "phone" }`
(`name`/`platform`/`device_type` optional, validated server-side).
On success sets the HttpOnly `goxend_session` cookie and returns the device
(`id`, `name`, `platform`, `device_type`, `created_at`, `last_seen_at`, `connected`).

Errors: `PAIRING_INVALID` (400), `PAIRING_EXPIRED` (410), `PAIRING_USED` (409),
`VALIDATION_ERROR` (400).

### `GET /api/v1/devices` (host session required) · `GET /api/v1/devices/me` (session cookie)

`UNAUTHORIZED` (401) without a valid session. `DELETE /api/v1/devices/:id` (host or
self) revokes immediately: sessions deleted, WebSocket closed, `DEVICE_NOT_FOUND` (404)
if unknown.

## Transfers

All endpoints use the actor rule: valid session cookie → that device; no cookie →
LAN-trusted host (`host`). Sender/recipient authorization is checked per transfer;
non-participants get `TRANSFER_NOT_FOUND`. Lifecycle:
`pending → accepted → transferring → completed`, terminal: `rejected`, `cancelled`, `failed`.

| Method | Endpoint | Notes |
|---|---|---|
| POST | `/api/v1/transfers` | `{recipient_id, file_name, file_size, mime_type}` → 201 pending |
| GET | `/api/v1/transfers` | Only transfers where the actor participates |
| GET | `/api/v1/transfers/:id` | Participant only |
| POST | `/api/v1/transfers/:id/accept` | Recipient only; duplicate accept idempotent |
| POST | `/api/v1/transfers/:id/reject` | Recipient only; pending only |
| PUT | `/api/v1/transfers/:id/content` | Sender only, raw binary body, accepted only; streams to temp file, verifies size, SHA-256, atomic commit |
| GET | `/api/v1/transfers/:id/content` | Recipient only, completed only; streamed download |
| DELETE | `/api/v1/transfers/:id` | Either participant; cancels + cleans partial file |

Errors: `VALIDATION_ERROR` 400, `TRANSFER_NOT_FOUND` 404, `FORBIDDEN` 403,
`INVALID_STATE` 409, `PAYLOAD_TOO_LARGE` 413, `TRANSFER_SIZE_MISMATCH` 422,
`TRANSFER_BUSY` 429, `UNAUTHORIZED` 401.

Discovery: `_goxend._tcp.local` via mDNS (TXT `app`, `version`; disable with `GOXEND_MDNS=false`).
Host-only event `host.network_changed` carries `{primary_url, urls}` when the LAN address set changes.
Clients may send `{"type":"ping"}` and receive `{"type":"pong"}`; server pings every 15s,
read deadline 45s, max frame 4 KiB.

Events (participants only): `transfer.created`, `transfer.requested`, `transfer.accepted`,
`transfer.rejected`, `transfer.started`, `transfer.progress` (throttled ~200ms,
`{transfer, bytes_transferred, total_bytes, percentage, status}`),
`transfer.completed`, `transfer.failed`, `transfer.cancelled`.

### `GET /api/v1/events` (WebSocket)

Authenticated by the session cookie for devices; the host dashboard connects without
one (LAN-trusted). Events: `{ "type": "device.connected" | "device.disconnected" | "device.revoked", "timestamp": "…", "data": { "device_id": "…", "name": "…", "platform": "…", "connected": true } }`.
