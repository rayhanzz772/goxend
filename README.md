# GoXend

**Fast, private file transfer between your Windows PC and your phone — over your local Wi-Fi. No USB cable. No cloud. No internet. No account.**

> **Status: Pre-release (v0.1.0)**
>
> GoXend is feature-complete for its first public preview, but it has not reached a stable 1.0 release. Expect rough edges, and please report anything that breaks. The installer is currently **unsigned**, so Windows SmartScreen will warn on first run (see [Install](#install)).

<!-- TODO before the public post: add a screenshot or a 30-60s demo GIF/video here. -->

## Why GoXend

Moving a file from your PC to your phone usually means a USB cable, a chat app that compresses or limits your files, or uploading your data to someone else's cloud. GoXend skips all of that: your PC hosts a small local server on your own Wi-Fi/hotspot, your phone pairs by scanning a QR code, and files move directly between the two devices.

- **Local only** — works on your home Wi-Fi or a phone hotspot, with no internet connection at all.
- **Private by design** — transfers are encrypted in transit (TLS), pairing is protected by a host PIN, and nothing leaves your network.
- **No account, no app to install on the phone** — the phone uses its normal browser and camera.
- **Real-time** — the recipient accepts or rejects each request, and progress updates live.
- **Persistent** — paired devices and transfer history survive restarts.

## Features

- QR-code pairing with a single-use, expiring token (3 minutes)
- Host PIN gate (4–8 digits) protecting the dashboard, device list, and transfers
- Send files from PC to phone and phone to PC, with recipient approval before anything moves
- Multiple files at once (one transfer per file), up to 2 GiB per file
- Live device online/offline status and transfer progress over WebSocket
- Device revocation that instantly cuts a phone's access
- Transfer history (active and completed/failed), with re-download of received files
- Automatic QR refresh when your PC's network/IP address changes
- mDNS discovery (`_goxend._tcp.local`) for clients that support it
- Single Windows installer: desktop window (WebView2), firewall rule, Start Menu shortcut, uninstaller

## How it works

1. **Install GoXend on your Windows PC** and launch it. On first run, set a 4–8 digit **host PIN**.
2. Open the dashboard. It shows a **QR code** with this PC's address on your network.
3. Connect your phone to the **same Wi-Fi or hotspot**, scan the QR with the camera app, and tap **Pair device**.
4. Pick a file and a recipient, then **Send request**. The other side sees the request in real time and taps **Accept** (or **Reject**).
5. The sender uploads, the recipient downloads. Either side can cancel; failed previews keep the file so you can retry.

Transfers always go through the Windows host (`PC <-> GoXend <-> phone`), and a transfer only starts after the recipient accepts it.

## Requirements

|                          |                                                    |
| ------------------------ | -------------------------------------------------- |
| **PC**                   | Windows 10 or 11 (64-bit)                          |
| **Phone**                | Any modern phone with a browser and camera (Android or iOS) |
| **Network**              | PC and phone on the same Wi-Fi network or hotspot  |
| **Runtime (PC)**         | Microsoft Edge WebView2 (preinstalled on Windows 10/11) |

## Install

1. Download `GoXend-0.1.0-win-amd64-setup.exe` from the [releases](dist/) folder (or build it yourself, see [Build from source](#build-from-source)).
2. Optionally verify the download against `dist/SHA256SUMS.txt`.
3. Run the installer. It asks for administrator rights to add one inbound Windows Firewall rule for GoXend on port **8787**.
4. Because this pre-release build is unsigned, SmartScreen may appear: select **More info -> Run anyway**.
5. Launch GoXend from the Start Menu, set your host PIN, and pair your phone.

Uninstalling GoXend removes the app, shortcut, and firewall rule, but deliberately **keeps your data** in `%LOCALAPPDATA%\GoXend` (received files, paired devices, history) so nothing is lost on reinstall.

## Security model

GoXend is built to be safe to run on a home network — including networks shared with people you do not fully trust:

- **Encrypted in transit.** The server only speaks HTTPS (TLS with AES-256-GCM and ECDHE ciphers). There is no plaintext mode, so file names and contents stay encrypted on the wire. The certificate is self-signed and its SHA-256 fingerprint is pinned in the pairing QR code: compare it with the fingerprint shown on the host screen before accepting the phone's certificate warning.
- **Pairing tokens** are 256-bit random values, stored server-side only as SHA-256 hashes, single-use, and expire after 3 minutes.
- **Host PIN** (4–8 digits) is stored only as a scrypt hash. Wrong attempts are rate-limited (5/minute). Host actions — creating pairings, listing/revoking devices, transfers from the dashboard — require a host session.
- **Sessions** are HttpOnly, `Secure` cookies. Device session tokens are likewise hashed at rest, and revoking a device invalidates its session and closes its connection immediately.
- **Authorization per transfer.** A transfer ID alone grants nothing: only the sender can upload and only the recipient can download.

One honest limitation: **files at rest are not encrypted.** Received files are stored as plain files on the PC's disk (see [Where files are stored](#where-files-are-stored)). Protect the PC itself if the files are sensitive.

## Limits and known limitations

- Windows hosts only for now; phones participate through the browser (no native mobile app yet).
- Both devices must be on the same local network. There is no internet/cloud mode.
- Max file size: **2 GiB** per file. Max simultaneous transfers: **3** (further attempts get `TRANSFER_BUSY`).
- Uploads are **not resumable**: if a transfer is interrupted it fails, and you retry from the start.
- The installer is **unsigned** (SmartScreen warning) and the TLS certificate is self-signed (browser warning on the phone, expected).
- Files are stored unencrypted at rest on the host PC.

## Where files are stored

| Data                | Default location                                  |
| ------------------- | ----------------------------------------------- |
| Received files      | `%LOCALAPPDATA%\GoXend\files`                   |
| Devices & history   | `%LOCALAPPDATA%\GoXend\state.json`              |
| TLS certificate     | beside `state.json`                             |
| Log file            | `%LOCALAPPDATA%\GoXend\goxend.log` (rotates at 2 MB) |

## Configuration

All settings are environment variables; the defaults below work out of the box.

| Variable                      | Default                  | Description                                            |
| ----------------------------- | ------------------------ | ------------------------------------------------------ |
| `GOXEND_PORT`                 | `8787`                   | Listen port                                            |
| `GOXEND_HOST`                 | `0.0.0.0`                | Listen address                                         |
| `GOXEND_HOST_PIN`             | _(unset)_                | Preset the host PIN on first run only (4–8 digits)     |
| `GOXEND_STORAGE_PATH`         | `%LOCALAPPDATA%\GoXend\files` | Where received files are stored                   |
| `GOXEND_STATE_PATH`           | `state.json` beside storage | Persisted devices, sessions, history          |
| `GOXEND_MAX_FILE_SIZE`        | `2147483648` (2 GiB)     | Maximum file size in bytes                             |
| `GOXEND_MAX_CONCURRENT_FILES` | `3`                      | Maximum simultaneous transfers                         |
| `GOXEND_SESSION_TTL`          | `720h` (30 days)         | Paired-device session lifetime                         |
| `GOXEND_ADVERTISE_HOST`       | auto-detected            | IP/hostname placed in QR pairing URLs                  |
| `GOXEND_MDNS`                 | `true`                   | Set to `false` to disable mDNS announcement            |
| `GOXEND_WINDOW`               | `true`                   | Set to `0` for headless/browser mode (no desktop window) |
| `GIN_MODE`                    | `release`                | `debug` / `release` / `test`                           |

## Troubleshooting

**The phone cannot reach the host**

1. **Same network, really?** The phone and PC must be on the same hotspot/router (PC joined to the phone's hotspot, or both on the same Wi-Fi).
2. **Wrong IP in the QR.** The QR must contain the IP of the network interface that shares the phone's hotspot — virtual adapters (VirtualBox `192.168.56.x`, VMware, Hyper-V, Tailscale) can hijack the auto-detected address. Fix it explicitly and restart:

   ```powershell
   $env:GOXEND_ADVERTISE_HOST = "192.168.43.10"   # this PC's Wi-Fi IP on the hotspot
   .\goxend.exe
   ```

3. **Windows Firewall.** Hotspot/Wi-Fi networks are usually *Public*, which blocks inbound traffic. Allow GoXend once (Administrator PowerShell):

   ```powershell
   New-NetFirewallRule -DisplayName "GoXend" -Direction Inbound -LocalPort 8787 -Protocol TCP -Action Allow -Profile Any
   ```

4. **Test before pairing:** from the phone browser open `https://<pc-wifi-ip>:8787/api/v1/health` and accept the certificate warning. Plain `http://` returns `400` by design — GoXend is HTTPS-only.

**The desktop window does not open** — set `GOXEND_WINDOW=0` and use `https://<host-ip>:8787` in a browser instead. If WebView2 is missing, install the [Microsoft Edge WebView2 runtime](https://developer.microsoft.com/en-us/microsoft-edge/webview2/).

## Build from source

**Prerequisites:** Go 1.27+, Node.js 20+, and (for the installer only) [NSIS 3.x](https://nsis.sourceforge.io/) with `makensis` on your `PATH`.

```powershell
# 1. Build the frontend (embedded into the Go binary on the next build)
cd frontend
npm install
npm run build
cd ..

# 2. Build and run the single-file executable
go build -o goxend.exe ./cmd/goxend
.\goxend.exe            # listens on https://0.0.0.0:8787
```

Or produce the full release (GUI binary + NSIS installer + SHA-256 sums in `dist/`):

```powershell
.\scripts\build-windows.ps1 -Version 0.1.0
```

**Tech stack:** Go + Gin (`log/slog`) backend, Gorilla WebSocket, zeroconf/mDNS; React 19 + TypeScript + Vite + Tailwind CSS v4 + Zustand frontend; Edge WebView2 desktop window; NSIS installer.

## Project structure

```text
cmd/goxend/        entry point
internal/          app wiring, config, server, handlers, services, storage, discovery, crypto
frontend/          React + TypeScript UI (builds into web/dist, embedded in the binary)
web/               embedded frontend assets
packaging/windows/ installer (NSIS), icon, version info
scripts/           build-windows.ps1, dev.ps1
docs/              architecture.md, api.md
```

See [docs/architecture.md](docs/architecture.md) for internals and [docs/api.md](docs/api.md) for the HTTP/WebSocket API. Release notes live in [CHANGELOG.md](CHANGELOG.md).

## Roadmap after the pre-release

- Code signing for the installer (removes the SmartScreen warning)
- Resumable uploads for large files on flaky networks
- Native mobile apps and a non-Windows host

## Feedback

Found a bug or have a suggestion? Please open an issue with your GoXend version, Windows version, how the two devices are networked (router vs. phone hotspot), and what you expected to happen. The log file at `%LOCALAPPDATA%\GoXend\goxend.log` helps — but never attach your PIN, pairing links, or `state.json`.

---

GoXend — your files never leave your network.
