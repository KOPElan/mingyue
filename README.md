# 明月 MingYue (v3) — 私人 Linux 服务器管家与个人云门户

> 单二进制交付 · 零侵入起步 · 双进程最小特权分离 · CLI 按需一键自举 · Fluent 毛玻璃门户桌面

MingYue（明月）是一款专为**个人/家庭 Linux 服务器（Ubuntu / Debian / Fedora / Arch / PVE LXC / 小主机）**打造的单二进制服务器管家与个人云门户。它将前端静态资源（Vue 3 + Tailwind CSS v4）与纯 Go 数据库（`modernc.org/sqlite`，零 CGO 依赖）完整打包进**唯一一个可执行文件**中。

---

## 核心架构亮点

1. **真正 All-in-One 单二进制交付**：
   无需安装 .NET / Node 运行时，无需手工配置 Nginx 解决跨域，无需手抄 64 位 API Key。浏览器打开 `http://<服务器IP>:7070`，30 秒完成首次管理员账号密码向导即刻进入门户。
2. **双进程最小特权分离（安全 + 文件属主自然一致）**：
   - `mingyue server`：以**你的日常宿主用户**（如 `SUDO_USER` `UID=1000`）非特权运行（`NoNewPrivileges=true`），不挂 `CAP_DAC_OVERRIDE`，无需配置 `sudoers`；未来在文件管理器和 Anydrop 上传的文件属主与你平时 SSH、Samba、Docker 容器天然一致。
   - `mingyue helper`：由 `systemd` Socket Activation (`mingyue-helper.socket`) 按需以 `root` 唤醒（平时空闲 **0 MB 内存占用**），仅监听本地 `/run/mingyue/helper.sock` (`0660`)，严格执行强类型白名单 RPC 与独立特权审计（严禁任意 Shell 执行）。
3. **零侵入起步 + `sudo mingyue feature enable <模块>` 全自动闭环**：
   刚安装时绝不强装宿主机软件包，所有敏感模块默认锁定在 `/etc/mingyue/features.json`（仅 root 可写）。当需要启用 Docker、磁盘挂载、Samba、NFS 或网卡变更时，只需一行 CLI 命令即可自动识别 `apt` / `dnf` / `pacman` 安装缺失依赖、打隔离配置补丁并实时通知 Web 界面解锁。
4. **OpenAPI 3.1 单一事实源**：
   由后端 Go 结构体（Huma v2）自动导出 `web/openapi.json`，并通过 `openapi-typescript` 生成前端严格类型客户端，彻底杜绝前后端接口脱节。

---

## 本地开发与构建（Windows / Linux / macOS）

```powershell
# 1. 导出后端 OpenAPI 3.1 规范并生成前端 TypeScript 类型
go run ./cmd/mingyue openapi --out web/openapi.json
npm --prefix web run gen:api

# 2. 构建前端生产静态包 (输出至 web/dist，由 go:embed 自动嵌入)
npm --prefix web run build

# 3. 本地开发模式一键启动 (使用 ./.mingyue-dev 沙箱目录并自动拉起本地 Helper Socket)
go run ./cmd/mingyue server --dev --listen :7070
```

### 交叉编译 Linux 零依赖静态单二进制

在 Windows PowerShell 中直接交叉编译 Ubuntu Server (`linux/amd64`) 单文件：

```powershell
$env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"
go build -trimpath -ldflags="-s -w" -o dist/mingyue-linux-amd64 ./cmd/mingyue
```

---

## 部署到 Linux 开发/生产服务器（例如 `192.168.100.200`）

只需将编译出的**单个文件**上传至服务器并执行内置 `install` 子命令：

```bash
# 1. 上传单二进制到 Ubuntu 服务器
scp dist/mingyue-linux-amd64 <你的用户名>@192.168.100.200:~/mingyue

# 2. 登录服务器，一键注册双进程 systemd 服务 (自动将 Web 服务绑定到当前普通账号)
ssh <你的用户名>@192.168.100.200
chmod +x ~/mingyue
sudo ~/mingyue install

# 3. 运行环境体检
mingyue doctor

# 4. 按需一键启用特权模块 (自动识别发行版安装依赖 + 注入安全配置补丁 + 解锁门禁)
sudo mingyue feature list
sudo mingyue feature enable docker
sudo mingyue feature enable disk
sudo mingyue feature enable samba
```

浏览器访问 `http://192.168.100.200:7070` 即可完成首次设密并进入明月个人门户桌面。
