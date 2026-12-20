# MingYue (v3) — Private Linux Server Manager & Personal Cloud Portal

**[简体中文](README.md) | [English](README.en.md)**

> Single-binary delivery · Zero-intrusion start · Dual-process least-privilege isolation · On-demand CLI bootstrap · Fluent frosted-glass desktop portal

MingYue is a single-binary server manager and personal cloud portal built for **personal / home Linux servers** (Ubuntu / Debian / Fedora / Arch / Proxmox LXC / homelab mini-PCs). The entire frontend (Vue 3 + Tailwind CSS v4) and pure-Go database (`modernc.org/sqlite`, zero CGO) are embedded into **one standalone executable**.

---

## Quick Start & Installation

### Requirements

- **OS**: Linux (`amd64` / `arm64`, `systemd`-based distros such as Ubuntu / Debian / Fedora / Arch recommended)
- **User**: Install via `sudo` from your regular non-root user so uploaded files share natural ownership with SSH / Docker / Samba

### 1. One-Line Install (Recommended)

Run on your Linux server (automatically detects `amd64` / `arm64`, downloads the latest release, verifies SHA256, and registers both `systemd` services):

```bash
curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash
```

> **Common Install Flags** (pass after `-s --`):
> - Custom listen address:
>   ```bash
>   curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash -s -- --listen :8080
>   ```
> - Allow interactive password `sudo` inside the web terminal (disabled by default to keep `NoNewPrivileges=true`):
>   ```bash
>   curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash -s -- --allow-terminal-sudo
>   ```
> - Pin a specific release tag: `--version v3.0.0`
> - Installing directly as `root`? Specify the unprivileged web service user: `--user <your-username>`

<details>
<summary>Manual single-binary install</summary>

```bash
ARCH=$(dpkg --print-architecture 2>/dev/null || uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
curl -fL "https://github.com/KOPElan/mingyue/releases/latest/download/mingyue-linux-${ARCH}" -o mingyue
chmod +x mingyue
sudo ./mingyue install
```

</details>

### 2. Initial Setup

Open in your browser:

```text
http://<your-server-ip>:7070
```

Complete the 30-second setup wizard to create your admin account and portal title, then enter the frosted-glass desktop portal.

### 3. Enable Privileged Modules On Demand

MingYue starts **completely non-intrusively**: it never installs packages or alters host configs until you opt in. Enable any privileged module from the terminal to automatically **install dependencies + apply isolated config patches + unlock the helper RPC gate** (the Web UI unlocks in real time via SSE):

```bash
# Inspect host environment & module status
mingyue doctor
sudo mingyue feature list

# Enable modules on demand (supports apt / dnf / pacman)
sudo mingyue feature enable docker   # Docker container lifecycle, stats, logs & Compose
sudo mingyue feature enable disk     # Local/CIFS/NFS mounts, fstab block, SMART & spindown
sudo mingyue feature enable samba    # Samba (SMB) shares & dedicated SMB accounts
sudo mingyue feature enable nfs      # NFS exports management
sudo mingyue feature enable network  # Network interfaces & safe rollback-protected changes
sudo mingyue feature enable ops      # Ops Center (processes, systemd units & live logs)
sudo mingyue feature enable terminal # Web PTY terminal (add --allow-sudo to permit password sudo)

# Revoke a module's Web privilege channel anytime
sudo mingyue feature disable <module>
```

### 4. Upgrade & Uninstall

**In-place Upgrade** (preserves all data, portal layout, and unlocked features):

```bash
curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash
```

**Uninstall** (keeps `/var/lib/mingyue` and `/etc/mingyue` by default):

```bash
sudo mingyue uninstall

# Optional full cleanup:
# sudo rm -rf /var/lib/mingyue /etc/mingyue /var/log/mingyue
```

### 5. Handy Maintenance Commands

```bash
mingyue version                                        # Show version & build metadata
mingyue doctor                                         # Check distro, helper socket & dependencies
sudo mingyue user reset-password <username> <password> # Emergency password reset & revoke sessions
journalctl -u mingyue -f                               # Tail web server logs
journalctl -u mingyue-helper -f                        # Tail privileged helper logs
```

---

## Key Features

- **Fluent Frosted-Glass Portal Desktop (`/`)**:
  - Unified **Customize Mode** to add, remove, and drag-reorder **6-column info widgets**, **desktop apps**, and **bottom Dock icons** (with a fixed **All Apps** launcher button and automatic macOS-style overflow popup menu — zero scrollbars).
  - Rich real-time widgets: 2-col standard cards (CPU & Load, Memory & Storage, Live Network, CPU/Memory/Network Sparklines, Top Processes, Weather) and 1-col compact cards (CPU, Memory, Disk, Speed, Uptime, Load, Mini Sparklines, Docker Status, Temperature, Disk I/O, systemd Services, Weather).
  - Light / Dark / System themes, custom wallpaper, adjustable glass blur & opacity, 8 accent palettes, Dock auto-hide, mobile full-screen adaptation, free **Open-Meteo** weather next to the clock, and 3 locales (`zh-CN` / `zh-TW` / `en-US`).
