# MingYue UI 接入与回同步清单

MingYue 从 npm 安装 `@mingyue-ui/core`、`@mingyue-ui/vue` 和开发工具 `@mingyue-ui/ai`。[依赖锁文件](../web/package-lock.json)已经锁定三个包的 [0.2.2 版本](https://github.com/KOPElan/mingyue-ui/tree/v0.2.2)。在 `web` 中执行 `npm ci` 即可复现，不需要相邻的框架源码目录。

## 0.2.1 已回补并接入

| 使用场景 | 框架能力与业务边界 |
| --- | --- |
| [确认和文本输入](../web/src/composables/useAppDialog.ts) | `MyConfirmDialog` 统一处理焦点和键盘操作。`useConfirm().prompt()` 支持初始文本，取消返回 `null`。业务层保留翻译、操作类型和调用接口。 |
| [移动端导航](../web/src/layouts/AppPageLayout.vue) | `MyNavbar` 通过 `wrap-center`、`center-id` 接收延迟挂载的搜索框与标签栏。内容区和顶部渐变跟随 `--my-header-extra`，没有中间内容时不留空行。`useAppHeader` 直接从框架导出。 |
| [应用编辑](../web/src/components/AppFormModal.vue) | `MyModal` 提供滚动正文和固定页脚。用 `form` 属性把页脚提交按钮关联到表单，保留浏览器必填校验。`MyFormField` 关联标签，必填星号只显示一次。登录和初始化表单也使用同一套字段。 |
| [账户](../web/src/pages/AccountSettingsPage.vue)、计划任务、共享和应用配置 | `MyInput`、`MyTextarea` 在中文输入法组合结束后更新模型。`v-model.number` 清空后得到空字符串，提交前按字段要求校验。`MySelect` 保留数字选项类型。`MySwitch` 可将无障碍名称传给内部控件。 |
| [应用商店](../web/src/pages/AppStorePage.vue) | `MyPagination` 复用翻页逻辑和禁用状态。页面提供简中、繁中、英文文案，并将页码换算为请求偏移量。切换每页数量后从第一页加载。 |
| [门户指标](../web/src/components/PortalWidgetCard.vue) | `MyProgress` 通过 `height` 和 `fill` 设置普通与迷你进度条的高度、纯色或渐变。 |
| [路径](../web/src/components/PathInput.vue)、[搜索](../web/src/components/SearchInput.vue)和通知 | 路径建议仍由文件接口提供。尺寸、输入样式和必填校验直接传给框架。通知铃使用 `compact`，嵌在玻璃导航内时避免叠加模糊。 |

## 主题和业务布局

- [入口](../web/src/main.ts) 只全局注册 `v-my-glass` 指令和唯一的 SVG 滤镜根节点。各页显式导入使用的组件，避免把整套组件加入首屏。[主题适配](../web/src/utils/theme.ts) 保留旧版的三个本地缓存键。
- [全局样式](../web/src/assets/main.css) 在 Tailwind 的 components 层引入框架样式。保留 `fluent-acrylic`、`fluent-popover`、`ui-modal-backdrop` 项目标记。深底区域的 `keep-light-text` 由 core 处理，已移除本地兼容规则。
- 应用窗口和 Dock 复用框架的材质、标题栏与图标样式。窗口切换、拖拽、应用的启动与移除、移动端自动隐藏仍由业务层管理。多层预览由框架传送到 body，遮罩不做模糊。

## 0.2.2 接入与回补

- [Anydrop](../web/src/pages/AnydropPage.vue) 使用单行起始的 `MyTextarea`。Enter 换行，Ctrl / Command + Enter 发送，中文选字时不触发发送。粘贴文件走附件上传，粘贴文本仍由浏览器处理。
- [Docker](../web/src/pages/DockerPage.vue) 使用 `MyInput` 输入镜像名。提交中的重复请求会被忽略，成功后保留用户键入的下一个镜像名。
- 两处均在外层容器添加 `.my-input-group`，直接子级输入控件共用外层背景和焦点环。样式由 core 提供，已移除 [main.css](../web/src/assets/main.css) 中的同名兼容规则。
- 文件管理、Anydrop 上传和已挂载分区用量使用带无障碍名称的 `MyProgress`。文件上传和隐藏提交字段继续使用原生控件。文件列表复选框由表格提供。
- Anydrop 和 Agent Hub 的高度由 [AppPageLayout](../web/src/layouts/AppPageLayout.vue) 根据可用视口分配。移动端为 Dock 预留空间，顶栏换行高度只在布局层计算一次。

### 复杂弹窗、表格和浮动菜单

[框架 0.2.2](https://github.com/KOPElan/mingyue-ui/tree/v0.2.2) 已覆盖上轮清单。新增组件、插槽和事件同步记录在框架文档及 `@mingyue-ui/ai` 清单中。

| 接入范围 | 框架负责 | 项目保留 |
| --- | --- | --- |
| 35 处业务弹窗，包括[计划任务](../web/src/pages/CronPage.vue)和[商店安装与预检](../web/src/pages/AppStorePage.vue) | `MyModal` 提供窄屏间距、固定页脚、正文引用、焦点恢复和分层关闭。 | 用 `useId()` 关联原生表单，保存时锁定关闭。安装日志只滚动 `detailDialog.body`，不滚动底层页面。 |
| Agent、Anydrop、应用商店的[图片预览](../web/src/components/AppImagePreview.vue) | `MyImagePreview` 支持序号、方向键、打开原图和自适应尺寸。 | 提供文案、预览层级、图片地址和下标切换策略。 |
| 8 处 `MyDataTable` | 通过列的 `class` 同步控制表头和单元格，支持函数行键、表头插槽、复选框译文和 `selection-change` 事件。 | [文件页](../web/src/pages/FilesPage.vue) 启用 `range-selection` 与 `preserve-selection`，用文件路径共享表格与网格的选择起点。运维和 Docker 使用函数行键。Markdown 用 `.my-table-wrap` 和 `.my-table`。 |
| 语言、商店分类、Dock、快传主题、文件批量操作、Agent 指派和引擎信息 | `MyMenu` 支持富内容、图标和独立次操作插槽，负责方向键、Home、End、Tab 和 Esc。`MyPopover` 自动翻转、监听尺寸变化并支持外部或虚拟锚点。 | 已删除本地菜单封装。Dock 独立处理打开与移除，Agent 指派与提及共用 [AgentMenuProfile](../web/src/components/AgentMenuProfile.vue)。 |
| [Agent 提及编辑器](../web/src/components/AgentMentionEditor.vue) | `MySuggestionList` 管理下拉列表、活动项滚动、方向键和确认，焦点保留在编辑器。 | 维护光标选区、过滤和插入逻辑。输入法选字期间不转发确认键。 |

### 后续观察

文件管理的网格视图仍单独实现 Shift 区间选择。若另一处网格也需要跨视图多选，可以将基于稳定键的区间计算提取为框架组合函数。Agent 的命令行类型、模型与推理强度属于业务数据，展示组件保留在 MingYue。

## 回归检查

在 `web` 目录执行以下命令。

```sh
npm run build
npm run ai:check
npm run test -- BusinessModals.test AppImagePreview.test AgentAssignMenu.test AgentMentionEditor.test AgentRichText.test AppDialog.test AppFormModal.test PathInput.test SearchInput.test NotificationBell.test PortalDock.test theme.test liquidGlass.test i18n.test portal.test AgentSettingsPage.test AgentsPage.test AnydropPage.test FilesPage.test DockerPage.test DisksPage.test
```

在 Chromium 中切换明暗主题并调整玻璃参数。用 320px 宽度打开新建应用，检查正文滚动、保存按钮可见、必填校验和 Esc 关闭后的焦点恢复。在文件管理器检查搜索、上传和取消新建文件夹。商店每页 24 项时翻到第二页，请求偏移量应为 24，改成每页 12 项后偏移量应回到 0。

在 320px、390px 和桌面宽度下检查 Anydrop 和 Docker 的输入框，确保聚焦后只有一层焦点环，发送栏在 Dock 上方，键盘提交不会清掉下一次输入。

在文件列表中单选后按 Shift 跨行勾选，筛选后全选和取消全选不应改变隐藏项。在 320px 和 390px 下从批量操作菜单打开移动弹窗，按 Esc 后焦点应回到菜单按钮。用键盘从快传主题菜单打开编辑弹窗，重复同一检查。商店安装时先关闭预检，底层安装页应保留。检查 Agent 输入法选字不会触发提及确认或提交。
