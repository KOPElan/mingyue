# 明月 MingYue (v3) — 私人 Linux 服务器管家与个人云门户

**[简体中文](README.md) | [English](README.en.md)**

> 单二进制交付 · 零侵入起步 · 双进程最小特权分离 · CLI 按需一键自举 · Fluent 毛玻璃门户桌面

MingYue（明月）是一款专为**个人/家庭 Linux 服务器（Ubuntu / Debian / Fedora / Arch / PVE LXC / 小主机）**打造的单二进制服务器管家与个人云门户。前端静态资源（Vue 3 + Tailwind CSS v4）与纯 Go 数据库（`modernc.org/sqlite`，零 CGO 依赖）全部内置在**唯一一个可执行文件**中，开箱即用。

---
## 界面截图

| 门户桌面 | 全部应用 (Launchpad) |
| :---: | :---: |
| ![Portal Home](docs/screenshots/home.png) | ![All Apps](docs/screenshots/all-apps.png) |
| **文件管理器** | **Anydrop 快传** |
| ![Files](docs/screenshots/files.png) | ![Anydrop](docs/screenshots/anydrop.png) |

---

## 快速开始与安装

### 环境要求

- **操作系统**：Linux（支持 `amd64` / `arm64`，推荐使用带 `systemd` 的 Ubuntu / Debian / Fedora / Arch 等发行版）
- **运行方式**：推荐使用日常普通用户通过 `sudo` 安装（Web 主服务将以该普通用户运行，确保上传的文件与 SSH / Docker / Samba 属主自然一致）

### 1. 一键安装（推荐）

在你的 Linux 服务器终端执行一行命令（自动识别 `amd64` / `arm64` 架构、下载最新 Release、校验 SHA256 并注册双进程 `systemd` 服务）：

```bash
curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash
```

> **常用安装选项**（通过 `-s --` 透传参数）：
> - 自定义监听端口：
>   ```bash
>   curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash -s -- --listen :8080
>   ```
> - 允许网页终端内手输系统密码执行 `sudo`（默认关闭，保持 `NoNewPrivileges=true`）：
>   ```bash
>   curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash -s -- --allow-terminal-sudo
>   ```
> - 指定版本安装：追加 `--version v3.0.0`
> - 如果当前直接以 `root` 身份登录，请显式指定 Web 服务绑定的普通宿主用户：追加 `--user <你的用户名>`

<details>
<summary>手动下载单二进制安装</summary>

```bash
ARCH=$(dpkg --print-architecture 2>/dev/null || uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
curl -fL "https://github.com/KOPElan/mingyue/releases/latest/download/mingyue-linux-${ARCH}" -o mingyue
chmod +x mingyue
sudo ./mingyue install
```

</details>

### 2. 首次初始化与访问门户

安装完成后，浏览器打开：

```text
http://<你的服务器IP>:7070
```

按页面向导 30 秒创建管理员账号与门户标题，即可进入明月毛玻璃门户桌面（支持自定义应用卡片、底部 Dock、实时硬件遥测监控）。

### 3. 按需解锁特权模块

MingYue 坚持**零侵入起步**：刚安装时不会擅自修改宿主机配置或强装软件包，所有敏感系统能力默认锁定。当你需要某个能力时，在服务器终端执行对应命令即可一键完成**依赖安装 + 隔离配置补丁 + 特权通道解锁**（Web 页面会通过 SSE 实时自动解锁，无需刷新）：

```bash
# 查看宿主机体检报告与模块状态
mingyue doctor
sudo mingyue feature list

# 按需启用特权模块（支持自动调用 apt / dnf / pacman 安装缺失依赖）
sudo mingyue feature enable docker   # Docker 容器生命周期管理与日志查看
sudo mingyue feature enable disk     # 本地/CIFS/NFS 磁盘挂载、SMART 体检与休眠
sudo mingyue feature enable samba    # Samba (SMB) 文件共享与访问账号管理
sudo mingyue feature enable nfs      # NFS 高速网络导出管理
sudo mingyue feature enable network  # 网络接口状态与受控变更
sudo mingyue feature enable ops      # 系统运维中心（进程管理、systemd 服务与日志）
sudo mingyue feature enable terminal # 网页仿真终端（默认受限禁止 sudo；追加 --allow-sudo 可放开应急手输密码 sudo）

# 随时撤销某个模块的 Web 特权通道
sudo mingyue feature disable <模块名>
```

