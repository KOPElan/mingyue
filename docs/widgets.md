# 桌面浮窗接入指南

先确定用户要带走的是整个应用、某条记录，还是一条正在运行的会话。入口放在对应对象旁边。浮窗复用现有的组件、数据和权限检查，布局独立于门户网格。

| 场景 | 入口和行为 | 实例 |
| --- | --- | --- |
| 门户信息卡、[待审批](../web/src/components/widgets/ApprovalsWidget.vue) | 卡片或概览内添加，原页面保留。审批需回任务详情操作 | 每种一个 |
| [文件管理器](../web/src/pages/FilesPage.vue) | 应用右上角「转为浮窗」，带走当前目录。成功后关窗，全屏和手机回门户 | 一个，可切换目录 |
| [备忘录](../web/src/pages/NotesPage.vue)、[Anydrop](../web/src/pages/AnydropPage.vue)、[Agent 任务](../web/src/pages/AgentsPage.vue) | 在编辑区、主题栏或任务详情添加，原页面保留 | 每条记录一个 |
| [终端](../web/src/pages/TerminalPage.vue) | 每个标签标题后可移出该会话，移出最后一个才退出应用 | 每个会话一个 |

## 注册和定位

在 [appWidgets.ts](../web/src/widgets/appWidgets.ts) 中用 [defineWidget](../web/src/widgets/defineWidget.ts) 登记应用浮窗。[注册表](../web/src/widgets/registry.ts) 根据定义推导 `WidgetKind`。`id` 必须唯一且匹配 `^[a-z][a-z0-9_-]*$`。指定三语标题键、图标、组件和可选尺寸。[宿主](../web/src/components/widgets/WidgetHost.vue)和[外壳](../web/src/components/widgets/WidgetFrame.vue)处理挂载、拖动、调整大小、分层和折叠。

- `instances: 'single'` 为默认值。同类浮窗复用一个实例，允许 `setTarget(path)` 更新目标。
- `instances: 'per-target'` 按 `kind` 和 `target` 区分。同一目标再次添加会展开并提到同层最前，不同目标互不覆盖。目标不可就地更换。提供 `validateTarget` 校验字符串，没有校验器时只接受空字符串。服务端仍须验证权限。
- 临时会话可设置 `transientTarget: true`，关闭后清除这个目标的置顶偏好。
- 列表和多实例组件用 [useWidget](../web/src/widgets/useWidget.ts) 绑定具体目标，例如 `useWidget('agent_task', () => String(task.value.id))`，调用 `show()` 或 `close()`。直接用 [store](../web/src/stores/widgets.ts) 时显式传入 `get(kind, target)`、`close(kind, target)`。省略目标会选最前面的同类浮窗，传 `''` 则精确匹配空目标。渲染键统一用 `widgetKey(widget)`。

已注册的普通入口使用 [AddWidgetButton](../web/src/components/widgets/AddWidgetButton.vue)。`@activate` 接管默认操作，适合需要先保存的便签。要在移交成功后退出应用，使用 [AppWidgetButton](../web/src/components/AppWidgetButton.vue)。它检查当前账号、路由和窗口归属，仅用于已实现移交逻辑的文件管理器和终端。

```vue
<script setup lang="ts">
import AddWidgetButton from '@/components/widgets/AddWidgetButton.vue'
defineProps<{ taskId: number }>()
</script>

<template>
  <AddWidgetButton kind="docker_mini" />
  <AddWidgetButton kind="agent_task" :target="String(taskId)" />
</template>
```

## 1. 复用展示组件

以下定义放入 `appWidgets` 数组后，即可用 `<AddWidgetButton kind="doctor_command" />` 展示[可复制的体检命令](../web/src/components/FeatureCommand.vue)。命令由用户自行执行。

```ts
defineWidget({
  id: 'doctor_command', title: 'gate.copyCmd', icon: Terminal,
  component: defineAsyncComponent(() => import('@/components/FeatureCommand.vue')),
  props: { command: 'mingyue doctor', compact: true },
  openApp: '/apps/terminal',
})
```

默认由宿主包裹 `WidgetFrame`。`props` 也可写成 `target => ({ id: target })`。`openApp` 接受[内置应用路径](../web/src/utils/coreApps.ts)或生成路径的函数，省略时隐藏打开按钮。带记录参数的路径须通过 [openAppTarget](../web/src/composables/useAppNavigation.ts) 校验。

[门户卡片目录](../web/src/widgets/portalCards.ts)的 23 张卡片由 [portalWidgets.ts](../web/src/widgets/portalWidgets.ts) 批量注册。新增卡片只需补目录、[渲染分支](../web/src/components/PortalWidgetCard.vue)、图标和跳转目标。网格、选择器和浮窗共用 SSE 快照。需要按需请求时，在所属 Pinia store 创建一次 [usePortalCardSource](../web/src/composables/usePortalCardSource.ts)。各视图在 `watch` 中调用 `onCleanup(subscribe())`，共享进行中的请求和定时器，最后一处退订后取消。

## 2. 按记录显示内容

需要自己的打开动作、工具栏或关闭确认时，设置 `customFrame: true`。组件接收 `widget`，自行包裹 `WidgetFrame`，通过 `@open` 跳转，使用 `#actions` 补充操作。

正整数 ID 的只读视图可用 [useWidgetRecord](../web/src/widgets/useWidgetRecord.ts)。下面是 [Anydrop 主题浮窗](../web/src/components/widgets/AnydropWidget.vue)的精简示例。注册使用 `instances: 'per-target'` 和 `validateTarget: recordID`，读取不到目标时显示不可用，避免误开默认主题。

