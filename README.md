<a href="https://mingyue.pidanlabs.com/">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="web/public/mingyue.svg">
    <img src="web/public/mingyue-light.svg" width="112" alt="MingYue">
  </picture>
</a>

# 明月 MingYue — 私人 Linux 服务器管家与个人云门户

**[简体中文](README.md) | [English](README.en.md) | [官网](https://mingyue.pidanlabs.com/)**

> 单二进制交付 · 零侵入起步 · 双进程最小特权分离 · CLI 按需一键自举 · Liquid Glass 液态玻璃门户桌面

MingYue（明月）是一款专为**个人/家庭 Linux 服务器（Ubuntu / Debian / Fedora / Arch / PVE LXC / 小主机）**打造的单二进制服务器管家与个人云门户。前端静态资源（Vue 3 + Tailwind CSS v4 + [MingYue UI](https://github.com/KOPElan/mingyue-ui) 液态玻璃设计系统）与纯 Go 数据库（`modernc.org/sqlite`，零 CGO 依赖）全部内置在**唯一一个可执行文件**中，开箱即用。

[快速安装](#快速开始与安装) · [核心功能](#核心功能一览) · [最新版本](https://github.com/KOPElan/mingyue/releases/latest)

## Agent Hub

**让 Agent 在服务器上工作。** 在项目里绑定工作目录，用 `@` 把任务交给 **Codex CLI、GitHub Copilot CLI 或 Antigravity CLI**。关掉浏览器，任务仍会继续。明月会在需要审批或验收时通知你。

比如，搜索相册时多输入一个空格就找不到结果。你可以附上截图，让 Agent 忽略搜索词首尾的空格并补充测试。遇到命令审批时，先核对工作目录和命令。完成后打开只读 Git Diff，检查实现和测试，再决定是否继续修改。

[查看 Agent Hub 演示](https://mingyue.pidanlabs.com/#agent-hub) · [启用与配置](#agent-hub-设置)

## 界面截图

截图使用演示数据，点击可查看大图。

| Agent Hub 概览与命令审批 | 任务对话与执行结果 |
| :---: | :---: |
| [![Agent Hub 概览与命令审批](docs/screenshots/agents-zh-CN.jpg)](docs/screenshots/agents-zh-CN.jpg) | [![任务对话与执行结果](docs/screenshots/task-zh-CN.jpg)](docs/screenshots/task-zh-CN.jpg) |
| **Git Diff 改动验收** | **桌面与实时系统监控** |
| [![Git Diff 改动验收](docs/screenshots/diff-zh-CN.jpg)](docs/screenshots/diff-zh-CN.jpg) | [![桌面与实时系统监控](docs/screenshots/desktop-zh-CN.jpg)](docs/screenshots/desktop-zh-CN.jpg) |
| **文件管理与 WebDAV** | **Docker 容器与资源用量** |
| [![文件管理与 WebDAV](docs/screenshots/files-zh-CN.jpg)](docs/screenshots/files-zh-CN.jpg) | [![Docker 容器与资源用量](docs/screenshots/docker-zh-CN.jpg)](docs/screenshots/docker-zh-CN.jpg) |
| **网页终端与多语言 CLI** | **计划任务与执行记录** |
| [![网页终端与多语言 CLI](docs/screenshots/terminal-zh-CN.jpg)](docs/screenshots/terminal-zh-CN.jpg) | [![计划任务与执行记录](docs/screenshots/cron-zh-CN.jpg)](docs/screenshots/cron-zh-CN.jpg) |

[全部应用](docs/screenshots/all-apps.png) · [Anydrop 快传](docs/screenshots/anydrop.png)

## v1.3.1 · CLI 版本号与文件引用图标

- 安装或升级成功后，CLI 会显示实际安装的版本号。运行 `mingyue`、`mingyue --help` 或 `mingyue doctor` 时，交互终端会在月牙下方显示 `MingYue v1.3.1`。`mingyue version` 和 `mingyue doctor --json` 的输出格式保持不变。
- 在备忘录、Anydrop、Agent 任务和评论中，点文件夹图标引用服务器文件，点回形针上传附件。

[下载 v1.3.1](https://github.com/KOPElan/mingyue/releases/tag/v1.3.1) · [完整变更](https://github.com/KOPElan/mingyue/compare/v1.3.0...v1.3.1)

## v1.3.0 · 跨应用协作、桌面浮窗与全局搜索

在备忘录写好清单，附上服务器里的文件，点机器人图标就能交给 Agent。把任务贴在桌面上，切到其他应用时也能跟进进度。需要审批时，点通知就能回到任务。

### 全局搜索、快捷动作和后台作业

- 按 **Ctrl + K** 或 **⌘ + K**，也可以点门户或 Dock 的搜索图标。输入关键词，直接打开匹配的备忘录、Agent 项目和任务。归档记录带有标记。Agent Hub 关闭时不会返回项目和任务。
- 搜索框留空时，可新建备忘录、新建 Agent 任务、打开终端或文件管理器。新建任务会先打开表单，由你选择项目和接收方并确认。
- 在应用商店的「刷新记录」和 Agent Hub 设置的「安装记录」中查看进度和结果。关掉页面后作业继续运行，失败或中断才会提醒。服务重启后不会自动重新执行安装。

### 桌面浮窗、文件委托与多端通知

- 备忘录、Anydrop 主题和 Agent 任务都能贴到桌面。每条内容各有一个浮窗，重复点击会展开已有浮窗。Agent 待审批和 23 种信息卡片也支持浮窗，信息卡片的入口仅在定制模式下显示。
- 点文件管理器右上角的浮窗图标，用同一个小窗浏览当前目录。终端的浮窗图标在每个标签标题后面，移出最后一个标签才关闭应用。放回标签沿用原连接，刷新页面后需手动重连。
- 在文件管理器选中文件后点机器人图标「委托给 Agent 处理」，确认文件引用并选择项目，再保存草稿或派发。Agent 开始执行时才读取最新内容，使用独立工作副本。
- 同一账号的在线页面同步通知和已读状态。点击提醒可直接查看对应的 Agent 任务或 Anydrop 消息。

### 服务器文件引用与上传附件

在备忘录、Anydrop、Agent 任务和评论中，点文件夹图标选择「引用服务器文件」。每次下载都读取该路径下的最新文件。文件移走、删除或访问权限被收回后，引用会提示不可用。同一路径换成新文件，引用也会指向新内容。移除引用、删除记录或运行附件清理都不会删除引用的原文件。

需要保留当前版本时，点回形针图标上传附件。Anydrop 的上传文件仍由会话管理，专用 Anydrop 令牌不能创建或下载服务器文件引用。

在备忘录点机器人图标「委托给 Agent 处理」，可以查看或移除带入的附件和引用，选择项目后保存草稿或派发。任务提交后保留独立引用，删除原备忘录不影响任务。文件会对可查看任务的人开放，派发后可能发送给模型服务。

在「计划任务 → 系统任务」可立即执行「附件清理」或查看历史。明月每天按服务器当地时间 03:17 自动检查一次，只清理已超过 24 小时的暂存文件和无人引用的受管文件。手动执行沿用相同的保护规则，不改变下次调度时间。旧备忘录首次委托时按需接入，原有 Agent 附件继续使用旧路径。

### 升级与回退

- 先保存草稿，等终端命令和 Agent 任务结束，再停服备份完整数据目录和配置目录（默认 `/var/lib/mingyue` 和 `/etc/mingyue`）。另外备份 Anydrop 文件库、应用数据和引用的原文件。设置导出的 JSON 不含附件。
- 将 Web 和 Helper 一起升级到同一版本。保留原有附件目录。新版会阻止第二个服务接管同一数据目录，即使端口不同。旧版没有这项保护，试运行请使用独立副本。
- 如需回退，先另存升级后新增的数据，停服后恢复同一时间点的旧程序、数据和配置。

[下载 v1.3.0](https://github.com/KOPElan/mingyue/releases/tag/v1.3.0) · [完整变更](https://github.com/KOPElan/mingyue/compare/v1.2.8...v1.3.0) · [系统能力与迭代计划](docs/system-capabilities.md)

<details>
<summary>查看 v1.2.0 至 v1.2.8 更新记录</summary>

## v1.2.8 · 应用商店自动刷新

- **首次打开**时，商店会自动加载应用。各个来源独立更新，明月官方应用准备好后就会出现在「全部商店源」里，即使 CasaOS 还在下载或下载失败。
- **再次打开**时，商店先显示缓存。距上次成功刷新超过 24 小时的远程源会在后台更新。你也可以随时手动刷新。
- **目录有变化**时，点「重新载入」即可查看新内容，当前筛选条件会保留。关闭商店后后台更新会继续，下次打开直接读取最新缓存。刷新失败时仍可浏览已有应用。

[下载 v1.2.8](https://github.com/KOPElan/mingyue/releases/tag/v1.2.8) · [查看自 v1.2.7 以来的全部变更](https://github.com/KOPElan/mingyue/compare/v1.2.7...v1.2.8)

## v1.2.7 · 备忘录、浮动便签与 Agent 委托

- **备忘录**可以把正文、清单和附件放在同一条记录里，输入时自动保存。用标题栏搜索正文或附件名，完成后可手动归档。
- **浮动便签**可以把一条备忘录贴到门户桌面，拖动标题栏调整位置。默认由应用窗口遮挡，点图钉可始终置顶。勾选清单会同步到原文，关闭便签会保留原文。
- **委托给 Agent**。在备忘录工具栏点「Agent」，v1.2.7 会填入标题、正文和 Markdown 清单，附件需另行添加。可修改内容、选择项目，再明确选择 Agent 或只创建草稿。提交前不会创建任务。
- **任务摘要**按账号和任务分别记住展开或收起状态，下次在同一浏览器打开时沿用。
- **编辑与搜索**更稳定。保存失败时可在编辑区底部重试，正文保持原位。多个应用的搜索框现在相对整个标题栏居中。
- **应用窗口**统一了解锁引导。打开应用、进入设置和返回门户时会立即显示加载动画，直到首批数据就绪。宽屏下自动隐藏 Dock 时，普通窗口可增加最多 64 像素的高度。

[下载 v1.2.7](https://github.com/KOPElan/mingyue/releases/tag/v1.2.7) · [查看自 v1.2.6 以来的全部变更](https://github.com/KOPElan/mingyue/compare/v1.2.6...v1.2.7)

## v1.2.6 · Agent Hub 快速安装与模型选择

- **快速安装**支持 Codex、GitHub Copilot 和 Antigravity。缺少 CLI 时，确认官方命令即可安装。页面显示进度，自动检查版本，并提示如何在终端登录。
- **选择模型**时可按名称或 ID 搜索，也可以沿用 CLI 默认值或手动输入。思考强度随模型变化，页面会标明候选项来自本机 CLI、缓存还是参考列表。
- **任务记录**区分请求的模型和 CLI 返回的模型。CLI 拒绝指定模型或思考强度时，任务中会显示提示。

[下载 v1.2.6](https://github.com/KOPElan/mingyue/releases/tag/v1.2.6) · [查看自 v1.2.5 以来的全部变更](https://github.com/KOPElan/mingyue/compare/v1.2.5...v1.2.6)

## v1.2.5 · Agent Hub 串行队列与维护改进

同一工作目录中的任务按顺序执行。等待审批时队列暂停，服务重启后可逐个确认排队任务。此版还改进了文件删除、Compose 应用移除、升级和设置备份的安全检查。

[查看 v1.2.5 发布说明](https://github.com/KOPElan/mingyue/releases/tag/v1.2.5)

## v1.2.4 · 门户卡片、设置表单与 Agent 消息

- **门户桌面**升级至 [MingYue UI 0.3.4](https://github.com/KOPElan/mingyue-ui/tree/v0.3.4)。CPU、内存、磁盘和网络卡片统一了图标尺寸，数值、单位和说明文字的对比度随明暗主题调整。
- **Agent 和商店设置**支持点击字段标签聚焦输入框。项目目录的提示与路径框关联，商店源名称和地址有独立标签。窄屏下操作按钮和长错误信息可换行。
- **Agent Hub** 统一了任务对话和 Markdown 文件预览的排版。列表保留项目符号和编号，代码块只显示一层边框，长代码行可在框内横向滚动。

[下载 v1.2.4](https://github.com/KOPElan/mingyue/releases/tag/v1.2.4) · [查看自 v1.2.3 以来的全部变更](https://github.com/KOPElan/mingyue/compare/v1.2.3...v1.2.4)

## v1.2.3 · 网页终端

修复首次打开终端时显示已连接却没有内容的问题。关闭标签或重新连接后，旧的连接请求会被忽略。终端标签和工具栏提示跟随界面语言切换。

## v1.2.2 · CLI 与安装脚本多语言

支持简体中文、繁體中文和 English。输出语言依次读取 `--lang`、`MINGYUE_LANG`、`LC_ALL`、`LC_MESSAGES`、`LANG`，无法识别的环境语言回退到简体中文。显式指定无效语言会报错。Web 端独立选择语言，JSON、版本信息和命令名保持不变。系统工具的输出遵循各自的语言设置。

```bash
mingyue --lang en-US doctor
MINGYUE_LANG=zh-TW mingyue feature list
curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash -s -- --lang en-US
```

## v1.2.1 · 字符月牙与终端标识

[明月官网](https://mingyue.pidanlabs.com/)、首次设置、登录页、默认门户图标和浏览器标签统一使用字符月牙。已自定义的门户图标不变。

在交互终端运行 `mingyue --help`、`mingyue doctor` 或成功安装后可看到 ASCII 月牙。设置 `NO_COLOR=1` 可关闭标识颜色。重定向、管道、`doctor --json` 和 `version` 保留原输出格式。

## v1.2.0 · 全新界面体系与移动端体验升级

- **门户与应用窗口**统一采用 MingYue UI 0.3.3。桌面卡片、工具栏、表单、菜单和弹窗在明暗主题下保持一致，改善了浅色按钮阴影、弹窗文字对比度和图片预览的键盘操作。
- **导航与搜索**在窄屏上为系统设置、文件管理器、Anydrop 和 Agent Hub 提供侧边抽屉。七个应用的顶栏搜索可点按展开，点外部收起后保留筛选条件。桌面侧栏折叠后，悬停图标即可查看名称。
- **Dock 与表格**随可用空间调整布局。Dock 保留拖拽排序、触屏唤醒和溢出菜单，八处数据表可切换为卡片或紧凑行。移动端为软键盘和屏幕安全区留出空间，并适配系统的减弱动态效果和降低透明度偏好。
- **文件管理器**的列表和网格每页最多渲染 60 项，支持跨页 Shift 连选、全选当前页或全部筛选结果。修复了切换目录时新建文件夹或解压操作可能落到错误目录的问题。
- **快传与系统设置**改进了 Anydrop 日期筛选、主题菜单和横屏输入，完善了 Agent Hub 提及编辑器的无障碍标注。门户设置实时预览时保留未保存的修改，表单支持密码显隐和原生校验。
- **应用商店**在预检、准备目录和安装时使用同一份参数，参数变化会中止本次部署。Helper 统一处理栈名，失败时只清理能核实为本次新建且仍为空的目录，尽量还原原有 `compose.yml`，避免误删已有数据。

[下载 v1.2.0](https://github.com/KOPElan/mingyue/releases/tag/v1.2.0) · [查看自 v1.1.7 以来的全部变更](https://github.com/KOPElan/mingyue/compare/v1.1.7...v1.2.0)

</details>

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
> - 指定版本安装：追加 `--version v1.3.1`
> - 首次安装时如果直接以 `root` 身份登录，请显式指定 Web 服务绑定的普通宿主用户：追加 `--user <你的用户名>`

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

如果反向代理终止 HTTPS 或改写主机名，请为服务进程设置 `MINGYUE_PUBLIC_URL=https://portal.example.com` 并重启服务。移动端配对二维码会优先使用该入口。地址可含端口，不含路径。未设置时，配对入口由请求主机及 TLS 状态决定，忽略转发头。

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
sudo mingyue feature enable agents   # Agent Hub 任务工作台（多 Agent 协作与审批）

# 随时撤销某个模块的 Web 特权通道
sudo mingyue feature disable <模块名>
```

#### Agent Hub 设置

1. 在服务器执行 `sudo mingyue feature enable agents` 启用模块，打开 **系统设置 → Agent Hub**（`/system/agents`）。
2. 缺少 CLI 时，Linux amd64 和 arm64 用户可点击 **快速安装**。核对官方来源和命令后确认。明月用 Web 服务的普通账号在其主目录执行安装，不使用 sudo，完成后自动检查版本。已有 CLI 时请核对检测结果，或填写自定义路径并保存。
3. 用同一账号在终端执行页面给出的登录命令。快速安装后，分别使用 `~/.local/bin/codex login`、`~/.local/bin/copilot` 或 `~/.local/bin/agy`。新建或编辑 Agent，选择 CLI，刷新模型列表。初次使用时，模型和思考强度都可以交给 CLI 决定。
4. 在 **Agent Hub**（`/apps/agents`）中绑定项目目录。首次使用建议选择审批模式，在任务中输入 `@` 选择 Agent。

成功读取的模型列表会复用 10 分钟。完成登录或切换账号后，可手动刷新。如果 CLI 暂时无法提供模型，明月优先使用相同配置下的上次成功结果，再尝试[公共参考列表](https://github.com/KOPElan/mingyue-store/tree/main/agents)和内置离线副本。查询公共列表不传递账号或项目数据。模型权限以实际账号为准，也可以手动输入模型 ID。

Codex 通过 `codex app-server` 接入。GitHub Copilot 和 Antigravity 通过 ACP 接入，分别使用 `copilot --acp --stdio` 和 `agy acp`。模型、推理强度和审批选项取决于所选 CLI 及其版本。

**同一目录的任务按派发顺序执行。** 你可以连续派发多个任务，在「排队中」查看位置和前序任务，或取消排队并保留任务。等待审批时，后续任务会继续排队。前一个任务完成、失败或停止后，下一个自动开始。不同目录可以同时运行。任务共享目录中的文件，查看 Git Diff 时请留意其他任务留下的改动。

服务重启会中断正在执行的任务，未处理的审批失效。请检查文件变更，再按队列顺序逐个确认未开始的任务。如需继续已中断的任务，在原任务中用 `@Agent` 发送后续指令。

### 4. 升级与卸载

升级前建议备份配置和应用数据。请用同一版本的二进制文件更新 Web 和 Helper 两个服务，升级后运行 `mingyue version` 和 `mingyue doctor` 核对版本与服务状态。

在 **更新与备份**（/system/maintenance）里导出的 JSON 包含门户设置与卡片布局、资源告警阈值与冷却时间、应用快捷方式和文件收藏夹。文件可能带有私人链接、位置和路径，请妥善保管。应用数据、媒体、Agent 任务及 Cron 定义需另行备份。请同时备份完整的 SQLite 数据库、受管附件目录及需要保留的服务器原文件。

恢复时只覆盖快照中提供的可迁移设置，非空的快捷方式和收藏夹列表会分别替换本机对应列表。旧版 v1 备份仍可读取。服务器身份、账户与会话、Webhook、Agent 环境变量、主机目录和访问权限均保留本机设置。旧文件可能已包含凭据，请勿对外分享。

如果自行调用商店 API，准备目录返回 `preparation_id` 时，请在 5 分钟内将它传给同一栈的安装请求。该标识只能使用一次。仅传入 `created_dirs` 或 `rollback_on_failure` 不再授权 Helper 删除目录。

**平滑升级**（保留所有数据、门户配置、已解锁的特权状态、服务运行账号及监听地址）：

```bash
curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash
```

升级可以由任意具有 sudo 权限的账号或 root 执行；服务仍以首次安装时绑定的普通用户运行。已有安装会从原 systemd 服务迁移身份和监听地址，并保存到 root 管理的 `/etc/mingyue/install.json`（卸载时保留）。需要修改监听地址时显式传入 `--listen`；升级时不允许通过 `--user` 静默切换服务身份。若旧安装已发生权限错配，请先备份数据并检查服务账号、数据目录及数据库文件的属主；安装器不会递归修改已有文件。对于旧版本已卸载且未保存监听地址的安装，恢复时需显式指定原自定义地址。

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

- **Liquid Glass 液态玻璃门户桌面（`/`）**：
  - 全新液态玻璃视觉体系：折射高光浮动胶囊与底部 Dock、无边框桌面图标，窗口与全屏模式统一毛玻璃背景（全屏/最大化时自动隐藏 Dock 释放完整视口）；统一标题栏居中搜索与刷新插槽、通知中心摘要提醒与点击直达、公共路径自动补全输入框（`PathInput`）。
  - 统一「定制」编辑模式，集中增删并拖拽排序 **6 格信息卡片**、**桌面应用**与 **底部 Dock 图标**（含固定「全部应用」入口）。
  - 丰富实时信息卡片：2 格标准卡（处理器与系统负载、内存与主存储、实时网络吞吐、CPU/内存/网速折线图、Top 进程）与 1 格紧凑卡（CPU、内存、磁盘、网速、运行时间、负载、折线图、Docker 容器状态、主机温度、磁盘 I/O、系统服务、**Agent Hub 状态**），时钟旁集成免费 Open-Meteo 天气。
  - 支持亮/暗/跟随系统主题、自定义壁纸、毛玻璃模糊度与透明度、8 套主题色、Dock 自动隐藏、移动端自适应全屏与三语国际化（简体中文 / 繁体中文 / English）。
- **[Agent Hub 任务工作台](#agent-hub)** 可在概览中处理多个项目的审批请求，查看运行中和待验收的任务。项目支持归档和直达文件管理器。任务支持草稿、附件、Markdown、实时输出、步骤追踪、文件预览与 Git Diff 审查。可为不同 Agent 配置独立的模型和推理强度，按任务选择审批或无人值守模式。
- **全部应用 Launchpad（`/apps/all`）**：macOS Launchpad 风格无边框 Squircle 大图标启动器，标题栏居中搜索与排序、居中分类筛选标签、合并的编辑/新建胶囊按钮组与图标微摇编辑模式。
- **图标库与 iOS 比例 Squircle 图标（`/system/icons`）**：一键拉取/更新 `homarr-labs/dashboard-icons`（SVG 矢量格式），新建/编辑应用支持自动补全搜索与实时预览，并为彩色品牌 Logo 配备专属纯白/灰白/多色系实体微渐变底色。
- **文件管理器（`/apps/files`）**：锁定顶部工具栏与独立滚动文件列表、列表与网格分页、跨页选择、流式大文件上传下载、多选时原地替换为单胶囊批量操作栏（零列表跳动）、在线压缩/解压、图片缩略图、文本/图片/视频在线预览、内置零依赖 **WebDAV**（`/dav`）。
- **备忘录（`/apps/notes`）** 支持在正文中穿插清单和附件，自动保存。按回车继续清单，空行再按回车回到正文。可直接粘贴截图、拖入文件，按正文或附件名搜索，置顶常用记录，手动归档或恢复。每条最多 64 个附件，每个不超过 20 MB。
  - 点「浮动便签」把当前记录贴到门户桌面。拖动标题栏可移动便签，直接勾选会同步到原文。便签默认在应用窗口下方，点图钉可开启「始终置顶」。关闭便签会保留原文。
- **Anydrop 快传（`/apps/anydrop`）**：多主题聊天式跨设备快传（文字、链接卡片、图片/视频/附件），搜索与筛选视图集成到标题栏（日期 + 消息类别筛选，点击结果跳转回消息记录并高亮定位），右侧纯图标浮动操作组与底部浮动输入框最大化阅读空间，支持二维码直连。
- **Docker 容器管理（`/apps/docker`）**：容器启停/重启/资源统计/日志流、镜像拉取/清理（集成至 Engine 版本状态行）、Compose 堆栈管理（支持展开查看关联容器），统一使用 `apps_data_root` 目录，支持一键发布容器端口到门户桌面。
- **应用商店与私有商店（`/apps/store` · `/system/store`）**：
  - 打开商店先显示缓存。首次访问或距上次成功刷新超过 24 小时的远程源会在后台更新。首次加载时各源的应用会陆续显示。有缓存时，目录变化后可点「重新载入」查看新内容。关闭商店不影响后台刷新，也可随时手动刷新。
  - 独立插件化商店适配器（默认使用 MingYue 原生 Store Spec v1，兼容隔离的 CasaOS 适配器）；标题栏居中搜索、分页加载与分类计数；详情与安装向导分离（支持可配置字段渲染、截图灯箱放大预览）。
  - 统一数据目录 `<apps_data_root>/<应用名>/`（`compose.yml` 与持久化数据同目录，已有应用目录时自动锁定路径防误改），桌面图标实时展示运行/未启动/不存在状态角标，支持一键启动或跳转重装。
  - **本地私有商店**：支持自定义存储目录初始化、从本地目录或 Git 仓库导入、完整 `app.json` 可视化编辑器（`dashboard-icons` 搜索选择器、图标/截图素材上传、自定义字段与时间戳）、自动重建 `index.json`、导出 ZIP 及直接推送到 Git 仓库。
- **磁盘管理（`/apps/disks`）**：物理磁盘与分区拓扑、本地 / CIFS / NFS 挂载与 `/etc/fstab` 托管块持久化、SMART 健康体检、硬盘电源休眠控制。
- **共享管理（`/apps/shares`）**：Samba 共享目录托管（`testparm` 校验防损坏 + 自动回滚 + 独立 SMB 账号管理 + 一键复制连接地址）与 NFS 导出托管（`exportfs -ra` 热重载）。
- **运维中心（`/apps/ops`）与计划任务（`/apps/cron`）**：进程管理、systemd 服务管理与实时日志流、网络接口/监听端口总览，以及通过 Cron 定时运行 Shell 命令或触发 Webhook，查看执行记录、耗时与失败告警。
- **终端（`/apps/terminal`）**：内置 xterm.js 多标签网页仿真终端，默认通过 CLI 门禁与 `NoNewPrivileges=true` 保护，可按需通过 `--allow-terminal-sudo` 显式放开应急手输密码提权。
- **移动端伴侣接入 API**：提供设备登录、扫码配对、短时媒体访问票据（media ticket）及 WebView 桥接接口，便于移动端伴侣应用安全接入。
- **系统设置工作台（`/system/*`）**：**系统中心**（Helper 实测与特权审计流水）、**门户设置**、**账户设置**（安全与 PAT 访问令牌）、**应用设置**（含默认应用数据目录）、**AI Agent 设置**、**图标设置**、**商店设置**、**更新与备份（`/system/maintenance`）**。


## 核心架构亮点

1. **真正 All-in-One 单二进制交付**：
   无需安装 .NET / Node / Python 运行时，无需手工配置 Nginx 反向代理解决跨域，单个文件即包含全部前后端与数据库引擎。
2. **双进程最小特权分离（安全 + 文件属主自然一致）**：
   - `mingyue server`：以**你的日常宿主用户**非特权运行（`NoNewPrivileges=true`），不挂 `CAP_DAC_OVERRIDE`，无需配置 `sudoers`。
   - `mingyue helper`：由 `systemd` Socket Activation（`mingyue-helper.socket`）按需以 `root` 唤醒（平时空闲 **0 MB 内存占用**），仅监听本地 `/run/mingyue/helper.sock`（`0660`），严格执行强类型白名单 RPC 与独立特权审计（严禁任意 Shell 执行）。
3. **OpenAPI 3.1 单一事实源**：
   由后端 Go 结构体（Huma v2）自动导出 `web/openapi.json`，并通过 `openapi-typescript` 生成前端严格类型客户端，彻底杜绝前后端接口脱节。

---

## 独立 UI 设计系统（MingYue UI）

MingYue 桌面沉淀出的 Liquid Glass 四层光学表面规范、零框架核心样式与常用交互组件已独立开源为 **[KOPElan/mingyue-ui](https://github.com/KOPElan/mingyue-ui)**（MIT 协议）：

- **`@mingyue-ui/core`**：零框架原子样式（`my-*`）、明暗双主题变量、统一控件高度标尺（26/32/36/42px）与 Chromium SVG 透镜折射引擎；
- **`@mingyue-ui/vue`**：Vue 3 组件（`MyNavbar`、`MyNavList`、`MyCard`、`MyDock`、`MyWindowModal`、`MyAppShell`、`MyDataTable`、`MyDrawer`、`MyCommandPalette`、`MyNotificationBell`、`MyIconPicker` 等）、`v-my-glass` 与 Teleport 浮层体系；
- **`@mingyue-ui/ai`**：`llms.txt`、`manifest.json`、Agent `SKILL.md` 与静态光学护栏校验器（`mingyue-ui check`），防止嵌套模糊等 Chromium 合成器回归。

当前源码使用 MingYue UI 0.3.4 提供主题、玻璃材质和通用交互组件，使用 Tailwind CSS v4 处理业务布局、间距和响应式断点。详见[接入说明与框架回同步清单](docs/mingyue-ui.md)。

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
- 在 GitHub 仓库的 **Actions → Release → Run workflow** 中填写版本号（`vX.Y.Z`）和更新说明即可一键构建并发布 `mingyue-linux-amd64`、`mingyue-linux-arm64` 与 `SHA256SUMS.txt` 至 GitHub Releases（不保留中间产物）；
- 或直接推送 `v*` 标签自动触发发布并由 GitHub 生成更新说明。