### 4. 升级与卸载

**平滑升级**（保留所有数据、门户配置与已解锁的特权状态）：

```bash
curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash
```

**卸载服务**（默认保留 `/var/lib/mingyue` 数据目录与 `/etc/mingyue` 配置目录）：

```bash
sudo mingyue uninstall

# 如需彻底清空所有本地数据与配置，可再手动删除：
# sudo rm -rf /var/lib/mingyue /etc/mingyue /var/log/mingyue
```

### 5. 常用运维命令

```bash
mingyue version                                      # 查看当前版本与构建信息
mingyue doctor                                       # 全面体检发行版、Helper Socket 与依赖
sudo mingyue user reset-password <用户名> <新密码>    # 忘记密码时应急重置并吊销旧会话
journalctl -u mingyue -f                             # 查看 Web 主服务实时日志
journalctl -u mingyue-helper -f                      # 查看特权 Helper 实时日志
```

---

## 核心功能一览

- **Fluent 毛玻璃门户桌面（`/`）**：
  - 统一「定制」编辑模式，集中增删并拖拽排序 **6 格信息卡片**、**桌面应用**与 **底部 Dock 图标**（含固定「全部应用」入口）。
  - 丰富实时信息卡片：2 格标准卡（处理器与系统负载、内存与主存储、实时网络吞吐、CPU/内存/网速折线图、Top 进程）与 1 格紧凑卡（CPU、内存、磁盘、网速、运行时间、负载、折线图、Docker 容器状态、主机温度、磁盘 I/O、系统服务）。
  - 支持亮/暗/跟随系统主题、自定义壁纸、毛玻璃模糊度与透明度、8 套主题色、Dock 自动隐藏、移动端自适应全屏与三语国际化（简体中文 / 繁体中文 / English）。
- **全部应用 Launchpad（`/apps/all`）**：macOS Launchpad 风格无边框 Squircle 大图标启动器，支持搜索、排序、分类筛选与图标微摇编辑模式。
- **图标库与 iOS 比例 Squircle 图标（`/system/icons`）**：一键拉取/更新 `homarr-labs/dashboard-icons`（SVG 矢量格式），新建/编辑应用支持自动补全搜索与实时预览，并为彩色品牌 Logo 配备专属纯白/灰白/多色系实体微渐变底色。
- **文件管理器（`/apps/files`）**：列表/网格视图、流式大文件上传下载、多选批量移动/复制/删除与在线压缩/解压、图片缩略图、文本/图片/视频在线预览、内置零依赖 **WebDAV**（`/dav`）。
- **Anydrop 快传（`/apps/anydrop`）**：多主题聊天式跨设备快传（文字、链接卡片、图片/视频/附件），支持主题内分类/日期筛选、关键字检索定位与二维码直连。
- **Docker 容器管理（`/apps/docker`）**：容器启停/重启/资源统计/日志流、镜像拉取/清理、Compose 堆栈管理（支持展开查看关联容器），统一使用 `apps_data_root` 目录，支持一键发布容器端口到门户桌面。
- **应用商店与私有商店（`/apps/store` · `/system/store`）**：
  - 独立插件化商店适配器（默认使用 MingYue 原生 Store Spec v1，兼容隔离的 CasaOS 适配器）。
  - 支持统一数据目录 `<apps_data_root>/<应用名>/`（`compose.yml` 与持久化数据同目录，便于单目录备份迁移），桌面图标实时展示运行/未启动/不存在状态角标，支持一键启动或跳转重装。
  - **本地私有商店**：支持自定义存储目录初始化、从本地目录或 Git 仓库导入、独立页面可视化增删改应用、自动重建 `index.json`、导出 ZIP 及直接推送到 Git 仓库。