```vue
<script setup lang="ts">
import { apiClient } from '@/api/client'
import WidgetFrame from '@/components/widgets/WidgetFrame.vue'
import { useAppNavigation } from '@/composables/useAppNavigation'
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import type { WidgetInstance } from '@/stores/widgets'
import { useWidgetRecord } from '@/widgets/useWidgetRecord'

const props = defineProps<{ widget: WidgetInstance }>()
const { t } = useI18n()
const { openAppTarget } = useAppNavigation()
const telemetry = useTelemetryStore()
const { data, busy, failed } = useWidgetRecord({
  widget: () => props.widget,
  tick: telemetry.recordTick('anydrop', () => props.widget.target),
  async load(id, signal) {
    const { data } = await apiClient.GET('/api/v1/anydrop/topics', { signal, cache: 'no-store' })
    const topic = data?.topics?.find(item => item.id === id)
    if (!topic) throw new Error('Unavailable')
    return topic
  },
})
</script>

<template>
  <WidgetFrame :widget="widget" @open="data && openAppTarget('/apps/anydrop?topic=' + data.id)">
    <p class="min-h-0 overflow-auto break-words p-3" role="status">
      {{ failed ? t('widget.recordUnavailable') : busy ? t('common.loading') : data?.name }}
    </p>
  </WidgetFrame>
</template>
```

- `load` 收到数字 ID 和 `AbortSignal`。收起、浏览器标签隐藏、离开门户的普通浮窗暂停请求，恢复时重新加载。`tick` 合并短时间内的事件，离线时回退到定时查询。`invalidate` 可跟踪权限版本，`reset` 用于清理分页状态。
- [Agent 任务浮窗](../web/src/components/widgets/AgentTaskWidget.vue)先检查模块，再读取指定任务。运行进度与详情页共用[任务事件流](../web/src/stores/agentTaskStreams.ts)，在暂停或卸载时取消订阅。浮窗独立进度流最多同时连接两路，其他浮窗仍同步任务状态，等连接空闲后自动补位。审批、回复等操作留在应用内。
- [备忘录](../web/src/stores/floatingNote.ts)使用字符串 ID，按记录共享编辑和勾选状态。[文件浮窗](../web/src/components/widgets/FilesWidget.vue)与应用各自调用 [useFileDirectory](../web/src/composables/useFileDirectory.ts)，只有读取成功才调用 `useWidget('files').setTarget(path)`，不改变另一视图的选择。

## 3. 移交活动会话

在应用的 Pinia store 内创建 [useWidgetSession](../web/src/widgets/useWidgetSession.ts)，让活动资源独立于页面生命周期。例如[终端会话管理](../web/src/stores/terminalSessions.ts)使用以下接口。

```ts
import type { TerminalSession } from '@/utils/terminalSession'
import { useWidgetSession } from '@/widgets/useWidgetSession'

const { account, floating, returns, requestReturn, detach, restore, disconnect } =
  useWidgetSession<TerminalSession>('terminal', { onClose: tab => tab.dispose() })
```

1. **移出**　[终端会话](../web/src/utils/terminalSession.ts)使用 `term-` 加 32 位小写十六进制随机串作为本机标识。标签按钮用 `:target="tab.widgetTarget"` 和 `:handoff="detachTab"`，阻止点击冒泡。按目标找到标签，`detach(tab, target)` 成功后才从页面移除它。`handoff` 只在最后一个标签移出后返回 `true`，触发关窗或返回门户。
2. **放回**　[终端浮窗](../web/src/components/widgets/TerminalWidget.vue)用 `floating.get(target)` 查找自己的会话。`requestReturn(target)` 将目标加入去重队列。应用就绪后逐个处理 `returns`，由 `restore(target)` 先收回资源再关浮窗。两处用 [TerminalViewport](../web/src/components/TerminalViewport.vue) 挂载同一会话，保留缓冲区和连接。
3. **恢复与关闭**　`restore` 返回 `undefined` 表示目标已失效，`null` 表示只有布局。兼容旧布局的空目标，刷新后仅手动重连才申请票据。用 `:on-dismiss="dismiss"` 确认关闭活动会话，再调用 `widgets.close('terminal', target)`。模块停用时调用 `disconnect()`，退出账号和销毁 store 也会释放所属资源。

## 本机偏好与验收

[宿主](../web/src/App.vue)按账号挂载，普通浮窗位于门户上方、应用下方，置顶浮窗跨页面显示。按用户 ID 和账号创建时间隔离本机偏好，保存目标、位置、尺寸、收起和置顶状态。关闭移除该实例的布局，终端同时清除该会话的置顶偏好。不要将正文、文件内容、命令、票据或连接对象写入布局。

按[系统能力第三阶段](system-capabilities.md)检查以下行为。在 `web/` 只运行本次改动相关的测试。

- 重复添加同一目标，确认只展开和前置。打开两个不同目标，分别拖动、调整大小、置顶、关闭、刷新和切换账号，检查互不干扰。
- 测试桌面窗口、全屏和手机。文件管理器应带走当前目录，失败或加载中不退出。终端移走非活动标签时原选择不变，最后一个标签移出才退出，单独放回不应再申请票据。
- 验证断网重连、收起后恢复、撤销权限、记录删除和迟到响应。确认其他任务、主题和便签的数据不会串入。

```sh
npm run test -- src/widgets src/stores/widgets.test.ts src/components/widgets \
  src/components/AppWidgetButton.test.js src/pages/TerminalPage.test.js src/pages/FilesPage.test.js
```
