# 桌面浮窗接入指南

已有类型可以直接在应用工具栏放置 [AddWidgetButton](../web/src/components/widgets/AddWidgetButton.vue)。例如，`docker_mini` 会打开容器统计卡片。

```vue
<script setup lang="ts">
import AddWidgetButton from '@/components/widgets/AddWidgetButton.vue'
</script>

<template>
  <AddWidgetButton kind="docker_mini" />
</template>
```

需要定位记录时用 `:target="id"` 传入字符串。每种 `kind` 同时只有一个实例，再次添加会更新目标、展开并提到同层最前面。代码中也可调用 [`useWidget('files')`](../web/src/widgets/useWidget.ts) 的 `show(path)`、`setTarget(path)` 或 `close()`。`setTarget` 只更新已打开的浮窗。

## 选择接入方式

| 需求 | 示例 | 应用负责什么 |
| --- | --- | --- |
| 展示已有组件 | [门户卡片](../web/src/widgets/portalWidgets.ts) | 声明组件、参数和可选的打开路径 |
| 与应用共用交互逻辑 | [文件管理器](../web/src/components/widgets/FilesWidget.vue)、[浮动便签](../web/src/components/notes/FloatingNote.vue) | 提供精简视图，共用读取或编辑逻辑，处理目标变更 |
| 移交活动资源 | [终端](../web/src/components/widgets/TerminalWidget.vue) | 在应用和浮窗之间移交同一会话，处理放回、确认关闭和断线 |

新增应用浮窗时，用 [`defineWidget`](../web/src/widgets/defineWidget.ts) 在 [appWidgets.ts](../web/src/widgets/appWidgets.ts) 的 `appWidgets` 数组中登记。[注册表](../web/src/widgets/registry.ts) 自动推导 `WidgetKind`。ID 必须唯一，格式为 `^[a-z][a-z0-9_-]*$`。标题使用三语翻译键。图标和可选的默认尺寸在定义中设置，宿主和外壳负责挂载、定位、分层和调整大小。

### 1. 展示已有组件

将以下定义加入 `appWidgets` 数组，在工具栏放置 `<AddWidgetButton kind="doctor_command" />`。浮窗展示[可复制的体检命令](../web/src/components/FeatureCommand.vue)，由用户在终端执行。

```ts
defineWidget({
  id: 'doctor_command', title: 'gate.copyCmd', icon: Terminal,
  component: defineAsyncComponent(() => import('@/components/FeatureCommand.vue')),
  props: { command: 'mingyue doctor', compact: true },
  openApp: '/apps/terminal',
})
```

[WidgetHost](../web/src/components/widgets/WidgetHost.vue) 自动包裹 [WidgetFrame](../web/src/components/widgets/WidgetFrame.vue)。`props` 可写成 `target => ({ id: target })`。`openApp` 接受[内置应用路径](../web/src/utils/coreApps.ts)或生成该路径的函数，省略时隐藏打开按钮。记录参数须符合 [`openAppTarget`](../web/src/composables/useAppNavigation.ts) 的校验。

**门户卡片**　8 种标准卡和 15 种紧凑卡已按[卡片目录](../web/src/widgets/portalCards.ts)批量注册，无需在 `appWidgets` 重复登记。新增时补齐目录和渲染分支，在 [portalWidgets.ts](../web/src/widgets/portalWidgets.ts) 设置图标和跳转目标。网格和浮窗使用相同的 `type`，布局互相独立。

**共享数据源**　[信息卡片](../web/src/components/PortalWidgetCard.vue)直接读取共用的 SSE 快照和历史。天气、容器、Agent 统计、服务和进程各在所属 Pinia store 创建一次 [`usePortalCardSource`](../web/src/composables/usePortalCardSource.ts)。网格、选择器和浮窗调用同一 `subscribe()`，在 `watch` 回调中用 `onCleanup(subscribe())` 注册退订。同一来源共享进行中的请求和定时器，最后一处退订后取消。标签页隐藏时暂停定时刷新，恢复可见后重新读取。账号或来源键改变时丢弃旧结果。

### 2. 共用交互逻辑

需要自定义打开或关闭动作时，设置 `customFrame: true`。宿主只传入 `widget`，组件自行使用 `WidgetFrame`，通过 `@open` 处理跳转，`#actions` 可放额外按钮。

默认只接受空目标。已注册的 [`files`](../web/src/widgets/appWidgets.ts) 通过 `validateTarget` 额外接受绝对路径。在目录工具栏使用 `<AddWidgetButton kind="files" :target="currentPath" :disabled="!currentPath || loading" />`。以下精简视图显示当前目录并支持返回文件管理器。

