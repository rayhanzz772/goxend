# GoXend

Local wireless file transfer between a Windows host and phones/other devices on the same
WiFi network â€” no USB, no cloud, no internet, no account. Phase 1 is the foundation only:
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
go run ./cmd/goxend
# or: go build -o goxend.exe ./cmd/goxend; .\goxend.exe
```

Listens on `http://0.0.0.0:8787`. The embedded UI is served from the same port
(build the frontend first, below, or `/` returns 404 until then).

Configuration via environment variables (defaults in `internal/config`):

| Variable | Default | Description |
| --- | --- | --- |
| `GOXEND_HOST` | `0.0.0.0` | Listen host |
| `GOXEND_PORT` | `8787` | Listen port |
| `GOXEND_STORAGE_PATH` | `data` | Local storage directory |
| `GOXEND_STATE_PATH` | `state.json` beside storage root | Persisted devices/sessions/history (Phase 5) |
| `GOXEND_MAX_FILE_SIZE` | `2147483648` | Max file size in bytes (2 GiB) |
| `GOXEND_MAX_CONCURRENT_FILES` | `3` | Max concurrent transfers |
| `GOXEND_HOST_PIN` | _(unset)_ | Preset host PIN (4-8 digits) applied on first run only |
| `GIN_MODE` | `release` | `debug` / `release` / `test` |

## Run the frontend (development)

```powershell
cd frontend
npm install
npm run dev   # http://localhost:5173, /api proxied to :8787
```

Production build â€” outputs to `web/dist`, embedded by Go on next `go build`:

```powershell
cd frontend
npm run build
```

## API

`GET /api/v1/health` â€” see [docs/api.md](docs/api.md) for the response contract.

## Pairing a device (Phase 2)

1. Run GoXend on the host and open the dashboard (`https://<host-ip>:8787`). A QR code is shown; it expires in 3 minutes.
2. Put the phone on the same WiFi/hotspot and scan the QR with the camera app. The browser opens `/pair?token=â€¦`.
3. Confirm the device name and tap **Pair device**. The phone gets an HttpOnly session cookie (30-day TTL, `GOXEND_SESSION_TTL` to change) and lands on its connected view.
4. The host dashboard lists the device with live online/offline status (WebSocket `/api/v1/events`) and a **Revoke** action that instantly invalidates the device's session and closes its socket.

Security notes: pairing tokens are 256-bit `crypto/rand`, stored server-side only as SHA-256 hashes, single-use, 3-minute expiry (consumed atomically). Session tokens likewise hashed at rest; device IDs are never credentials. Traffic is encrypted with TLS dengan cipher AES-256-GCM (ECDHE) using a self-signed certificate pinned by SHA-256 fingerprint in the pairing QR â€” compare it with the host screen before accepting the phone's certificate warning. Session cookies carry the `Secure` flag over HTTPS. Host endpoints (`POST /pairing`, device list/revoke, host transfers) require a host session: on first run you set a 4-8 digit host PIN in the desktop window (or preset `GOXEND_HOST_PIN`), stored only as a scrypt hash; wrong PINs are rate-limited. Device pairing from a phone is unchanged (QR + device cookie). See `docs/architecture.md`.

**Persistence (Phase 5):** devices, session hashes, and transfer history survive restarts in a local JSON state file (default `%LOCALAPPDATA%\GoXend\state.json`, override `GOXEND_STATE_PATH`). Pairing codes stay ephemeral. Transfers that were not finished when the server stopped are marked failed ("interrupted by restart").

Optional env: `GOXEND_ADVERTISE_HOST` sets the IP/host placed in QR pairing URLs (auto-detected: default-route interface first, virtual/tunnel adapters skipped by default).

### Phone can't reach the host (hotspot / unreachable QR)

Work through these in order:

1. **Wrong IP in the QR.** The QR must contain the IP of the network interface that
   shares the phone's hotspot. Check the dashboard note and `ipconfig` â€” e.g. on a
   phone hotspot the PC's Wi-Fi adapter usually gets `192.168.x.x`. If the QR shows a
   virtual-adapter address (VirtualBox `192.168.56.x`, VMware, Hyper-V, Tailscale),
   set it explicitly and restart:
   ```powershell
   $env:GOXEND_ADVERTISE_HOST = "192.168.43.10"   # this PC's Wi-Fi IP on the hotspot
   .\goxend.exe
   ```
2. **Windows Firewall.** Hotspot/Wi-Fi networks are usually *Public*, which blocks
   inbound connections to port 8787. Allow GoXend once (Administrator PowerShell):
   ```powershell
   New-NetFirewallRule -DisplayName "GoXend" -Direction Inbound -LocalPort 8787 -Protocol TCP -Action Allow -Profile Any
   ```
   (Or click **Allow access** when Windows prompts on first run of the built exe.)
3. **Same network, really?** The phone and PC must be on the same hotspot/router â€”
   the PC joined to the phone's hotspot, or both on the same WiFi. Test from the
   phone browser: open `http://<pc-wifi-ip>:8787/api/v1/health` before scanning.

## File transfers (Phase 3)

Transfers run host â†” paired device only, always through the Windows host, and require
recipient acceptance:

