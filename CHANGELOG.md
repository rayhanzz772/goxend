# Changelog

## 0.1.0

- Foundation: Go/Gin server, health endpoint, embedded React/Vite frontend.
- Pairing via QR (single-use expiring tokens, hashed sessions, HttpOnly cookie), paired device list and revoke.
- Host â†” device file transfers with recipient acceptance, streaming SHA-256 upload, download and cancellation.
- mDNS advertisement, LAN address watcher, QR refresh on network change, reliable WebSocket with reconnect and state resync.
- Transfer history and atomic JSON state persistence across restarts.
- Industrial Hazard UI: safety orange marquee, hazard-striped GX icon, Archivo Black / Space Grotesk / Space Mono, 3px black borders and hard offset shadows.
- Windows packaging: NSIS installer with firewall rule, GUI binary with native WebView2 desktop window (in-process backend, no console flash, `GOXEND_WINDOW=0` for headless), log file and fatal-error MessageBox, version stamping and SHA256 checksums.
- TLS transport security (AES-256-GCM, ECDHE) with self-signed certificate stored beside `state.json`, auto-installed into the Windows user trust store for WebView2, and pinned by SHA-256 fingerprint in the pairing QR (`&fp=â€¦`) for phones.
- Host PIN gate: host endpoints require a host session (PIN set on first run, scrypt-hashed, rate-limited); multi-file sending from the UI.