```vue
<script setup lang="ts">
import { watch } from 'vue'
import { useRouter } from 'vue-router'
import WidgetFrame from '@/components/widgets/WidgetFrame.vue'
import { useFileDirectory } from '@/composables/useFileDirectory'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import type { WidgetInstance } from '@/stores/widgets'
import { useWidget } from '@/widgets/useWidget'

const props = defineProps<{ widget: WidgetInstance }>()
const { t } = useI18n()
const router = useRouter()
const portal = usePortalStore()
const { setTarget } = useWidget('files')
const { load, cancel, currentPath, loading, errorMsg } = useFileDirectory()

watch(() => [props.widget.target, props.widget.collapsed] as const, async ([path, folded]) => {
  if (folded) return cancel()
  if (path && currentPath.value === path) return
  const result = await load(path)
  if (result && !result.signal.aborted) setTarget(result.path)
}, { immediate: true, flush: 'sync' })

function openFolder() {
  portal.openFilesAt({ dir: props.widget.target || '~' }, router)
}
</script>

<template>
  <WidgetFrame :widget="widget" @open="openFolder()">
    <div role="status" class="min-h-0 overflow-auto break-all p-3">
      {{ loading ? t('files.readingDir') : errorMsg || currentPath }}
    </div>
  </WidgetFrame>
</template>
```

[`useFileDirectory`](../web/src/composables/useFileDirectory.ts) 在应用和浮窗各实例化一次，分别维护目录和请求，互不改变对方的选择。只有读取成功才记住目录。需要共享记录时可参考[便签状态](../web/src/stores/floatingNote.ts)。权限仍由服务端检查。[待审批浮窗](../web/src/components/widgets/ApprovalsWidget.vue)只显示摘要，实际审批留在任务详情。

### 3. 移交活动会话

沿用 `customFrame: true`，在应用的 Pinia store 中创建 [`useWidgetSession`](../web/src/widgets/useWidgetSession.ts)，这样切换页面不会销毁移出的会话。以下是[终端会话管理](../web/src/stores/terminalSessions.ts)中的核心调用。

```ts
import type { TerminalSession } from '@/utils/terminalSession'
import { useWidgetSession } from '@/widgets/useWidgetSession'

// 在 defineStore 的 setup 内创建
const { account, floating, returnRequested, detach, restore, disconnect } =
  useWidgetSession<TerminalSession>('terminal', { onClose: tab => tab.dispose() })
```

- **移出**　在[终端页](../web/src/pages/TerminalPage.vue)用 `<AddWidgetButton kind="terminal" @activate="detachActiveTab" />` 接管默认添加。只有 `sessions.detach(tab)` 成功后才移除原标签，保留连接。两处复用 [TerminalViewport](../web/src/components/TerminalViewport.vue) 挂载同一会话。
- **放回**　浮窗设置 `sessions.returnRequested = true` 并打开应用。终端页就绪后调用 `sessions.takeBack(fontSize)`，由 store 内部的 `restore()` 先取回资源再关闭浮窗。`restore()` 返回 `null` 表示只有布局，此时 `takeBack` 创建断开的标签。返回 `undefined` 表示账号或浮窗已不可用。
- **销毁**　通过 `:on-dismiss="dismiss"` 拦截关闭，确认后再调用 `widgets.close('terminal')`。模块停用时调用 `disconnect()`。关闭、切换账号和销毁 store 都会释放仍由浮窗持有的资源。刷新后需用户手动重连，重新检查权限并申请新票据。

## 生命周期与验收

[宿主](../web/src/App.vue)按账号挂载。普通浮窗和置顶浮窗分层挂到 `body`，各层独立排序。收起和切换页面只改变可见性，组件仍挂载。需要暂停的工作应监听 `widget.collapsed`，卸载时取消未完成请求，忽略迟到的响应。

[本机偏好](../web/src/stores/widgets.ts)按用户 ID 和账号创建时间隔离，保存目标、位置、展开尺寸、折叠状态与置顶偏好。关闭移除该实例的布局和目标，保留置顶偏好。不要保存正文、文件内容、命令、票据或连接对象。

按[系统能力第三阶段验收清单](system-capabilities.md)检查网格与浮窗独立、重复添加、账号隔离、鼠标和触控操作、窄屏临时适配及会话放回。新增类型至少覆盖目标校验、入口、关闭和恢复。可在 `web/` 运行相关测试。

```sh
npm run test -- src/widgets src/stores/widgets.test.ts src/components/widgets \
  src/pages/PortalHomePage.test.js src/components/PortalWidgetCard.test.js src/pages/TerminalPage.test.js
```