```text
pending â†’ accepted â†’ transferring â†’ completed        (rejected / cancelled / failed are terminal)
```

1. On the sender, pick a file + recipient (the host picks a paired device; a phone sends to the host) and **Send request**.
2. The recipient gets a real-time notification (WebSocket) and taps **Accept** (or Reject).
3. The sender taps **Upload**. The file streams to `tmp/<id>.part` under the storage dir while SHA-256 is computed, the declared size is verified, then the file is atomically renamed to `files/<id>.bin`.
4. The recipient downloads with the **Download** button (browser-native download; files are streamed, never loaded fully into memory).
5. Either side can cancel an active transfer; partial files are deleted. Failed/cancelled transfers clean up after themselves.

Storage defaults to `%LOCALAPPDATA%\GoXend\files` (`GOXEND_STORAGE_PATH` to override); limits come from `GOXEND_MAX_FILE_SIZE` (2 GiB) and `GOXEND_MAX_CONCURRENT_FILES` (3 simultaneous streams, else `TRANSFER_BUSY`). Completed files and transfer records persist across restarts (Phase 5): partials are swept at startup and stored files without a completed transfer record are removed as orphans. Try an oversize file to see `PAYLOAD_TOO_LARGE`.

Security: every transfer endpoint authenticates (device cookie or LAN-trusted host) and authorizes by sender/recipient â€” a transfer ID alone grants nothing. File content travels over TLS dengan cipher AES-256-GCM (ECDHE) with a self-signed certificate pinned by fingerprint in the QR code; at rest in `files/` it is stored unencrypted.

## Discovery & connection reliability (Phase 4)

- **mDNS:** the host advertises `_goxend._tcp.local` (`GOXEND_MDNS=false` disables) for native/Bonjour clients. Browsers cannot browse mDNS â€” pairing still uses the QR code.
- **Network changes:** a watcher polls LAN addresses every 5s. On change (new WiFi/hotspot/IP) the dashboard receives `host.network_changed`, refreshes the QR with the new address automatically.
- **Reliable WebSocket:** 15s server ping / 45s read deadline, 25s app heartbeat with pong check, jittered reconnect (1sâ†’30s), state resync (devices/me/transfers) after every reconnect, live/offline status pill, and failed uploads keep their file for one-click retry (new request, recipient accepts again â€” no resumable uploads).

## UX polish, history & persistence (Phase 5)

- **UI:** shadcn-style Radix primitives with Industrial Hazard Neo-Brutalist identity (concrete grey canvas, safety orange marquee/CTA, cobalt badges, 3px black borders, hard shadows, Archivo Black / Space Grotesk / Space Mono, bundled locally) + Lucide icons, Tailwind v4 tokens in `frontend/src/index.css`. Host dashboard is two columns on desktop; address troubleshooting folds into a closed details block.
- **History:** the transfer panel splits into **Active** and **History** tabs. History is read-only: direction, peer, date, size, status, and failure reason, with **Download** still available for completed files you received. No delete action in this phase.
- **Persistence:** write-through JSON state (`state.json`), atomic temp-file + rename writes, corrupt files quarantined to `state.corrupt-<timestamp>.json`. Interrupted (non-terminal) transfers become failed on load; expired sessions are dropped.

## Windows packaging & release (Phase 6)

Prerequisites: Go 1.27+, Node.js 20+, and [NSIS 3.x](https://nsis.sourceforge.io/) (`makensis` on `PATH`).

```powershell
.\scripts\build-windows.ps1 -Version 0.1.0
```

The script builds the frontend into `web/dist`, runs `go vet` and `go test`, generates `resource.syso` (exe icon + version info) from `packaging/windows/goxend.ico`, cross-compiles a single `amd64` GUI binary (`-H=windowsgui`, `CGO_ENABLED=0`, version injected via `-ldflags`), builds `dist/GoXend-<version>-win-amd64-setup.exe` with NSIS, and writes `dist/SHA256SUMS.txt`.

- The installer requires admin elevation to add the inbound TCP firewall rule `GoXend` on port 8787, adds a Start Menu shortcut, and registers an uninstaller.
- Opening GoXend shows the dashboard in a native desktop window (Microsoft Edge WebView2, preinstalled on Windows 10/11); no browser tab opens and no console window flashes. Set `GOXEND_WINDOW=0` before launch for headless/browser mode. If the WebView2 runtime is missing, install it from https://developer.microsoft.com/en-us/microsoft-edge/webview2/.
- No console window: logs go to `%LOCALAPPDATA%\GoXend\goxend.log` (rotated to `.old` at 2 MB); fatal startup errors also show a MessageBox.
- Uninstall removes the exe, shortcut and firewall rule, but keeps `%LOCALAPPDATA%\GoXend` (`files/` and `state.json`) so transfers and pairing history survive reinstall.
- Unsigned builds trigger Windows SmartScreen on first run; code signing is not part of this phase.

## Tests

```powershell
go vet ./...
go test ./... -count=1
cd frontend; npm run build
```

## Status

Phases 1â€“6 complete: foundation, pairing/QR, transfers, discovery/reliability,
UX polish with history + persistence, and Windows installer packaging.
History deletion, resumable uploads and code signing are not implemented. See
[docs/architecture.md](docs/architecture.md).
