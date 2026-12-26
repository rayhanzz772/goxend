GoBridge â€” local wireless file transfer
=======================================

Start: open GoBridge from the Start Menu. It opens in its own desktop window
(Microsoft Edge WebView2, preinstalled on Windows 10/11); no browser tab opens
and no console window flashes. Set GOBRIDGE_WINDOW=0 before launching for
headless mode. If the WebView2 runtime is missing, install it from
https://developer.microsoft.com/en-us/microsoft-edge/webview2/
Dashboard: http://<this-pc-ip>:8787 (also shown in the QR code on the host).
API health: http://127.0.0.1:8787/api/v1/health

Logs: %LOCALAPPDATA%\GoBridge\gobridge.log (rotated to gobridge.log.old at 2 MB)
Transfers and state: %LOCALAPPDATA%\GoBridge\files and %LOCALAPPDATA%\GoBridge\state.json

Firewall: the installer adds an inbound TCP rule for port 8787 named "GoBridge".
If a phone cannot connect, see the troubleshooting section in README.md.

Uninstall: Windows Settings > Apps > GoBridge. Your files and pairing history
in %LOCALAPPDATA%\GoBridge are kept; delete that folder manually if you want
to remove them.

Security: traffic is encrypted with TLS dengan cipher AES-256-GCM (ECDHE) using a self-signed
certificate created on first run. The pairing QR carries its SHA-256
fingerprint â€” compare it with the host screen before accepting the phone's
certificate warning. Files at rest in %LOCALAPPDATA%\GoBridge\files are stored
unencrypted. Run only on a trusted home/hotspot network.
