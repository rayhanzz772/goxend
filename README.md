# GoBridge

Local wireless file transfer between a Windows host and phones/other devices on the same
WiFi network — no USB, no cloud, no internet, no account. Phase 1 is the foundation only:
backend server, health endpoint, and an embedded-frontend shell. File transfer, pairing
(QR), and WebSocket arrive in later phases.

## Stack

- Backend: Go, Gin, `log/slog`
- Frontend: React + Vite + TypeScript + Tailwind CSS v4 + Zustand
- Deployment target: single Windows `.exe` (frontend embedded via Go `embed`), port 8787

## Prerequisites

- Go 1.27+
- Node.js 20+ and npm

## Run the backend

```powershell
go run ./cmd/gobridge
# or: go build -o gobridge.exe ./cmd/gobridge; .\gobridge.exe
```

Listens on `http://0.0.0.0:8787`. The embedded UI is served from the same port
(build the frontend first, below, or `/` returns 404 until then).

Configuration via environment variables (defaults in `internal/config`):

| Variable | Default | Description |
| --- | --- | --- |
| `GOBRIDGE_HOST` | `0.0.0.0` | Listen host |
| `GOBRIDGE_PORT` | `8787` | Listen port |
| `GOBRIDGE_STORAGE_PATH` | `data` | Local storage directory |
| `GOBRIDGE_MAX_FILE_SIZE` | `2147483648` | Max file size in bytes (2 GiB) |
| `GOBRIDGE_MAX_CONCURRENT_FILES` | `3` | Max concurrent transfers |
| `GIN_MODE` | `release` | `debug` / `release` / `test` |

## Run the frontend (development)

```powershell
cd frontend
npm install
npm run dev   # http://localhost:5173, /api proxied to :8787
```

Production build — outputs to `web/dist`, embedded by Go on next `go build`:

```powershell
cd frontend
npm run build
```

## API

`GET /api/v1/health` — see [docs/api.md](docs/api.md) for the response contract.

## Pairing a device (Phase 2)

1. Run GoBridge on the host and open the dashboard (`http://<host-ip>:8787`). A QR code is shown; it expires in 3 minutes.
2. Put the phone on the same WiFi/hotspot and scan the QR with the camera app. The browser opens `/pair?token=…`.
3. Confirm the device name and tap **Pair device**. The phone gets an HttpOnly session cookie (30-day TTL, `GOBRIDGE_SESSION_TTL` to change) and lands on its connected view.
4. The host dashboard lists the device with live online/offline status (WebSocket `/api/v1/events`) and a **Revoke** action that instantly invalidates the device's session and closes its socket.

Security notes: pairing tokens are 256-bit `crypto/rand`, stored server-side only as SHA-256 hashes, single-use, 3-minute expiry (consumed atomically). Session tokens likewise hashed at rest; device IDs are never credentials. The `Secure` cookie flag is off because the LAN is plain HTTP — keep GoBridge on a trusted local network only. Host endpoints (`POST /pairing`, device list/revoke) are LAN-trusted with no host credential in Phase 2 (see `docs/architecture.md`).

**Restart caveat:** all pairing/session state is in-memory. Restarting GoBridge forgets every paired device; phones must pair again.

Optional env: `GOBRIDGE_ADVERTISE_HOST` sets the IP/host placed in QR pairing URLs (auto-detected: default-route interface first, virtual/tunnel adapters skipped by default).

### Phone can't reach the host (hotspot / unreachable QR)

Work through these in order:

1. **Wrong IP in the QR.** The QR must contain the IP of the network interface that
   shares the phone's hotspot. Check the dashboard note and `ipconfig` — e.g. on a
   phone hotspot the PC's Wi-Fi adapter usually gets `192.168.x.x`. If the QR shows a
   virtual-adapter address (VirtualBox `192.168.56.x`, VMware, Hyper-V, Tailscale),
   set it explicitly and restart:
   ```powershell
   $env:GOBRIDGE_ADVERTISE_HOST = "192.168.43.10"   # this PC's Wi-Fi IP on the hotspot
   .\gobridge.exe
   ```
2. **Windows Firewall.** Hotspot/Wi-Fi networks are usually *Public*, which blocks
   inbound connections to port 8787. Allow GoBridge once (Administrator PowerShell):
   ```powershell
   New-NetFirewallRule -DisplayName "GoBridge" -Direction Inbound -LocalPort 8787 -Protocol TCP -Action Allow -Profile Any
   ```
   (Or click **Allow access** when Windows prompts on first run of the built exe.)
3. **Same network, really?** The phone and PC must be on the same hotspot/router —
   the PC joined to the phone's hotspot, or both on the same WiFi. Test from the
   phone browser: open `http://<pc-wifi-ip>:8787/api/v1/health` before scanning.

## File transfers (Phase 3)

Transfers run host ↔ paired device only, always through the Windows host, and require
recipient acceptance:

```text
pending → accepted → transferring → completed        (rejected / cancelled / failed are terminal)
```

1. On the sender, pick a file + recipient (the host picks a paired device; a phone sends to the host) and **Send request**.
2. The recipient gets a real-time notification (WebSocket) and taps **Accept** (or Reject).
3. The sender taps **Upload**. The file streams to `tmp/<id>.part` under the storage dir while SHA-256 is computed, the declared size is verified, then the file is atomically renamed to `files/<id>.bin`.
4. The recipient downloads with the **Download** button (browser-native download; files are streamed, never loaded fully into memory).
5. Either side can cancel an active transfer; partial files are deleted. Failed/cancelled transfers clean up after themselves.

Storage defaults to `%LOCALAPPDATA%\GoBridge\files` (`GOBRIDGE_STORAGE_PATH` to override); limits come from `GOBRIDGE_MAX_FILE_SIZE` (2 GiB) and `GOBRIDGE_MAX_CONCURRENT_FILES` (3 simultaneous streams, else `TRANSFER_BUSY`). Completed files are deleted on the next startup along with any orphaned partials; transfer records are memory-only. Try an oversize file to see `PAYLOAD_TOO_LARGE`.

Security: every transfer endpoint authenticates (device cookie or LAN-trusted host) and authorizes by sender/recipient — a transfer ID alone grants nothing. File content travels unencrypted over LAN HTTP in this MVP.

## Discovery & connection reliability (Phase 4)

- **mDNS:** the host advertises `_gobridge._tcp.local` (`GOBRIDGE_MDNS=false` disables) for native/Bonjour clients. Browsers cannot browse mDNS — pairing still uses the QR code.
- **Network changes:** a watcher polls LAN addresses every 5s. On change (new WiFi/hotspot/IP) the dashboard receives `host.network_changed`, refreshes the QR with the new address automatically.
- **Reliable WebSocket:** 15s server ping / 45s read deadline, 25s app heartbeat with pong check, jittered reconnect (1s→30s), state resync (devices/me/transfers) after every reconnect, live/offline status pill, and failed uploads keep their file for one-click retry (new request, recipient accepts again — no resumable uploads).

## Tests

```powershell
go vet ./...
go test ./... -count=1
cd frontend; npm run build
```

## Status

Phase 1 (foundation) complete. Not yet implemented: device pairing/QR, file
upload/download, transfer engine, WebSocket hub, mDNS discovery, transfer history.
See [docs/architecture.md](docs/architecture.md).
