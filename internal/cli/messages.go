package cli

// Message keys are the original Simplified Chinese text. Keep format verbs in order.
var messages = map[string]struct{ traditional, english string }{
	"明月 (MingYue) — 单二进制私人 Linux 服务器管家与个人云门户": {
		"明月 (MingYue) — 單一執行檔私人 Linux 伺服器管家與個人雲門戶",
		"MingYue — a single-binary Linux server manager and personal cloud portal",
	},
	"使用本地开发目录 (.mingyue-dev) 代替系统 FHS 路径": {
		"使用本地開發目錄 (.mingyue-dev) 代替系統 FHS 路徑",
		"Use the local development directory (.mingyue-dev) instead of system paths",
	},
	"覆盖数据与 SQLite 存储目录": {
		"覆蓋資料與 SQLite 儲存目錄",
		"Override the data and SQLite directory",
	},
	"该数据目录已有明月服务正在运行": {
		"該資料目錄已有明月服務正在執行",
		"A MingYue server is already using this data directory",
	},
	"覆盖特权模块锁文件路径 (默认 /etc/mingyue/features.json)": {
		"覆蓋特權模組鎖定檔路徑 (預設 /etc/mingyue/features.json)",
		"Override the feature lock file (default /etc/mingyue/features.json)",
	},
	"覆盖特权 Helper UNIX Socket 路径": {
		"覆蓋特權 Helper UNIX Socket 路徑",
		"Override the privileged helper UNIX socket path",
	},
	"错误: %v\n": {
		"錯誤: %v\n",
		"Error: %v\n",
	},
	"启动非特权 Web 门户与 API 服务 (日常宿主用户运行)": {
		"啟動非特權 Web 門戶與 API 服務 (日常宿主使用者執行)",
		"Start the web portal and API as an unprivileged user",
	},
	"🌙 MingYue Server (%s) 已启动，监听地址: http://%s\n": {
		"🌙 MingYue Server (%s) 已啟動，監聽地址: http://%s\n",
		"🌙 MingYue Server (%s) listening on http://%s\n",
	},
	"   数据目录: %s | 特权锁: %s\n": {
		"   資料目錄: %s | 特權鎖: %s\n",
		"   Data directory: %s | Feature lock: %s\n",
	},
	"HTTP 监听地址与端口": {
		"HTTP 監聽地址與埠",
		"HTTP listen address and port",
	},
	"在同生命周期内自动拉起本地 Helper Socket (适合无 systemd 调试)": {
		"在同生命週期內自動拉起本地 Helper Socket (適合無 systemd 除錯)",
		"Start a local helper with the server for development without systemd",
	},
	"启动受控特权 UNIX Socket 执行器 (由 systemd Socket 按需以 root 唤醒)": {
		"啟動受控特權 UNIX Socket 執行器 (由 systemd Socket 按需以 root 喚醒)",
		"Start the privileged UNIX socket helper (activated by systemd as root)",
	},
	"空闲自动退出时长 (systemd socket 唤醒推荐 60s，0 表示常驻)": {
		"空閒自動退出時長 (systemd socket 喚醒推薦 60s，0 表示常駐)",
		"Exit after this idle period (60s recommended for socket activation, 0 to stay running)",
	},
	"全面体检宿主机发行版、特权 Helper 通道与各模块软件依赖": {
		"全面體檢宿主機發行版、特權 Helper 通道與各模組相依套件",
		"Check the host, helper connection and module dependencies",
	},
	"🌙 MingYue Doctor 环境体检 (%s)\n": {
		"🌙 MingYue Doctor 環境體檢 (%s)\n",
		"🌙 MingYue Doctor (%s)\n",
	},
	"系统环境    : %s (包管理器: %s, systemd: %v)\n": {
		"系統環境    : %s (套件管理器: %s, systemd: %v)\n",
		"System       : %s (package manager: %s, systemd: %v)\n",
	},
	"特权锁文件  : %s\n": {
		"特權鎖定檔  : %s\n",
		"Feature lock : %s\n",
	},
	"Helper 通道 : ✔ 在线 (%s, EUID=%d)\n": {
		"Helper 通道 : ✔ 線上 (%s, EUID=%d)\n",
		"Helper       : ✔ Online (%s, EUID=%d)\n",
	},
	"Helper 通道 : ○ 未连接 (%s)\n": {
		"Helper 通道 : ○ 未連線 (%s)\n",
		"Helper       : ○ Disconnected (%s)\n",
	},
	"模块 ID\t名称\t特权门禁\t依赖就绪\t缺失命令": {
		"模組 ID\t名稱\t特權門禁\t依賴就緒\t缺失命令",
		"Module ID\tName\tAccess\tDependencies\tMissing commands",
	},
	"🔒 未启用": {
		"🔒 未啟用",
		"🔒 Disabled",
	},
	"✔ 已启用": {
		"✔ 已啟用",
		"✔ Enabled",
	},
	"✔ 完整": {
		"✔ 完整",
		"✔ Ready",
	},
	"⚠ 缺失": {
		"⚠ 缺失",
		"⚠ Missing",
	},
	"以 JSON 格式输出体检报告": {
		"以 JSON 格式輸出體檢報告",
		"Print the health report as JSON",
	},
	"管理受控特权模块 (自动检测安装依赖、注入安全配置补丁、开关特权门禁)": {
		"管理受控特權模組 (自動檢測安裝依賴、注入安全配置補丁、開關特權門禁)",
		"Manage privileged modules, dependencies and access controls",
	},
	"列出所有可插拔特权模块及状态": {
		"列出所有可插拔特權模組及狀態",
		"List available modules and their status",
	},
	"ID\t分类\t状态\t启用命令": {
		"ID\t分類\t狀態\t啟用命令",
		"ID\tCategory\tStatus\tEnable command",
	},
	"一键安装缺失依赖、注入隔离配置补丁并解锁指定特权模块": {
		"一鍵安裝缺失依賴、注入隔離配置補丁並解鎖指定特權模組",
		"Install missing dependencies, apply isolated configuration and enable a module",
	},
	"自动确认安装缺失的系统依赖包": {
		"自動確認安裝缺失的系統相依套件",
		"Automatically confirm installation of missing packages",
	},
	"仅对 terminal 模块有效：显式放开 NoNewPrivileges 以允许在网页终端内手输密码执行 sudo": {
		"僅對 terminal 模組有效：顯式放開 NoNewPrivileges 以允許在網頁終端內手輸密碼執行 sudo",
		"Allow password-based sudo in the web terminal by relaxing NoNewPrivileges (terminal only)",
	},
	"立即锁定指定特权模块，关闭 Web 端对应特权通道": {
		"立即鎖定指定特權模組，關閉 Web 端對應特權通道",
		"Disable a privileged module and revoke its web access immediately",
	},
	"管理员账户应急运维命令": {
		"管理員帳戶應急維運命令",
		"Manage administrator accounts",
	},
	"重置管理员登录密码并吊销所有历史会话": {
		"重置管理員登入密碼並吊銷所有歷史會話",
		"Reset an administrator password and revoke all existing sessions",
	},
	"✔ 用户 %q 的密码已重置，所有旧会话已失效。\n": {
		"✔ 使用者 %q 的密碼已重置，所有舊會話已失效。\n",
		"✔ Password reset for %q. All previous sessions have been revoked.\n",
	},
	"导出 OpenAPI 3.1 JSON 规范文件 (供前端生成 100% 对齐的 TypeScript 类型)": {
		"匯出 OpenAPI 3.1 JSON 規範檔案 (供前端生成 100% 對齊的 TypeScript 型別)",
		"Export the OpenAPI 3.1 JSON schema for TypeScript generation",
	},
	"✔ OpenAPI 3.1 规范已导出至 %s (%d bytes)\n": {
		"✔ OpenAPI 3.1 規範已匯出至 %s (%d bytes)\n",
		"✔ Exported the OpenAPI 3.1 schema to %s (%d bytes)\n",
	},
	"输出文件路径 ('-' 输出到 stdout)": {
		"輸出檔案路徑 ('-' 輸出到 stdout)",
		"Output path ('-' for stdout)",
	},
	"打印版本与构建信息": {
		"顯示版本與建置資訊",
		"Print version and build information",
	},
	"一键将单二进制安装为双进程特权分离的 systemd 服务 (非特权 Web + Socket 按需唤醒 Root Helper)": {
		"一鍵將單一執行檔安裝為雙程序特權分離的 systemd 服務 (非特權 Web + Socket 按需喚醒 Root Helper)",
		"Install the web service and socket-activated privileged helper under systemd",
	},
	"请使用 sudo 执行安装: sudo ./mingyue install": {
		"請使用 sudo 執行安裝: sudo ./mingyue install",
		"Run the installer with sudo: sudo ./mingyue install",
	},
	"--user 不能为空": {
		"--user 不能為空",
		"--user cannot be empty",
	},
	"--listen 不能为空": {
		"--listen 不能為空",
		"--listen cannot be empty",
	},
	"安装二进制到 %s 失败: %w": {
		"安裝執行檔到 %s 失敗: %w",
		"Cannot install the binary at %s: %w",
	},
	"写入 %s 失败: %w": {
		"寫入 %s 失敗: %w",
		"Cannot write %s: %w",
	},
	"systemctl %v 失败: %v\n%s": {
		"systemctl %v 失敗: %v\n%s",
		"systemctl %v failed: %v\n%s",
	},
	"✔ MingYue 安装成功！(双进程特权分离架构已就绪)": {
		"✔ MingYue 安裝成功！(雙程序特權分離架構已就緒)",
		"✔ MingYue installed with separate web and helper services.",
	},
	"  • Web 主服务运行身份 : %s:%s\n": {
		"  • Web 主服務執行身份 : %s:%s\n",
		"  • Web service account : %s:%s\n",
	},
	"  • 特权 Helper 监听   : /run/mingyue/helper.sock (systemd 按需唤醒，空闲 0 内存占用)\n": {
		"  • 特權 Helper 監聽   : /run/mingyue/helper.sock (systemd 按需喚醒，空閒 0 記憶體佔用)\n",
		"  • Helper socket       : /run/mingyue/helper.sock (activated on demand by systemd)\n",
	},
	"  • Web 监听地址       : %s\n": {
		"  • Web 監聽地址       : %s\n",
		"  • Web listen address  : %s\n",
	},
	"  • 按需解锁特权模块   : sudo mingyue feature list": {
		"  • 按需解鎖特權模組   : sudo mingyue feature list",
		"  • Privileged modules  : sudo mingyue feature list",
	},
	"首次安装指定非特权 Web 服务用户（默认 SUDO_USER；升级沿用已绑定用户）": {
		"首次安裝指定非特權 Web 服務使用者（預設 SUDO_USER；升級沿用已繫結使用者）",
		"Unprivileged web account for first install (defaults to SUDO_USER, preserved on upgrade)",
	},
	"Web 服务监听地址（首次默认 :7070，升级默认保留现有地址）": {
		"Web 服務監聽地址（首次預設 :7070，升級預設保留現有地址）",
		"Web listen address (initial default :7070, preserved on upgrade)",
	},
	"显式允许网页终端内手输系统密码执行 sudo (默认关闭，保持 NoNewPrivileges=true)": {
		"顯式允許網頁終端內手輸系統密碼執行 sudo (預設關閉，保持 NoNewPrivileges=true)",
		"Allow password-based sudo in the web terminal (off by default)",
	},
	"停止并移除 MingYue systemd 服务与二进制文件 (保留 /var/lib/mingyue 数据)": {
		"停止並移除 MingYue systemd 服務與執行檔 (保留 /var/lib/mingyue 資料)",
		"Remove the systemd services and binary, preserving /var/lib/mingyue",
	},
	"请使用 sudo 执行卸载: sudo mingyue uninstall": {
		"請使用 sudo 執行解除安裝: sudo mingyue uninstall",
		"Run the uninstaller with sudo: sudo mingyue uninstall",
	},
	"✔ MingYue systemd 服务与二进制已卸载。(数据目录 /var/lib/mingyue 与 /etc/mingyue 已保留)": {
		"✔ MingYue systemd 服務與執行檔已解除安裝。(資料目錄 /var/lib/mingyue 與 /etc/mingyue 已保留)",
		"✔ Removed the MingYue services and binary. Kept /var/lib/mingyue and /etc/mingyue.",
	},
	"将单二进制安装为 Linux systemd 双进程服务 (仅在 Linux 宿主机上执行)": {
		"將單一執行檔安裝為 Linux systemd 雙程序服務 (僅在 Linux 宿主機上執行)",
		"Install the systemd services on a Linux host",
	},
	"`mingyue install` 仅用于在 Linux 目标服务器上注册 systemd 服务；本地开发请直接运行 `mingyue server --dev`": {
		"`mingyue install` 僅用於在 Linux 目標伺服器上註冊 systemd 服務；本地開發請直接執行 `mingyue server --dev`",
		"Run `mingyue install` on the target Linux server. For local development use `mingyue server --dev`",
	},
	"卸载 Linux systemd 服务 (仅在 Linux 宿主机上执行)": {
		"解除安裝 Linux systemd 服務 (僅在 Linux 宿主機上執行)",
		"Uninstall the systemd services on a Linux host",
	},
	"`mingyue uninstall` 仅在 Linux 目标服务器上使用": {
		"`mingyue uninstall` 僅在 Linux 目標伺服器上使用",
		"Run `mingyue uninstall` on the target Linux server",
	},
	"无效的监听地址 %q，请使用 :7070、127.0.0.1:8080 或 [::]:7070 等格式": {
		"無效的監聽地址 %q，請使用 :7070、127.0.0.1:8080 或 [::]:7070 等格式",
		"Invalid listen address %q. Use :7070, 127.0.0.1:8080 or [::]:7070",
	},
	"无效的监听地址 %q: %w": {
		"無效的監聽地址 %q: %w",
		"Invalid listen address %q: %w",
	},
	"无效的监听端口 %q": {
		"無效的監聽埠 %q",
		"Invalid listen port %q",
	},
	"无法识别现有服务的 User 配置": {
		"無法識別現有服務的 User 配置",
		"Cannot read User from the existing service",
	},
	"无法识别现有服务的 Group 配置": {
		"無法識別現有服務的 Group 配置",
		"Cannot read Group from the existing service",
	},
	"现有服务 ExecStart 不是 MingYue 安装器生成的格式，请先检查 systemctl cat mingyue": {
		"現有服務 ExecStart 不是 MingYue 安裝器生成的格式，請先檢查 systemctl cat mingyue",
		"Existing ExecStart does not match the MingYue installer. Check systemctl cat mingyue",
	},
	"现有服务缺少 User、Group 或监听地址，不能安全升级": {
		"現有服務缺少 User、Group 或監聽地址，不能安全升級",
		"Missing service User, Group or listen address. Cannot upgrade safely",
	},
	"安装配置 %s 必须是管理员拥有且不可被其他用户修改的普通文件": {
		"安裝配置 %s 必須是管理員擁有且不可被其他使用者修改的普通檔案",
		"Settings file %s must be a regular file owned by root and writable only by root",
	},
	"读取安装配置失败: %w": {
		"讀取安裝配置失敗: %w",
		"Cannot read installation settings: %w",
	},
	"安装配置缺少有效的服务运行身份": {
		"安裝配置缺少有效的服務執行身份",
		"Installation settings lack a valid service account",
	},
	"请通过普通账号 sudo 安装或显式指定有效的 --user <用户名>": {
		"請透過普通帳號 sudo 安裝或顯式指定有效的 --user <使用者名稱>",
		"Run sudo from a regular account or specify a valid --user <username>",
	},
	"未找到系统用户 %q: %w": {
		"未找到系統使用者 %q: %w",
		"System user %q not found: %w",
	},
	"服务必须使用非 root 用户 %q": {
		"服務必須使用非 root 使用者 %q",
		"Service account %q must be a non-root user",
	},
	"无法解析服务用户 %q 的运行组: %w": {
		"無法解析服務使用者 %q 的執行組: %w",
		"Cannot resolve the group of service user %q: %w",
	},
	"无效的服务运行组 %q": {
		"無效的服務執行組 %q",
		"Invalid service group %q",
	},
	"现有 systemd 服务身份与安装配置不一致，请检查 systemctl cat mingyue 和 %s": {
		"現有 systemd 服務身份與安裝配置不一致，請檢查 systemctl cat mingyue 和 %s",
		"Existing systemd identity differs from installation settings. Check systemctl cat mingyue and %s",
	},
	"保留的数据目录属主 UID %d 不存在: %w": {
		"保留的資料目錄擁有者 UID %d 不存在: %w",
		"No account for the retained data directory owner UID %d: %w",
	},
	"保留的数据目录属组 GID %d 不存在: %w": {
		"保留的資料目錄屬組 GID %d 不存在: %w",
		"No group for the retained data directory GID %d: %w",
	},
	"已绑定服务用户 %q，拒绝通过 --user 切换到 %q；请先备份数据并完成显式权限迁移": {
		"已繫結服務使用者 %q，拒絕透過 --user 切換到 %q；請先備份資料並完成顯式許可權遷移",
		"Already bound to %q. Cannot switch to %q via --user. Back up the data and migrate permissions first",
	},
	"服务用户或组的 UID/GID 已变化，拒绝自动迁移数据": {
		"服務使用者或組的 UID/GID 已變化，拒絕自動遷移資料",
		"Service UID or GID changed. Refusing automatic data migration",
	},
	"数据目录 UID %d 与服务用户 %s (UID %d) 不一致，请先检查已有数据属主；未自动修改文件": {
		"資料目錄 UID %d 與服務使用者 %s (UID %d) 不一致，請先檢查已有資料擁有者；未自動修改檔案",
		"Data directory UID %d differs from service account %s (UID %d). Check ownership. No files were changed",
	},
	"数据目录 %s 必须为真实目录且属主可读写进入": {
		"資料目錄 %s 必須為真實目錄且擁有者可讀寫進入",
		"Data directory %s must be a real directory with read, write and search permissions for its owner",
	},
	"数据库文件 %s 属主或读写权限与服务用户不一致，请备份并检查权限；未自动修改文件": {
		"資料庫檔案 %s 擁有者或讀寫許可權與服務使用者不一致，請備份並檢查許可權；未自動修改檔案",
		"Database %s has incorrect ownership or access for the service user. Back up and check permissions. No files were changed",
	},
	"配置目录 %s 必须由管理员拥有且不可被其他用户修改": {
		"配置目錄 %s 必須由管理員擁有且不可被其他使用者修改",
		"Configuration directory %s must be owned by root and writable only by root",
	},
	"审计目录 %s 必须由管理员拥有且不为符号链接": {
		"審計目錄 %s 必須由管理員擁有且不為符號連結",
		"Audit directory %s must be owned by root and cannot be a symbolic link",
	},
	"无法打开审计日志: %w": {
		"無法開啟審計紀錄: %w",
		"Cannot open audit log: %w",
	},
	"审计日志 %s 不是管理员或服务用户拥有的独立普通文件": {
		"審計紀錄 %s 不是管理員或服務使用者擁有的獨立普通檔案",
		"Audit log %s must be a standalone regular file owned by root or the service account",
	},
	"Docker 容器与快捷发布": {
		"Docker 容器與快速發布",
		"Docker containers and publishing",
	},
	"容器与应用": {
		"容器與應用",
		"Containers and apps",
	},
	"磁盘挂载、SMART 与电源管理": {
		"磁碟掛載、SMART 與電源管理",
		"Mounts, SMART and power management",
	},
	"轻 NAS 存储": {
		"輕 NAS 儲存",
		"NAS storage",
	},
	"Samba (SMB/CIFS) 局域网共享": {
		"Samba (SMB/CIFS) 區域網共享",
		"Samba (SMB/CIFS) sharing",
	},
	"NFS 高速网络导出": {
		"NFS 高速網路匯出",
		"NFS exports",
	},
	"宿主机网络变更与防失联保护": {
		"宿主機網路變更與防失聯保護",
		"Host networking and rollback",
	},
	"宿主运维": {
		"宿主維運",
		"Host operations",
	},
	"宿主运维（进程控制与 Systemd 服务）": {
		"宿主維運（程序控制與 Systemd 服務）",
		"Processes and systemd services",
	},
	"网页仿真终端 (Web PTY)": {
		"網頁模擬終端 (Web PTY)",
		"Web terminal (PTY)",
	},
	"Agent Hub 任务工作台": {
		"Agent Hub 任務工作台",
		"Agent Hub workspace",
	},
	"AI 与自动化": {
		"AI 與自動化",
		"AI and automation",
	},
	"未知的特权模块 %q（执行 `mingyue feature list` 查看可用模块）": {
		"未知的特權模組 %q（執行 `mingyue feature list` 檢視可用模組）",
		"Unknown module %q (run `mingyue feature list` for available modules)",
	},
	"启用特权模块必须使用 root 权限，请执行: sudo mingyue feature enable %s": {
		"啟用特權模組必須使用 root 許可權，請執行: sudo mingyue feature enable %s",
		"Enabling modules requires root. Run sudo mingyue feature enable %s",
	},
	"▶ 正在检查模块 [%s] (%s)...\n": {
		"▶ 正在檢查模組 [%s] (%s)...\n",
		"▶ Checking module [%s] (%s)...\n",
	},
	"  发现缺失依赖命令: %s\n": {
		"  發現缺失依賴命令: %s\n",
		"  Missing commands: %s\n",
	},
	"  检测到发行版 %s (%s)，是否自动安装软件包 [%s]? [y/N]: ": {
		"  檢測到發行版 %s (%s)，是否自動安裝套件 [%s]? [y/N]: ",
		"  Detected %s (%s). Install packages [%s]? [y/N]: ",
	},
	"已取消安装，模块 [%s] 未启用": {
		"已取消安裝，模組 [%s] 未啟用",
		"Installation cancelled. Module [%s] was not enabled",
	},
	"  正在刷新 apt 软件源索引 (如遇后台自动更新占锁，将自动等待最多 120 秒)...": {
		"  正在重新整理 apt 軟體源索引 (如遇後臺自動更新佔鎖，將自動等待最多 120 秒)...",
		"  Updating apt indexes (waiting up to 120 seconds for the lock)...",
	},
	"apt-get update 失败: %w": {
		"apt-get update 失敗: %w",
		"apt-get update failed: %w",
	},
	"  正在安装依赖: %s %s\n": {
		"  正在安裝依賴: %s %s\n",
		"  Installing dependencies: %s %s\n",
	},
	"自动安装软件包失败: %w": {
		"自動安裝套件失敗: %w",
		"Package installation failed: %w",
	},
	"  [本地开发模拟模式] 跳过 Linux 宿主机装包与系统服务补丁。\n": {
		"  [本地開發模擬模式] 跳過 Linux 宿主機裝包與系統服務補丁。\n",
		"  [Development simulation] Skipping package installation and system service changes.\n",
	},
	"写入特权能力锁文件失败: %w": {
		"寫入特權能力鎖定檔失敗: %w",
		"Cannot write the feature lock file: %w",
	},
	"✔ 模块 [%s] 已成功启用并写入 %s！Web 界面将自动实时解锁。\n": {
		"✔ 模組 [%s] 已成功啟用並寫入 %s！Web 介面將自動實時解鎖。\n",
		"✔ Enabled module [%s] and saved it to %s. Web access will update automatically.\n",
	},
	"未知的特权模块 %q": {
		"未知的特權模組 %q",
		"Unknown module %q",
	},
	"禁用特权模块必须使用 root 权限，请执行: sudo mingyue feature disable %s": {
		"禁用特權模組必須使用 root 許可權，請執行: sudo mingyue feature disable %s",
		"Disabling modules requires root. Run sudo mingyue feature disable %s",
	},
	"  ⚠ 清理终端 sudo drop-in 警告: %v\n": {
		"  ⚠ 清理終端 sudo drop-in 警告: %v\n",
		"  ⚠ Cannot remove terminal sudo drop-in: %v\n",
	},
	"  已自动移除终端 sudo 放行配置并恢复 mingyue.service 的 NoNewPrivileges=true 保护。": {
		"  已自動移除終端 sudo 放行配置並恢復 mingyue.service 的 NoNewPrivileges=true 保護。",
		"  Removed terminal sudo configuration and restored NoNewPrivileges=true for mingyue.service.",
	},
	"✔ 模块 [%s] (%s) 已锁定禁用，Web 端特权通道已关闭。\n": {
		"✔ 模組 [%s] (%s) 已鎖定禁用，Web 端特權通道已關閉。\n",
		"✔ Disabled module [%s] (%s) and revoked web access.\n",
	},
	"创建 CIFS 凭据目录失败: %w": {
		"建立 CIFS 憑據目錄失敗: %w",
		"Cannot create CIFS credentials directory: %w",
	},
	"  已在 /etc/fstab 初始化 MingYue 安全隔离托管区块 (原文件备份为 /etc/fstab.mingyue.bak)": {
		"  已在 /etc/fstab 初始化 MingYue 安全隔離託管區塊 (原檔案備份為 /etc/fstab.mingyue.bak)",
		"  Initialized the managed section in /etc/fstab (backup at /etc/fstab.mingyue.bak)",
	},
	"  已向 /etc/samba/smb.conf 注入 include = /etc/samba/smb.conf.d/mingyue.conf": {
		"  已向 /etc/samba/smb.conf 注入 include = /etc/samba/smb.conf.d/mingyue.conf",
		"  Added include = /etc/samba/smb.conf.d/mingyue.conf to /etc/samba/smb.conf",
	},
	"Samba 配置语法自检 (testparm) 失败: %v\n%s": {
		"Samba 配置語法自檢 (testparm) 失敗: %v\n%s",
		"Samba configuration check (testparm) failed: %v\n%s",
	},
	"创建 /etc/exports.d 失败: %w": {
		"建立 /etc/exports.d 失敗: %w",
		"Cannot create /etc/exports.d: %w",
	},
	"  已写入 systemd 隔离配置 (/etc/systemd/system/mingyue.service.d/10-terminal-sudo.conf)，允许网页终端手输密码执行 sudo。": {
		"  已寫入 systemd 隔離配置 (/etc/systemd/system/mingyue.service.d/10-terminal-sudo.conf)，允許網頁終端手輸密碼執行 sudo。",
		"  Wrote /etc/systemd/system/mingyue.service.d/10-terminal-sudo.conf to allow password-based sudo in the web terminal.",
	},
	"  终端保持安全受限模式 (NoNewPrivileges=true，禁止 sudo 提权)。如需应急放开，可追加 --allow-sudo 参数。": {
		"  終端保持安全受限模式 (NoNewPrivileges=true，禁止 sudo 提權)。如需應急放開，可追加 --allow-sudo 引數。",
		"  Terminal sudo remains disabled (NoNewPrivileges=true). Use --allow-sudo to allow it explicitly.",
	},
	"  正在重载 systemd 并平滑重启 mingyue.service 以生效进程权限标志...": {
		"  正在過載 systemd 並平滑重啟 mingyue.service 以生效程序許可權標誌...",
		"  Reloading systemd and restarting mingyue.service to apply permissions...",
	},
	"移除 systemd drop-in 失败: %w": {
		"移除 systemd drop-in 失敗: %w",
		"Cannot remove systemd drop-in: %w",
	},
	"创建 systemd drop-in 目录失败: %w": {
		"建立 systemd drop-in 目錄失敗: %w",
		"Cannot create systemd drop-in directory: %w",
	},
	"写入 systemd drop-in 失败: %w": {
		"寫入 systemd drop-in 失敗: %w",
		"Cannot write systemd drop-in: %w",
	},
	"读取 %s 失败: %w": {
		"讀取 %s 失敗: %w",
		"Cannot read %s: %w",
	},
	"创建目录 %s 失败: %w": {
		"建立目錄 %s 失敗: %w",
		"Cannot create directory %s: %w",
	},
	"未识别的包管理器 (%s)，请手动安装依赖: %s": {
		"未識別的套件管理器 (%s)，請手動安裝依賴: %s",
		"Unknown package manager (%s). Install dependencies manually: %s",
	},
	"输出语言 (zh-CN, zh-TW, en-US)": {
		"輸出語言 (zh-CN, zh-TW, en-US)",
		"Output language (zh-CN, zh-TW, en-US)",
	},
	"语言无效，请使用 zh-CN、zh-TW 或 en-US": {
		"語言無效，請使用 zh-CN、zh-TW 或 en-US",
		"Unsupported language. Use zh-CN, zh-TW or en-US",
	},
	"需要 %d 个参数，实际收到 %d 个": {
		"需要 %d 個引數，實際收到 %d 個",
		"Expected %d arguments, got %d",
	},
	"新密码长度不能少于 8 位": {
		"新密碼長度不能少於 8 位元組",
		"The new password must be at least 8 bytes long",
	},
	"未找到用户": {
		"未找到使用者",
		"User not found",
	},
	"查看命令帮助": {
		"檢視命令說明",
		"Show help for a command",
	},
	"生成 Shell 自动补全脚本": {
		"產生 Shell 自動補完腳本",
		"Generate shell completion scripts",
	},
	"显示 %s 的帮助": {
		"顯示 %s 的說明",
		"Show help for %s",
	},
	"生成 %s 自动补全脚本": {
		"生成 %s 自動補全指令碼",
		"Generate the completion script for %s",
	},
	"用法": {
		"用法",
		"Usage",
	},
	"可用命令": {
		"可用命令",
		"Available Commands",
	},
	"全局选项": {
		"全域性選項",
		"Global Flags",
	},
	"选项": {
		"選項",
		"Flags",
	},
	"执行 \"{{.CommandPath}} [command] --help\" 查看命令帮助。": {
		"執行 \"{{.CommandPath}} [command] --help\" 檢視命令說明。",
		"Use \"{{.CommandPath}} [command] --help\" for more information about a command.",
	},
	"[命令]": {
		"[命令]",
		"[command]",
	},
	"[选项]": {
		"[選項]",
		"[flags]",
	},
	"已启用": {
		"已啟用",
		"enabled",
	},
	"未启用": {
		"未啟用",
		"disabled",
	},
	"读取模块锁文件失败: %w":     {"讀取模組鎖定檔失敗: %w", "read features lockfile: %w"},
	"解析模块锁文件 %s 失败: %w": {"解析模組鎖定檔 %s 失敗: %w", "parse features lockfile %s: %w"},
	"创建配置目录 %s 失败: %w":  {"建立設定目錄 %s 失敗: %w", "create config dir %s: %w"},
	"创建临时锁文件失败: %w":     {"建立暫存鎖定檔失敗: %w", "create temp lockfile: %w"},
}