- **All Apps Launchpad (`/apps/all`)**: macOS Launchpad-style borderless squircle launcher with search, sorting, category pills, click-outside-to-close, and jiggle edit mode.
- **Icon Library & iOS Squircle Tiles (`/system/icons`)**: One-click sync/update for **`homarr-labs/dashboard-icons`** (SVG vector format), searchable autocomplete `IconPicker` with live preview, `22.5%` iOS-style squircle radius, and dedicated solid/light/muted surfaces for colorful brand logos.
- **File Manager (`/apps/files`)**: List/grid views, streaming large-file upload/download, multi-select batch actions, online archive/extract, image thumbnails, text/image/video preview, and built-in zero-dependency **WebDAV** (`/dav`).
- **Anydrop Quick Share (`/apps/anydrop`)**: Multi-topic chat-style cross-device transfer (text, link cards, images/videos/files) with category/date filters, keyword search & jump, and QR code direct connect.
- **Docker Manager (`/apps/docker`)**: Container lifecycle, live stats & logs, image pull/prune, Compose stacks (expandable container list) unified under `apps_data_root`, and one-click publish to the portal desktop.
- **App Store & Private Stores (`/apps/store` · `/system/store`)**:
  - Decoupled pluggable store adapters (MingYue Native Store Spec v1 by default, isolated CasaOS compatibility adapter).
  - Unified `<apps_data_root>/<app>/` layout (`compose.yml` alongside app data for single-folder backup/migration), with live running/stopped/missing status dots on portal icons and one-click start or reinstall prompts.
  - **Local Private Stores**: initialize in any custom directory, import from a local directory or Git repo, manage apps in a dedicated UI with automatic `index.json` rebuilds, export ZIP, and push straight to Git.
- **Disk Management (`/apps/disks`)**: Physical disk & partition topology, local / CIFS / NFS mounts with managed `/etc/fstab` block, SMART health checks, and spindown control.
- **Share Management (`/apps/shares`)**: Managed Samba shares (`testparm` validation + rollback + SMB accounts + copyable addresses) and NFS exports (`exportfs -ra` hot reload).
- **Ops Center (`/apps/ops`) & Cron Jobs (`/apps/cron`)**: Process management, systemd services & live journal logs, network interfaces/listening ports, and scheduled Cron tasks with failure alerts.
- **Web Terminal (`/apps/terminal`)**: Built-in xterm.js multi-tab PTY terminal protected by CLI gating and `NoNewPrivileges=true` (opt-in `--allow-terminal-sudo`).
- **System Settings Workbench (`/system/*`)**: Privileges & System Center (helper probe & audit log), Portal Settings, Account Security & Personal Access Tokens (PAT), App Settings (including default `apps_data_root`), Icon Configuration, Store Management, and **Version Check & Config Backup/Restore (`/system/maintenance`)**.

---

## Architecture Highlights

1. **True All-in-One Single Binary**:
   No .NET / Node / Python runtime required, no manual Nginx CORS proxy setup — one executable ships the backend, frontend, and SQLite engine.
2. **Dual-Process Least-Privilege Separation**:
   - `mingyue server`: runs unprivileged as **your regular host user** (`NoNewPrivileges=true`, no `CAP_DAC_OVERRIDE`, no `sudoers`).
   - `mingyue helper`: activated on demand as `root` via `systemd` socket activation (`mingyue-helper.socket`, **0 MB idle RAM**), listening only on `/run/mingyue/helper.sock` (`0660`), executing strictly typed whitelisted RPCs with independent audit logging (zero arbitrary shell execution).
3. **OpenAPI 3.1 Single Source of Truth**:
   Go structs (Huma v2) export `web/openapi.json`, and `openapi-typescript` generates a strictly typed frontend client to keep API contracts locked in sync.

---

## Local Development & Building from Source

Prerequisites: Go (version specified in `go.mod`) and Node.js 22+.

```powershell
# 1. Export OpenAPI 3.1 spec and regenerate frontend TypeScript types
go run ./cmd/mingyue openapi --out web/openapi.json
npm --prefix web run gen:api

# 2. Build frontend production bundle (output to web/dist, embedded via go:embed)
npm --prefix web run build

# 3. Run locally in dev mode (uses ./.mingyue-dev sandbox)
go run ./cmd/mingyue server --dev --listen :7070
```

### Cross-Compiling Linux Single Binaries

On Windows PowerShell (`linux/amd64`, zero-CGO):

```powershell
$env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"
go build -trimpath -ldflags="-s -w" -o dist/mingyue-linux-amd64 ./cmd/mingyue
```

On Linux / macOS:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" -o dist/mingyue-linux-amd64 ./cmd/mingyue
```

### Publishing Releases via GitHub Actions

This repository ships with [release.yml](.github/workflows/release.yml):
- Go to **Actions → Release → Run workflow** and enter a version tag (e.g. `v3.0.0`) to build and publish `mingyue-linux-amd64`, `mingyue-linux-arm64`, and `SHA256SUMS.txt` directly to GitHub Releases (no leftover workflow artifacts);
- Or push a `v*` tag (`git tag v3.0.0 && git push origin v3.0.0`) to trigger a release automatically.
