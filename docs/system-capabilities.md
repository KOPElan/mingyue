# 明月的通用系统能力与迭代计划

开发一个明月应用时，哪些事情交给系统做，应用只需调用一次？这份文档从这个问题出发，供新应用接入和现有应用改造时查阅。

**进度**　[v1.3.0-dev.1](https://github.com/KOPElan/mingyue/releases/tag/v1.3.0-dev.1) 已有跨应用附件和只读系统任务。前三个阶段已在 `dev` 分支完成首轮验证，涵盖通知同步与记录定位、文件委托和四种桌面浮窗，尚未随开发包发布。下一步是第四阶段的系统任务登记和后台作业进度。下文的「现有入口」以 `dev` 为准。规划面向明月内置应用，外部网址不会因为添加了门户快捷方式就获得系统权限。

## 五阶段路线图

六项核心能力和七项待抽取能力放在同一张表里。每个阶段都交付一条可以亲自走通的操作路径。表中的先后顺序表示开发建议，不代表具体发版日期。

| 阶段与状态 | 一起完善的能力 | 首批应用与交付顺序 | 验收条件 |
| --- | --- | --- | --- |
| 1 · P0 · dev 已验证 | 通知与多端提醒、实时订阅、应用窗口与全屏定位 | 统一服务端发送和事件去重 → 同步收件箱 → 从通知直达 Agent 任务或 Anydrop 消息 | 两端各有一条记录，一端读完或清空，另一端同步。重连能恢复保留的记录。窗口转全屏仍定位原记录 |
| 2 · P1 · dev 已验证 | 附件流转、跨应用选取和发送、文件预览与打开方式、委托 Agent、模块可用性和操作确认 | 选文件 → 确认导入快照 → 保存草稿或派发 → 查看任务并返回目录。备忘录委托也能补选服务器文件 | 文件无需下载再上传。用户确认后才派发。取消不建任务，权限变化可见，原文件改名后任务材料仍可读 |
| 3 · P1 · dev 已验证 | 浮动 Widget、应用设置和显示偏好 | 统一桌面浮窗 → 接入便签、Agent 待审批、文件管理器和终端 → 按账号在本机恢复布局 | 四种浮窗可共存，切换账号互不串用。审批在 Agent Hub 确认，终端可原样放回，刷新后须手动重连 |
| 4 · P2 · 下一步 | 定时任务、后台作业和进度 | 沿用附件清理和阶段 1 的通知。统一内置任务登记 → 接入商店刷新和 CLI 安装进度 → 按需求补一次性预约 | 重启不重复登记。离开页面后可查进度和结果。只有执行方明确支持的操作可以取消或重试 |
| 5 · P2 · 计划中 | 全局搜索和快捷动作 | 复用阶段 1 的记录定位和阶段 2 的权限检查。先查备忘录、Agent 任务，再接入新建和发送动作 | 搜索只返回可见内容，点击直达目标。权限撤回后不能打开记录。快捷动作不绕过确认 |

**共同约定**　服务端在执行时重新检查权限。通知、搜索和部件传递记录标识，详情由原应用读取。高风险动作只打开确认界面。实时事件可能丢失，重新连接时以服务端状态为准。一个应用先验证实际需求，第二个应用接入时再把重复逻辑抽出来。

## 希望实现的体验

用户在备忘录里整理 Moonbean 收尾清单，附上截图，贴到桌面。准备处理时点「委托给 Agent」，选项目、确认材料，再决定是否派发。服务器上的任务需要审批时，电脑和手机都能提醒。用户在手机点开提醒，直接进入对应任务，电脑上的未读标记随之消失。

这条路径串起了六项能力。**备忘录负责清单，Agent Hub 负责执行，明月负责让材料、入口和提醒在应用间流转。** 这条路径在两个已登录的在线页面之间可以验证。关闭全部网页后的提醒依赖已配置的外部渠道。

| 应用想做的事 | 已有公共入口 | 目前还需要应用自己做什么 |
| --- | --- | --- |
| 发一条能在多端看到的通知 | 服务端 `Publish`，站内记录、在线同步、可选 Webhook | 选择合适的发送时机、事件标识、安全摘要和打开目标 |
| 把同一份附件交给另一个应用 | 统一受管存储和业务引用，已贯通备忘录 → Agent Hub | 增加来源时仍要补授权、引用绑定和解除逻辑 |
| 打开应用窗口或全屏页面 | `launchApp`、`openAppTarget`、`AppWindowModal`、`AppPageLayout` | 登记允许的定位参数，读取记录，处理记录失效和返回来源 |
| 让服务器按时处理工作 | 计划任务调度器、受保护的系统任务、运行历史 | 内置处理函数的登记和执行分散在两处，缺少按记录预约的入口 |
| 把内容贴到桌面 | `AddWidgetButton` 统一入口，`WidgetHost` 按需挂载，`WidgetFrame` 负责交互，`useWidgetStore` 管理实例和布局 | 登记类型和允许的目标，读取业务数据，处理打开、失效和关闭时的资源释放 |
| 请 Agent 处理当前内容 | `openAgentTask(...)` 和 `openFileTask(...)` 打开统一委托窗口 | 目前可返回本次委托的文件目录，跨会话关联和结果回填待补 |

## 六项能力怎么用

### 1. 通知与多端提醒

**现有入口**　业务保存成功后，服务端调用一次 `Publish`。Anydrop 的文字、链接和文件共用下面的发送入口。业务已写入后，单独处理通知错误，避免因提醒失败重复提交业务。

```go
_, err := notifier.Publish(ctx, notify.Event{
    Source: "anydrop", Category: "anydrop", Level: "info",
    Key:     fmt.Sprintf("message.%d", msg.ID),
    Title:   "Anydrop",
    Message: "收到新消息",
    Link:    fmt.Sprintf("/apps/anydrop?topic=%d&message=%d", msg.TopicID, msg.ID),
})
```

- **发送与去重**　`Source` 加非空 `Key` 标识一次事件。重试返回原通知，不重复推送。Agent 用运行记录和审批请求区分同一任务的多次审批，计划任务用运行 ID 区分每次失败。保留最近 200 条，手工清除或滚出列表后同一键可再发。无键事件每次单独保存。资源阈值告警继续使用冷却时间。
- **在线同步**　新增记录广播 `notification.created`，标记已读和清除广播 `notification.changed`。页面通过 `GET /api/v1/notifications?limit=200` 取回列表，合并并发刷新请求，在 SSE 初次连接、重连、页面恢复可见或打开铃铛时重新查询。退出账号丢弃旧请求。已读只改变通知状态，不代表通过审批。
- **当前会话免打扰**　`anydrop.created` 只含消息与会话 ID，用于刷新消息流。正在查看该会话最新消息的设备暂时隐藏对应未读提醒，离开会话恢复显示。只有明确点击通知或标为已读才修改共享状态，其他设备仍可收到提醒。
- **接收范围**　当前一个明月实例共用收件箱和已读状态。Anydrop 提醒不含正文、文件名或路径。Agent 与计划任务只提供编号、状态和查看提示，命令和输出留在原应用。接入私人备忘录提醒之前，需要先实现按接收人授权的列表、订阅与已读状态。
- **网页关闭后**　站内记录仍保留。启用并配置后可异步转发至飞书、企业微信、Discord、Gotify 或通用 Webhook。发送成功仅表示站内已保存，外部送达没有保证。浏览器关闭后的原生通知需另行接入 Web Push 或移动端推送，并由用户授权。

已有 `Emit` 和 `EmitWithLink` 仍可使用。前端的「复制成功」一类短反馈继续用 Toast。业务应用通过服务端发送，网页没有任意广播消息的权限。

[通知服务](../internal/service/notify/service.go) · [站内记录](../internal/store/notifications.go) · [在线事件](../internal/events/hub.go) · [收件箱](../web/src/composables/useNotificationInbox.ts) · [前端订阅](../web/src/stores/telemetry.ts) · [双端联调测试](../internal/api/notifications_sync_test.go)

### 2. 附件流转

**现有入口**　备忘录和 Agent Hub 共用受管存储。同一账号下相同内容可复用一份原件，不同记录可以保留各自的文件名。新建任务时可补选服务器文件、上传本地文件，也可预览图片、下载或移除已带入的附件。

- 从文件管理器选择时只保留元数据。确认后逐个调用 `POST /api/v1/agents/attachments/import`，提交列表原样返回的 `path`、`size`、`mod_time` 和 `version`，保留时间精度。服务端检查登录、Agent Hub 开关、当前文件访问策略、可读性和版本。文件已变化时返回 `409`，需重新选择。Linux 上逐级打开目录，拒绝符号链接和特殊文件。
- 导入成功后用 `attachment.id` 引用快照。未绑定时只有当前账号可读，24 小时后过期，由系统任务回收。原路径只用于导入和本次页面内导航，不写入任务正文、附件元数据或 Agent 指令。
- 在 `POST /api/v1/agents/tasks` 中，`attachment_refs` 接收形如 `[{"source":"note","id":42}]` 的来源引用。`attachment_ids` 用于在 Agent Hub 暂存的上传和文件快照。相同数字在两个来源里可以指向不同文件。
- 提交时服务端核对来源权限和文件有效性，在同一事务里保存任务和引用。取消表单不创建任务。能查看任务的人可以读取已提交的附件，派发后文件可能交给模型服务。
- 只删除备忘录不会破坏任务里的文件。最后一处引用解除后至少保留 24 小时。CLI 运行时读取独立工作副本，减少改动共享原件的风险。

**建议**　给新应用统一提供「选取、预览、随记录保存、解除引用」这组操作。调用方只处理所选文件与自己的业务记录，服务端根据来源检查权限。Anydrop 继续管理原文件，只把用户明确选中的内容交给附件服务。

**验收**　同一张截图可以交给两个任务，无需二次上传。删除来源不影响已提交任务。失效引用会阻止提交，用户可直接在表单里移除或更换。

[选择与导入](../web/src/composables/useAgentSources.ts) · [文件快照](../internal/service/files/snapshot.go) · [附件存储](../internal/store/attachments.go) · [来源校验与绑定](../internal/store/agent_files.go) · [运行副本](../internal/service/agents/attachments.go) · [备忘录快照](../web/src/utils/notes.ts)

### 3. 应用窗口、全屏页面和记录定位

**现有入口**　从门户、Dock 或命令面板启动应用时，调用 `portal.launchApp(app, router)`。桌面按用户偏好打开窗口或独立全屏页面，移动端优先全屏。窗口最大化仍留在窗口内，切换为全屏页面则进入独立路由。

应用提供同一份页面内容，复用标题栏、搜索、刷新、首次加载和模块启用提示。已有的 `openFilesAt` 能定位目录并带回来源。通知中心和委托结果也能打开指定 Agent 任务。

**直达记录**　通知中心和委托结果共用 `useAppNavigation`。在组件的 setup 中获取入口，点击时传入应用路径和记录标识。

```ts
import { useAppNavigation } from '@/composables/useAppNavigation'

const { openAppTarget } = useAppNavigation()
openAppTarget('/apps/agents?task=42')
```

| 目标 | 处理规则 |
| --- | --- |
| `/apps/agents?task=42` | 读取指定任务，模块未启用时保留启用提示。用户仍需在详情中审批 |
| `/apps/anydrop?topic=2&message=17` | 打开对应会话并定位消息。允许只传 `topic`。目标不在最新一页时加载历史，消息已删除时给出提示 |
| 其他已登记应用路径 | 支持打开应用首页。未登记的路径、外部地址、未知参数、重复参数和不合法的记录 ID 均拒绝 |

`openAppTarget` 的返回值表示目标是否被接受。记录能否读取由服务端决定。应用用 `useAppRecord` 接收请求，并同步当前选中记录，窗口转全屏时保留定位。文件目录沿用 `openFilesAt`。文件委托成功后，当前页面在内存中保留最近一次委托的任务 ID 和来源目录。刷新页面或切换账号后，返回入口消失。下一步为备忘录补记录定位。

[记录定位](../web/src/composables/useAppNavigation.ts) · [通知点击](../web/src/components/NotificationBell.vue) · [应用清单](../web/src/utils/coreApps.ts) · [启动与返回](../web/src/stores/portal.ts) · [应用窗口](../web/src/components/AppWindowModal.vue) · [全屏页面](../web/src/layouts/AppPageLayout.vue) · [首屏加载](../web/src/composables/useAppLaunch.ts)

### 4. 定时任务与定时提醒

**现有入口**　计划任务支持用户维护的 Shell 和 Webhook，也支持明月内置的只读系统任务。调度器负责执行时间、超时、防止同一任务重入、最近 30 次运行历史、实时状态和失败通知。关闭浏览器后服务端继续调度。

现有系统任务 `attachments.cleanup` 每小时第 17 分钟检查一次。调度器决定何时运行，附件服务决定哪些内容可以回收。前端只能查看，接口也会拒绝编辑、停用、删除和手动执行。新增内置任务目前需要同时修改存储登记和调度分派。

**建议把两种需求分开。**

| 应用需求 | 应用提供 | 系统负责 |
| --- | --- | --- |
| 周期维护，例如附件清理 | 固定任务标识、名称、周期、超时和内置处理函数 | 统一登记，重启保留历史，执行并记录结果。用户输入不能指定内部函数 |
| 一次性提醒，例如明天下午查看某条备忘录 | 目标记录、接收人、提醒时间和可取消的预约标识 | 到期复核权限，通过通知服务发送一次。允许修改或取消预约，处理停机错过的时间 |

第二行是候选能力。可以用一个系统任务检查到期预约，不必为每条备忘录生成一条 Cron 命令。备忘录仍保持轻量，是否增加提醒按钮可单独决定。

**验收**　重复启动不会重复登记。一次性提醒改期后只在新时间提醒，取消或删除来源后不再发送，重试不产生重复消息。

[任务登记与历史](../internal/store/cron.go) · [调度与执行](../internal/service/cron/scheduler.go) · [计划任务页](../web/src/pages/CronPage.vue)

### 5. 浮动 Widget

**现有入口**　四种浮窗独立于门户网格，不占用桌面卡片的位置。普通浮窗在门户桌面上方、应用窗口下方。点击图钉开启「始终置顶」后，切换到其他应用或全屏页面仍可见，Dock 和对话框仍可操作。

**移动和调整大小**　用鼠标或手指拖动标题栏可移动浮窗。展开后，拖动右下角手柄可调整宽度和高度，双击手柄恢复默认大小。使用键盘时，按 Tab 将焦点移到标题栏或手柄，分别用方向键移动或调整大小。按住 Shift 可加快调整，在手柄上按 Enter 可恢复默认大小。

| 浮窗 | 从哪里添加 | 操作和边界 |
| --- | --- | --- |
| [浮动便签](../web/src/components/notes/FloatingNote.vue) | 在未归档的备忘录中点「贴为浮动便签」 | 可直接勾选清单，与编辑器共享同一条记录。关闭便签保留原文，归档或删除记录后移除便签。浮窗置顶与列表置顶互相独立 |
| [Agent 待审批](../web/src/components/widgets/ApprovalsWidget.vue) | Agent Hub 概览的「最新待审批事项」右侧，即使暂无任务也可添加 | 显示待审批任务总数和最近更新的一项。点击「查看任务」进入详情，用户在 Agent Hub 核对命令和工作目录后决定是否批准。浮窗不能提交审批 |
| [文件管理器](../web/src/components/widgets/FilesWidget.vue) | 在目录工具栏点「添加到桌面浮窗」 | 浏览目录、打开文件管理器、下载普通文件，或将文件带入委托表单。只记住最近成功打开的目录，导入和派发仍须确认 |
| [终端](../web/src/components/widgets/TerminalWidget.vue) | 在终端工具栏点「将当前会话移至浮窗」 | 当前标签移入浮窗，其他标签留在终端。折叠、展开和「放回终端」沿用同一连接。关闭活动浮窗须确认，断开后正在运行的程序可能停止 |

**显示偏好**　每种类型最多同时显示一个浮窗。重复调用 `add` 会更新目标、展开并将现有浮窗提到同层前面。

- **本机保存**　当前浏览器的 `localStorage` 按用户 ID 和账号创建时间区分布局。每个浮窗分别保存位置、展开时的尺寸、折叠状态和目标（便签 ID 或文件目录绝对路径）。置顶偏好单独保存，关闭再添加时仍生效。不同浏览器和设备各自布局，禁用本地存储后仍可在当前页面操作。
- **临时适配**　收起再展开时沿用原来的尺寸。窗口变窄时，浮窗临时缩小或移回可见区域，恢复宽屏后沿用已保存的布局。

浮窗配置只用于恢复显示。刷新后重新检查目标访问权限。便签正文、待审批任务详情、终端输出和连接票据均不写入浮窗配置。切换账号会卸载旧实例。退出登录或停用终端模块时，活动连接会断开。刷新页面只恢复终端外观，即使先放回应用也保持断开。点击「重连」后按当前权限建立**新会话**，不能恢复原来的 Shell 进程和上下文。

**开发接入**　普通入口只需声明类型和可选目标。下面是概览页和目录工具栏各自的用法。

```vue
<AddWidgetButton kind="approvals" />
<AddWidgetButton kind="files" :target="currentPath" :disabled="!currentPath || loading" />
```

1. 在 [实例管理](../web/src/stores/widgets.ts) 的 `widgetNames` 登记名称，在 `validTarget` 限定可以保存的目标。无目标的类型使用空字符串。审批任务 ID 由服务端实时提供，终端会话仅存于内存。
2. 在 [WidgetHost](../web/src/components/widgets/WidgetHost.vue) 的 `registry` 登记异步内容组件。组件接收 `WidgetInstance`，用 [WidgetFrame](../web/src/components/widgets/WidgetFrame.vue) 提供标题、图标和 `@open` 动作。外壳统一处理[拖动与边界限制](../web/src/composables/useFloatingPosition.ts)、调整大小、[层级](../web/src/utils/portalLayers.ts)、折叠和关闭。
3. 在应用中放置 [AddWidgetButton](../web/src/components/widgets/AddWidgetButton.vue)。默认调用 `useWidgetStore().add(kind, target)`。需要先保存记录或移交活动会话时，用 `@activate` 接管添加流程。关闭前需要确认时，在 `WidgetFrame` 上传入 `onDismiss`，确认后再调用 `widgets.close(kind)`。
4. 由应用读取数据并处理错误。待审批浮窗通过 `GET /api/v1/agents/summary?include_latest=true` 获取数量、任务 ID、项目名、任务序号和标题，无需加载正文或命令。合并相邻的任务更新事件，SSE 重连或页面恢复可见后重新查询。点击时复用 `openAppTarget`。涉及活动连接的应用可参考[终端会话管理](../web/src/stores/terminalSessions.ts)的分离、放回和销毁流程。

### 6. 委托 Agent 处理

**现有入口**　任何内置应用都可以用同一个方法打开可编辑的任务表单。以运维中心选中一段脱敏日志为例，下面用现有方法演示接入，运维页面尚未提供这个按钮。

```ts
import { useAgentTask } from '@/stores/agentTask'

const { openAgentTask } = useAgentTask()

function explainLog(selectedText: string) {
  openAgentTask({
    source: '运维中心',
    title: '分析这段服务日志',
    content: selectedText,
  })
}
```

这里的 `source` 是给用户看的来源名称。附件里的 `source` 则是服务端识别的来源类型。备忘录调用 `openAgentTask(noteTaskSnapshot(current.value))` 同时传入文字、清单和文件。文件管理器调用 `useAgentTask().openFileTask(selectedEntries, currentPath)`，传入用户勾选的普通文件和当前目录。两种来源都能在表单内打开「选择服务器文件」，跨目录补选。

应用只准备用户选中的材料。用户在表单内选择项目、修改内容、移除附件，再保存草稿或明确派发。Agent Hub 负责模型与 CLI 适配、按工作目录排队、命令审批、执行和结果。打开窗口、取消或保存草稿都不会直接运行 CLI。

**建议**　目前任务完成后会发系统通知。后续可让来源应用长期关联任务 ID，在服务端检查来源可见性后再提供返回入口。若用户希望把结果带回备忘录，先展示预览，再由用户确认追加。

**验收**　从两个不同应用都可以打开相同的任务表单。取消不留任务，提交失败保留输入。任务已创建但派发失败时给出已有任务入口，避免用户重复创建。

[通用入口](../web/src/stores/agentTask.ts) · [委托表单](../web/src/components/AgentTaskDialog.vue) · [加载和创建反馈](../web/src/components/AgentTaskLauncher.vue) · [执行队列](../internal/service/agents/queue.go) · [Agent 服务](../internal/service/agents/manager.go)

## 七项待抽取能力与接入场景

以下场景与文首的阶段表对应。即使已经有一处可用，也要等第二个应用接入才能验证公共入口的设计。

| 候选能力 | 已有基础 | 下一个可验证的场景 |
| --- | --- | --- |
| 全局搜索和快捷动作 | [命令面板](../web/src/components/CommandPalette.vue) 能搜应用和部分设置 | 备忘录、Agent Hub 分别提供有权查看的记录。一次搜索可直达备忘录或任务，也可执行「新建备忘录」 |
| 跨应用选取和发送 | [服务器文件选择器](../web/src/components/ServerFilePicker.vue)、[路径输入](../web/src/components/PathInput.vue)、[文件服务](../internal/service/files/manager.go)、[Anydrop](../internal/service/anydrop/service.go) | 文件管理器和委托窗口已接入。下一步评估备忘录编辑器直接导入，沿用相同的文件校验与确认 |
| 文件预览与打开方式 | [图片预览](../web/src/components/AppImagePreview.vue)、[文件接口](../internal/api/handlers_files.go) | 在备忘录和任务中点开同一张图，使用相同的预览和下载操作。各自的读取权限仍由服务端判断 |
| 后台作业与进度 | [商店同步](../internal/api/handlers_appstore.go)、[CLI 安装](../internal/service/agents/install.go) 都有进度和结果 | 离开应用后仍能查进度，完成或失败时可点通知返回。是否允许取消和重试由执行方声明 |
| 实时订阅 | [事件服务](../internal/events/hub.go) 和 [前端状态](../web/src/stores/telemetry.ts) 已连接监控、任务、通知 | Agent Hub 和待审批浮窗已共用状态事件。后续统一处理重连和请求合并，应用提供各自的查询方法 |
| 应用设置和显示偏好 | [门户偏好](../web/src/stores/portal.ts)、[应用设置](../internal/store/app_settings.go) 和[浮窗布局](../web/src/stores/widgets.ts) | 四种浮窗已按账号在本机保存布局。下一步区分应用内需要跨端同步的选项和仅适合本机的显示偏好 |
| 模块可用性和操作确认 | [功能启用提示](../web/src/components/AppFeatureGate.vue)、[确认和输入](../web/src/composables/useAppDialog.ts) 已可复用 | 从不同应用发起委托时，统一显示模块未启用、缺少项目或无权访问的处理入口。服务端仍须执行授权检查 |

基础控件和材质继续由 [MingYue UI](mingyue-ui.md) 提供。打开哪条记录、通知谁、附件能否分享、任务如何执行等规则留在明月。新应用按需使用公共入口，无需先建设一套插件框架。

## 每轮如何验收

### 第一阶段 · 两台设备验证通知和定位

1. 用两个浏览器登录同一实例，先停留在门户。发送一条 Anydrop 消息或触发一次 Agent 审批。检查两个收件箱的通知 ID 相同，各只有一条。使用测试 Webhook 时核对正文不含剪贴板、文件名、执行命令或输出。
2. 在一端点击提醒。检查记录定位、窗口切换全屏和另一端的未读数。分别试一次「全部已读」和「清空」，确认另一端不需手动刷新。
3. 断开其中一端，在另一端发送、读取或清除，恢复连接后核对列表。打开一条已删除的消息时应有明确反馈。退出账号再登录时不显示旧会话的临时状态。
4. 自动回归覆盖 [并发与重启去重](../internal/store/notifications_test.go)、[转发次数](../internal/service/notify/publish_test.go)、[双会话接口](../internal/api/notifications_sync_test.go) 和 [前端重连与竞态](../web/src/stores/telemetry.test.ts)。

### 第二阶段 · 从文件管理器委托 Agent

1. **选择和确认**　在列表、网格或多选工具栏点「委托给 Agent」。模块未启用时可查看命令或进入设置，缺少项目时可打开 Agent Hub。表单允许筛选与跨目录补选，最多选择 64 个普通文件，每个大于 0 字节且不超过 25 MiB。目录、符号链接和设备文件不参与导入。
2. **生成快照**　先检查名称、大小、同名文件所在目录和可见性提示。点击「确认导入」后才读取内容。停止导入会保留已完成的快照，继续时只处理剩余文件。选中后改动文件或撤回权限，检查错误是否可见，移除或重新选择后表单仍保留编辑内容。
3. **预览和提交**　从备忘录发起委托时，可把原附件和服务器文件放在同一表单预览和移除。选择项目和「暂不派发」后创建草稿，或明确选择 Agent 再派发。取消后应保留文件管理器里的选择，不创建任务。检查原文件改名或删除后草稿附件仍可读取。
4. **查看和返回**　点击成功提示中的「查看任务」，在详情中点「返回来源目录」。这里返回的是发起委托时的目录，项目工作目录仍有独立入口。直接在 Agent Hub 新建任务或从备忘录发起时，不显示该返回按钮。

自动回归覆盖 [读取与版本校验](../internal/service/files/snapshot_linux_test.go)、[导入、绑定与模拟执行](../internal/api/agent_file_import_test.go)、[列表和网格](../web/src/pages/FilesPage.test.js)、[跨目录选择](../web/src/components/ServerFilePicker.test.js) 和 [停止、重试及防重复提交](../web/src/components/AgentTaskDialog.test.js)。

### 第三阶段 · 四种桌面浮窗一起使用

1. **共存和层级**　添加四种浮窗，把其中一个设为始终置顶。打开应用再切换全屏，检查只有置顶浮窗仍可操作。重复添加待审批浮窗应展开已有实例。
2. **移动和调整大小**　分别用鼠标和触控拖动标题栏、右下角手柄，检查其他浮窗不受影响。用 Tab 聚焦标题栏和手柄，核对方向键及 Shift 加速。双击手柄、再次调整后按 Enter，两次都应恢复默认大小。
3. **布局恢复**　给四种浮窗设置不同的位置和尺寸。收起再展开、刷新页面，核对各自布局。缩窄窗口，检查标题栏和手柄仍可触达。再拉宽窗口，确认临时适配没有覆盖原布局。切换账号，检查不会出现上一账号的布局和内容。
4. **便签和文件**　在浮窗中勾选一项，再打开原备忘录核对结果。关闭浮窗后原文仍在。从文件浮窗进入子目录，尝试访问无权读取的目录，确认可回到可读目录。对普通文件点「委托给 Agent」，在确认导入前取消，检查没有导入文件或创建任务。
5. **审批**　先核对空列表，再用测试任务产生待审批请求。浮窗只显示数量和最近任务，点开后核对项目与任务序号。仅打开或关闭浮窗不能改变审批状态。在另一端处理任务，断线重连后核对数量。模块停用时应显示未启用提示。
6. **终端**　在测试会话中输出一行可识别文字，移到浮窗后折叠再展开，点「放回终端」确认原输出和会话仍在。再次移出，尝试关闭并取消，确认仍可操作。刷新测试页面后检查不会自动申请连接票据，手动重连后应是新会话。

自动回归覆盖 [实例与账号隔离](../web/src/stores/widgets.test.ts)、[层级与拖动](../web/src/components/widgets/WidgetFrame.test.js)、[便签同步](../web/src/stores/floatingNote.test.js)、[审批状态](../web/src/components/widgets/ApprovalsWidget.test.js)、[目录浏览](../web/src/components/widgets/FilesWidget.test.js) 和 [终端会话](../web/src/pages/TerminalPage.test.js)。

### 后续的取舍

第四阶段先统一系统任务登记，再用商店刷新和 CLI 安装验证后台作业的进度查询与失败通知。第五阶段用备忘录和 Agent 任务验证跨应用搜索与快捷动作。附件占用统计、执行结果快照和文件回收站可先由所属应用验证，分别复用附件引用、后台作业和系统清理。当前不安排历史数据迁移，也不增加独立工作流编辑器。每次接入一个应用，都在对应能力下更新入口、权限边界、已验证场景和下一步。