- **磁盘管理（`/apps/disks`）**：物理磁盘与分区拓扑、本地 / CIFS / NFS 挂载与 `/etc/fstab` 托管块持久化、SMART 健康体检、硬盘电源休眠控制。
- **共享管理（`/apps/shares`）**：Samba 共享目录托管（`testparm` 校验防损坏 + 自动回滚 + 独立 SMB 账号管理 + 一键复制连接地址）与 NFS 导出托管（`exportfs -ra` 热重载）。
- **运维中心（`/apps/ops`）与计划任务（`/apps/cron`）**：进程管理、systemd 服务管理与实时日志流、网络接口/监听端口总览，以及独立的 Cron 定时任务调度与失败告警。
- **终端（`/apps/terminal`）**：内置 xterm.js 多标签网页仿真终端，默认通过 CLI 门禁与 `NoNewPrivileges=true` 保护，可按需通过 `--allow-terminal-sudo` 显式放开应急手输密码提权。
- **系统设置工作台（`/system/*`）**：特权与系统中心（Helper 实测与特权审计流水）、门户设置、账户安全与 PAT 访问令牌、应用设置（含默认应用数据目录）、图标配置、商店管理、**版本检测与配置备份恢复（`/system/maintenance`）**。


## 核心架构亮点

1. **真正 All-in-One 单二进制交付**：
   无需安装 .NET / Node / Python 运行时，无需手工配置 Nginx 反向代理解决跨域，单个文件即包含全部前后端与数据库引擎。
2. **双进程最小特权分离（安全 + 文件属主自然一致）**：
   - `mingyue server`：以**你的日常宿主用户**非特权运行（`NoNewPrivileges=true`），不挂 `CAP_DAC_OVERRIDE`，无需配置 `sudoers`。
   - `mingyue helper`：由 `systemd` Socket Activation（`mingyue-helper.socket`）按需以 `root` 唤醒（平时空闲 **0 MB 内存占用**），仅监听本地 `/run/mingyue/helper.sock`（`0660`），严格执行强类型白名单 RPC 与独立特权审计（严禁任意 Shell 执行）。
3. **OpenAPI 3.1 单一事实源**：
   由后端 Go 结构体（Huma v2）自动导出 `web/openapi.json`，并通过 `openapi-typescript` 生成前端严格类型客户端，彻底杜绝前后端接口脱节。

---

## 本地开发与从源码构建

前置依赖：Go（版本见 `go.mod`）与 Node.js 22+。

```powershell
# 1. 导出后端 OpenAPI 3.1 规范并同步前端 TypeScript 类型
go run ./cmd/mingyue openapi --out web/openapi.json
npm --prefix web run gen:api

# 2. 构建前端生产静态包（输出至 web/dist，由 go:embed 自动嵌入）
npm --prefix web run build

# 3. 本地开发模式一键启动（使用 ./.mingyue-dev 沙箱目录并自动拉起本地 Helper Socket）
go run ./cmd/mingyue server --dev --listen :7070
```

### 手动交叉编译 Linux 单二进制

在 Windows PowerShell 中编译 `linux/amd64` 零 CGO 静态二进制：

```powershell
$env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"
go build -trimpath -ldflags="-s -w" -o dist/mingyue-linux-amd64 ./cmd/mingyue
```

在 Linux / macOS 中编译：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" -o dist/mingyue-linux-amd64 ./cmd/mingyue
```

### 通过 GitHub Actions 发布新版本

本仓库已内置 [release.yml](.github/workflows/release.yml) 工作流：
- 在 GitHub 仓库的 **Actions → Release → Run workflow** 中填写版本号（例如 `v3.0.0`）即可一键构建并发布 `mingyue-linux-amd64`、`mingyue-linux-arm64` 与 `SHA256SUMS.txt` 至 GitHub Releases（不保留中间产物）；
- 或直接推送 `v*` 标签（如 `git tag v3.0.0 && git push origin v3.0.0`）自动触发发布。
