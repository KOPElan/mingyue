<a href="https://mingyue.pidanlabs.com/en/">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="web/public/mingyue.svg">
    <img src="web/public/mingyue-light.svg" width="112" alt="MingYue">
  </picture>
</a>

# MingYue — Private Linux Server Manager & Personal Cloud Portal

**[简体中文](README.md) | [English](README.en.md) | [Website](https://mingyue.pidanlabs.com/en/)**

> Single-binary delivery · Zero-intrusion start · Dual-process least-privilege isolation · On-demand CLI bootstrap · Liquid Glass desktop portal

MingYue is a single-binary server manager and personal cloud portal built for **personal / home Linux servers** (Ubuntu / Debian / Fedora / Arch / Proxmox LXC / homelab mini-PCs). The entire frontend (Vue 3 + Tailwind CSS v4 + [MingYue UI](https://github.com/KOPElan/mingyue-ui) Liquid Glass design system) and pure-Go database (`modernc.org/sqlite`, zero CGO) are embedded into **one standalone executable**.

[Quick start](#quick-start--installation) · [Key features](#key-features) · [Latest release](https://github.com/KOPElan/mingyue/releases/latest)

## Agent Hub

**Run AI agents on your server.** Link a project to a working directory and use an `@` mention to assign a task to **Codex CLI, GitHub Copilot CLI or Antigravity CLI**. Work continues after you close the browser. MingYue notifies you when a request needs approval or a change is ready for review.

For example, ask an agent to make album search ignore surrounding spaces and add regression tests. Attach a screenshot to illustrate the problem. Check the command and working directory before granting approval, then review the implementation and tests in a read-only Git diff. Ask for revisions in the same thread.

[Explore Agent Hub](https://mingyue.pidanlabs.com/en/#agent-hub) · [Enable and configure](#agent-hub-setup)

## Screenshots

These screenshots use sample data. Select an image to view it at full size.

| Agent Hub overview and command approvals | Task discussion and results |
| :---: | :---: |
| [![Agent Hub overview and command approvals](docs/screenshots/agents-en-US.jpg)](docs/screenshots/agents-en-US.jpg) | [![Task discussion and results](docs/screenshots/task-en-US.jpg)](docs/screenshots/task-en-US.jpg) |
| **Git diff review** | **Desktop and live system metrics** |
| [![Git diff review](docs/screenshots/diff-en-US.jpg)](docs/screenshots/diff-en-US.jpg) | [![Desktop and live system metrics](docs/screenshots/desktop-en-US.jpg)](docs/screenshots/desktop-en-US.jpg) |
| **File manager and WebDAV** | **Docker containers and resource usage** |
| [![File manager and WebDAV](docs/screenshots/files-en-US.jpg)](docs/screenshots/files-en-US.jpg) | [![Docker containers and resource usage](docs/screenshots/docker-en-US.jpg)](docs/screenshots/docker-en-US.jpg) |
| **Web terminal and multilingual CLI** | **Scheduled jobs and run history** |
| [![Web terminal and multilingual CLI](docs/screenshots/terminal-en-US.jpg)](docs/screenshots/terminal-en-US.jpg) | [![Scheduled jobs and run history](docs/screenshots/cron-en-US.jpg)](docs/screenshots/cron-en-US.jpg) |

[All apps](docs/screenshots/all-apps.png) · [Anydrop](docs/screenshots/anydrop.png)

## v1.3.1 · CLI version display and file icons

- The CLI shows the installed version after a successful installation or upgrade. In an interactive terminal, `mingyue`, `mingyue --help` and `mingyue doctor` show `MingYue v1.3.1` below the crescent. The output formats of `mingyue version` and `mingyue doctor --json` are unchanged.
- In Notes, Anydrop, Agent tasks and comments, select the folder icon to link a server file or the paperclip to upload an attachment.

[Download v1.3.1](https://github.com/KOPElan/mingyue/releases/tag/v1.3.1) · [Full changelog](https://github.com/KOPElan/mingyue/compare/v1.3.0...v1.3.1)

## v1.3.0 · App handoffs, desktop widgets and global search

Write a checklist in Notes, link files on your server and select the robot icon to hand the work to an Agent. Pin the task to your desktop to follow its progress while you work in other apps. When a command needs approval, select the notification to return to the task.

### Global search, quick actions and background jobs

- Press **Ctrl + K** or **⌘ + K**, or select the search icon on the desktop or Dock. Open matching notes, Agent projects and tasks directly. Archived results are labeled. Projects and tasks appear only when Agent Hub is enabled.
- Leave the search field empty to start a note or an Agent task, or to open Terminal or Files. A new task opens a form where you choose the project and recipient before submitting.
- Check **Refresh history** in the App Store or **Installation history** in Agent Hub settings. Jobs continue after you close the page. Only failures and interruptions trigger notifications. Restarting the service does not rerun installations.

### Desktop widgets, file handoff and synced notifications

- Keep notes, Anydrop topics and Agent tasks on the desktop. Each record has its own widget. Selecting the same record again brings its widget forward. Pending approvals and all 23 portal cards support widgets too. Card controls appear only in Customize mode.
- Use the top-right control to move File Manager into a single widget showing the current directory. In Terminal, use the icon next to a tab title to move just that session. Moving the last tab closes the app. Returning a tab keeps its connection. Reloading the page requires a manual reconnect.
- Select files in File Manager, choose the robot icon (**Delegate this work to an Agent**), review the linked files and select a project before saving a draft or dispatching the task. The Agent takes a fresh working copy when execution starts.
- Notifications and read status sync across online sessions for the same account. Open a notification to jump to its Agent task or Anydrop message.

### Linked server files and uploaded attachments

In Notes, Anydrop, Agent tasks or comments, choose the folder icon (**Link server files**). Each download reads the latest file at that path, including any replacement. Moving or deleting the file or revoking access makes the link unavailable. Removing a link, deleting its record or running attachment cleanup leaves the source file intact.

To keep a specific version, choose the paperclip icon to upload it as an attachment. Anydrop still manages its uploads. Tokens restricted to Anydrop cannot create or download server file links.

Choose the robot icon (**Delegate this work to an Agent**) in Notes to review or remove attachments and links, select a project and save a draft or dispatch the task. Deleting the original note leaves the task’s attachments intact. People who can view the task can read these files. Dispatch may share them with a model provider.

Under Scheduled Jobs, filter for system jobs to run attachment cleanup or view its history. MingYue checks daily at 03:17 server local time for temporary uploads and unreferenced managed files past the 24-hour grace period. Manual runs follow the same rules and leave the next scheduled run unchanged. Older notes join the shared store on first handoff. Existing Agent files keep their original paths.

### Upgrade and rollback

- Save drafts and let terminal commands and Agent tasks finish. Stop the services and back up the entire data and configuration directories (by default, `/var/lib/mingyue` and `/etc/mingyue`). Back up Anydrop storage, app data and linked source files separately. The settings JSON excludes attachments.
- Upgrade Web and Helper together. Keep existing attachment directories in place. A second server can no longer take over the same data directory, even on another port. Older versions lack this protection, so use a separate copy for trials.
- To roll back, save any new data separately, stop the services and restore the matching binary, data and configuration from the same backup.

[Download v1.3.0](https://github.com/KOPElan/mingyue/releases/tag/v1.3.0) · [All changes since v1.2.8](https://github.com/KOPElan/mingyue/compare/v1.2.8...v1.3.0) · [System capabilities and roadmap (Chinese)](docs/system-capabilities.md)

<details>
<summary>Changes in v1.2.0 through v1.2.8</summary>

## v1.2.8 · Automatic App Store refresh

- **On your first visit**, the store loads each source independently. Official MingYue apps appear as soon as they are ready, even if CasaOS is still downloading or fails to load.
- **On later visits**, the store shows cached apps immediately. It refreshes each remote source in the background if its last successful refresh was more than 24 hours ago. You can also refresh manually at any time.
- **When the catalog changes**, select **Reload** to see the new content with your filters intact. If you close the store, the refresh continues and the next visit shows the latest cache. A failed refresh leaves cached apps available.

[Download v1.2.8](https://github.com/KOPElan/mingyue/releases/tag/v1.2.8) · [All changes since v1.2.7](https://github.com/KOPElan/mingyue/compare/v1.2.7...v1.2.8)

## v1.2.7 · Notes, sticky notes and Agent delegation

- **Notes** saves as you type. Combine text, checklists and attachments in one note. Search the text or attachment names from the title bar, then archive the note when you’re done.
- **Sticky notes** let you keep one note on the portal desktop. Drag the title bar to move it. App windows cover it by default. Use the pin to keep it on top. Checking an item updates the original note, which stays in Notes when you close the sticky note.
- the robot icon (**Delegate this work to an Agent**) opens an editable task form from the Notes toolbar. In v1.2.7, it copied the title, text and Markdown checklist. Files had to be attached separately. Choose a project and an Agent, or save a draft. The task is created only when you submit the form.
- **Task summaries** remember whether you left them expanded or collapsed, separately for each account and task in the same browser.
- **Editing and search** improvements keep text in place when a save fails. Retry at the bottom of the editor. Search fields in several apps now align with the center of the entire title bar.
- **App windows** share a centered unlock guide. A single loading animation covers navigation and the first data request when opening apps, visiting Settings or returning home. On wide screens, hiding the Dock automatically frees up to 64 extra pixels of window height.

[Download v1.2.7](https://github.com/KOPElan/mingyue/releases/tag/v1.2.7) · [All changes since v1.2.6](https://github.com/KOPElan/mingyue/compare/v1.2.6...v1.2.7)

## v1.2.6 · CLI installation and model selection in Agent Hub

- **Quick install** installs missing Codex, GitHub Copilot and Antigravity CLIs after you review the official command. Track progress and see the detected version, then sign in from a terminal.
- **Model selection** lets you search the CLI’s list by name or ID, keep the CLI default, or enter a custom ID. The reasoning menu uses the levels reported for the selected model. The source label distinguishes live results, cache and reference suggestions.
- **Run details** distinguish the model requested from what the CLI reports. If the CLI declines a model or reasoning override, the task shows a warning.

[Download v1.2.6](https://github.com/KOPElan/mingyue/releases/tag/v1.2.6) · [All changes since v1.2.5](https://github.com/KOPElan/mingyue/compare/v1.2.5...v1.2.6)

## v1.2.5 · Agent Hub queues and safer maintenance

Tasks in the same working directory run in order. Pending approvals hold the queue and queued tasks require confirmation after a restart. The release also adds checks for file deletion, Compose removal, upgrades and settings backups.

[Release notes for v1.2.5](https://github.com/KOPElan/mingyue/releases/tag/v1.2.5)

## v1.2.4 · Desktop cards, settings forms and Agent Hub messages

- **Desktop cards** now use [MingYue UI 0.3.4](https://github.com/KOPElan/mingyue-ui/tree/v0.3.4). CPU, memory, storage and network cards use consistent icon sizes. Values, units and descriptions adapt to light and dark themes.
- **Agent and store settings** let you click a label to focus its field. The project directory hint is linked to its input, and store sources have separate labels for the name and URL. Buttons and long error messages wrap on narrow screens.
- **Agent Hub** uses the same formatting for task conversations and Markdown file previews. Lists retain their bullets and numbering. Code blocks have a single border, and long lines scroll horizontally inside the block.

[Download v1.2.4](https://github.com/KOPElan/mingyue/releases/tag/v1.2.4) · [All changes since v1.2.3](https://github.com/KOPElan/mingyue/compare/v1.2.3...v1.2.4)

## v1.2.3 · Web terminal

The first terminal tab now displays output as soon as it connects. Closing or reconnecting a tab discards pending connection attempts. Tab labels and toolbar hints follow the interface language.

## v1.2.2 · CLI and installer languages

Choose Simplified Chinese, Traditional Chinese or English. Language precedence is `--lang`, `MINGYUE_LANG`, `LC_ALL`, `LC_MESSAGES`, then `LANG`. Unrecognized environment locales fall back to Simplified Chinese. Invalid explicit flags report an error. Web preferences are independent. JSON, version output and command names stay unchanged. External tools use their own locales.

```bash
mingyue --lang en-US doctor
MINGYUE_LANG=zh-TW mingyue feature list
curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash -s -- --lang en-US
```

## v1.2.1 · A new crescent for the portal and CLI

The [MingYue website](https://mingyue.pidanlabs.com/en/), setup wizard, sign-in screen, default portal icon and browser tab now share a character-based crescent. Custom portal icons are preserved.

Interactive terminals show the ASCII crescent on `mingyue --help`, `mingyue doctor` and successful installation. Set `NO_COLOR=1` to disable logo colors. Pipes, redirected output, `doctor --json` and `version` retain their previous formats.

## v1.2.0 · A unified interface and better mobile navigation

- **Portal and app windows** now share MingYue UI 0.3.3 across cards, toolbars, forms, menus, and dialogs. Light mode has softer button shadows, dialogs are easier to read, and image previews support keyboard navigation.
- **Navigation and search** use side drawers on narrow screens in Settings, Files, Anydrop, and Agent Hub. Tap the search icon in seven apps to expand the field. Tapping outside collapses it without clearing filters. Hover over a collapsed desktop sidebar icon to see its label.
- **Dock and tables** adapt to the available space. The Dock retains drag sorting, touch activation, and an overflow menu. Eight tables switch to cards or compact rows. Mobile layouts account for the on-screen keyboard and safe areas, and respect reduced motion and transparency preferences.
- **File Manager** renders up to 60 items per page in both list and grid views. Shift-select across pages, select the current page, or select all filtered results. Switching folders during creation or extraction no longer redirects the operation to the wrong folder.
- **Anydrop and Settings** improve date filtering, topic menus, and landscape input. Agent Hub adds accessible labels to the mention editor. Live portal previews preserve unsaved edits, and forms support password visibility controls and native validation.
- **App Store** uses the same settings for preflight, directory preparation, and installation. Editing them stops the current deployment. The Helper normalizes stack names, removes only verified empty directories created during this attempt on failure, and tries to restore the previous `compose.yml`.

[Download v1.2.0](https://github.com/KOPElan/mingyue/releases/tag/v1.2.0) · [All changes since v1.1.7](https://github.com/KOPElan/mingyue/compare/v1.1.7...v1.2.0)

</details>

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
> - Pin a specific release tag: `--version v1.3.1`
> - Installing directly as `root` for the first time? Specify the unprivileged web service user: `--user <your-username>`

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

If a reverse proxy terminates HTTPS or rewrites the host, set `MINGYUE_PUBLIC_URL=https://portal.example.com` for the server process and restart it. Mobile pairing uses this origin, including an optional port and no path. By default the server uses the request host and TLS state and ignores forwarding headers.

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
sudo mingyue feature enable agents   # Agent Hub workbench (multi-agent collaboration & approvals)

# Revoke a module's Web privilege channel anytime
sudo mingyue feature disable <module>
```

#### Agent Hub setup

1. Enable Agent Hub on the server with `sudo mingyue feature enable agents`. Open **Settings → Agent Hub** (`/system/agents`).
2. If the CLI is missing, choose **Quick install** on Linux amd64 or arm64. Review the official source and command, then confirm. MingYue runs the vendor script as the web service user in that user’s home, without sudo. It checks the version automatically. If you already have a CLI, check the detected path or save a custom path.
3. In a terminal as the same user, run the sign-in command shown in settings. For quick installs, use `~/.local/bin/codex login`, `~/.local/bin/copilot` or `~/.local/bin/agy`. Create or edit an Agent, select the CLI and refresh the models. For a first run, leave the model and effort at **CLI default**.
4. Add a project directory in **Agent Hub** (`/apps/agents`). Start in approval mode and type `@` in a task to choose an Agent.

MingYue reuses successful model lists for ten minutes. Refresh to query the CLI after signing in or changing accounts. If discovery fails, MingYue uses the last successful list for that CLI configuration, then the [public reference catalog](https://github.com/KOPElan/mingyue-store/tree/main/agents) or its bundled offline copy. The catalog request contains no account or project data. Model access depends on the account. You can enter a model ID manually.

Codex uses `codex app-server`. GitHub Copilot and Antigravity use ACP via `copilot --acp --stdio` and `agy acp`, respectively. Model, reasoning effort and approval options depend on the CLI and its version.

**Tasks in one working directory run in dispatch order.** Submit several tasks, then use **Queued** to see their positions and predecessors. Leaving the queue keeps the task. A pending approval holds the queue. The next task starts when the current run finishes, fails or stops. Different directories can run concurrently. Tasks share files, so the Git diff can include changes from earlier runs.

Restarting the service interrupts active runs and expires pending approvals. Review the files, then confirm each queued task in order. To continue an interrupted task, send follow-up instructions with `@Agent` in its original thread.

### 4. Upgrade & Uninstall

Back up configuration and application data before upgrading. Update both Web and Helper services with the same binary, then run `mingyue version` and `mingyue doctor` to verify the version and service status.

The JSON snapshot in **Updates & Backup** (/system/maintenance) includes portal preferences and widgets, alert thresholds and cooldown, app shortcuts and file bookmarks. Keep it private because it can contain personal links, locations and paths. Back up application data, media, Agent tasks and Cron definitions separately. Include the full SQLite database, the managed attachment directory and the original files behind any links you want to preserve.

Restore only overwrites portable settings present in the snapshot. Non-empty shortcut and bookmark lists replace their local counterparts. Older v1 snapshots still work. Server identity, accounts, sessions, webhooks, Agent environment variables, host directories and access settings stay local. Never share older backups because they may contain credentials.

For custom Store API clients, if directory preparation returns a `preparation_id`, pass it to the install request for the same stack within five minutes. The ID is single-use. Sending `created_dirs` or `rollback_on_failure` alone no longer authorizes directory removal.

**In-place Upgrade** (preserves all data, portal layout, unlocked features, service identity, and listen address):

```bash
curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash
```

Upgrades can be run by any administrator with sudo privileges or by root; the web service keeps its original unprivileged account. Existing installations migrate the identity and listen address from their managed systemd unit to root-managed `/etc/mingyue/install.json`, retained on uninstall. Pass `--listen` to change the address explicitly; upgrades refuse silent identity changes via `--user`. If a previous install already changed file ownership, back up the data and inspect the service account, data directory, and database ownership before retrying. The installer never recursively changes retained file ownership. Legacy uninstalls that did not retain an address require the previous custom address to be specified explicitly.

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

- **Liquid Glass Portal Desktop (`/`)**:
  - Unified Liquid Glass visual language with refractive floating capsules and bottom Dock, borderless desktop icons, consistent frosted-glass backgrounds across windowed and fullscreen app modes (Dock auto-hides in fullscreen/maximized views to reclaim full viewport), centered header search & refresh slots, summarized clickable notifications, and a reusable `PathInput` autocomplete component.
  - Unified **Customize Mode** to add, remove, and drag-reorder **6-column info widgets**, **desktop apps**, and **bottom Dock icons** (with a fixed **All Apps** launcher button and automatic macOS-style overflow popup menu — zero scrollbars).
  - Rich real-time widgets: 2-col standard cards (CPU & Load, Memory & Storage, Live Network, CPU/Memory/Network Sparklines, Top Processes, Weather) and 1-col compact cards (CPU, Memory, Disk, Speed, Uptime, Load, Mini Sparklines, Docker Status, Temperature, Disk I/O, systemd Services, Weather, **Agent Hub Status**).
  - Light / Dark / System themes, custom wallpaper, adjustable glass blur & opacity, 8 accent palettes, Dock auto-hide, mobile full-screen adaptation, free **Open-Meteo** weather next to the clock, and 3 locales (`zh-CN` / `zh-TW` / `en-US`).
- **[Agent Hub](#agent-hub)** brings approvals, running tasks and pending reviews across projects into one overview. Archive projects or open their folders in Files. Tasks support drafts, attachments, Markdown, live output, step tracking, file previews and Git diffs. Configure profiles per agent and choose approval or unattended mode per task.
- **All Apps Launchpad (`/apps/all`)**: macOS Launchpad-style borderless squircle launcher with centered header search & sort, centered category pills, a unified edit/new action capsule, click-outside-to-close, and jiggle edit mode.
- **Icon Library & iOS Squircle Tiles (`/system/icons`)**: One-click sync/update for **`homarr-labs/dashboard-icons`** (SVG vector format), searchable autocomplete `IconPicker` with live preview, `22.5%` iOS-style squircle radius, and dedicated solid/light/muted surfaces for colorful brand logos.
- **File Manager (`/apps/files`)**: Locked top toolbar with independent file-list scrolling, paginated list and grid views, cross-page selection, streaming large-file upload/download, in-place single-capsule batch toolbar on multi-select (zero list jump), online archive/extract, image thumbnails, text/image/video preview, and built-in zero-dependency **WebDAV** (`/dav`).
- **Notes (`/apps/notes`)** saves as you type. Mix text, checklists and attachments in one note. Press Enter for another item or press Enter on an empty item to resume normal text. Paste screenshots, drop files, search by text or filename, pin notes, and archive or restore them manually. Each note supports up to 64 files of up to 20 MB each.
  - Select **Sticky note** to put the current note on your portal desktop. Drag the title bar to move it. Checking an item updates the original note. The sticky note sits behind app windows by default. Use the pin to turn on **Always on top**. Closing it keeps the original note.
- **Anydrop Quick Share (`/apps/anydrop`)**: Multi-topic chat-style cross-device transfer (text, link cards, images/videos/files) with header-integrated search & filter view (date + category filters with jump-to-message highlighting), floating icon-only controls & bottom composer over the chat stream, and QR code direct connect.
- **Docker Manager (`/apps/docker`)**: Container lifecycle, live stats & logs, image pull/prune integrated onto the Engine status row, Compose stacks (expandable container list) unified under `apps_data_root`, and one-click publish to the portal desktop.
- **App Store & Private Stores (`/apps/store` · `/system/store`)**:
  - The store opens from cache. Remote sources refresh in the background on first use or when their last successful sync was over 24 hours ago. New catalogs appear as each source finishes. If you are already browsing cached apps, choose **Reload** to see changes. Closing the store lets downloads finish, and you can still refresh manually.
  - Decoupled pluggable store adapters (MingYue Native Store Spec v1 by default, isolated CasaOS compatibility adapter) with centered header search, pagination & per-category counts, and split detail/install wizard (configurable fields & screenshot lightbox).
  - Unified `<apps_data_root>/<app>/` layout (`compose.yml` alongside app data for single-folder backup/migration; automatically locked when existing app dirs are present), live running/stopped/missing status dots on portal icons, and one-click start or reinstall prompts.
  - **Local Private Stores**: initialize in any custom directory, import from a local directory or Git repo, full `app.json` visual editor (`dashboard-icons` picker, asset/screenshot uploads, custom fields & timestamps), automatic `index.json` rebuilds, export ZIP, and push straight to Git.
- **Disk Management (`/apps/disks`)**: Physical disk & partition topology, local / CIFS / NFS mounts with managed `/etc/fstab` block, SMART health checks, and spindown control.
- **Share Management (`/apps/shares`)**: Managed Samba shares (`testparm` validation + rollback + SMB accounts + copyable addresses) and NFS exports (`exportfs -ra` hot reload).
- **Ops Center (`/apps/ops`) & Cron Jobs (`/apps/cron`)**: Process management, systemd services & live journal logs, network interfaces/listening ports, and scheduled shell commands or webhooks with run history, duration and failure alerts.
- **Web Terminal (`/apps/terminal`)**: Built-in xterm.js multi-tab PTY terminal protected by CLI gating and `NoNewPrivileges=true` (opt-in `--allow-terminal-sudo`).
- **Mobile Companion APIs**: Device login, QR pairing, short-lived media tickets, and WebView bridge endpoints for secure mobile companion integration.
- **System Settings Workbench (`/system/*`)**: **System Center** (helper probe & audit log), **Portal Settings**, **Account** (security & Personal Access Tokens), **App Settings** (including default `apps_data_root`), **Agent Hub**, **Icon Settings**, **Store Settings**, and **Updates & Backup (`/system/maintenance`)**.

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

## Standalone Design System (MingYue UI)

MingYue's Liquid Glass 4-layer optical surface spec, zero-framework CSS primitives, and reusable Vue 3 components are extracted into the open-source companion repository **[KOPElan/mingyue-ui](https://github.com/KOPElan/mingyue-ui)** (MIT):

- **`@mingyue-ui/core`**: Zero-framework `my-*` CSS primitives, dark/light tokens, unified control height scale (`26 / 32 / 36 / 42px`), and Chromium SVG lens refraction engine;
- **`@mingyue-ui/vue`**: Vue 3 components (`MyNavbar`, `MyNavList`, `MyCard`, `MyDock`, `MyWindowModal`, `MyAppShell`, `MyDataTable`, `MyDrawer`, `MyCommandPalette`, `MyNotificationBell`, `MyIconPicker`, etc.), `v-my-glass`, and Teleport overlays;
- **`@mingyue-ui/ai`**: `llms.txt`, `manifest.json`, Agent `SKILL.md`, and static compositor guardrails (`mingyue-ui check`) to prevent nested-blur regressions.

The current source uses MingYue UI 0.3.4 for themes, glass surfaces, and shared controls. Tailwind CSS v4 handles page layouts, spacing, and responsive breakpoints. See the [integration notes and upstream checklist (Chinese)](docs/mingyue-ui.md).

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
- Go to **Actions → Release → Run workflow** and enter a new version tag (`vX.Y.Z`) and release notes to build and publish `mingyue-linux-amd64`, `mingyue-linux-arm64`, and `SHA256SUMS.txt` directly to GitHub Releases (no leftover workflow artifacts);
- Or push a `v*` tag to publish with auto-generated release notes.
