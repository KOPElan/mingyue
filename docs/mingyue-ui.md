# MingYue UI 接入与回同步清单

MingYue 从 npm 安装 `@mingyue-ui/core`、`@mingyue-ui/vue` 和开发工具 `@mingyue-ui/ai`。[依赖锁文件](../web/package-lock.json)已经锁定三个包的 [0.2.1 版本](https://github.com/KOPElan/mingyue-ui/tree/v0.2.1)。在 `web` 中执行 `npm ci` 即可复现，不需要相邻的框架源码目录。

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

- [入口](../web/src/main.ts) 注册 Vue 插件和唯一的 SVG 滤镜根节点。浮动玻璃使用 `v-my-glass`。[主题适配](../web/src/utils/theme.ts) 保留旧版的三个本地缓存键。
- [全局样式](../web/src/assets/main.css) 在 Tailwind 的 components 层引入框架样式。保留 `fluent-acrylic`、`fluent-popover`、`ui-modal-backdrop` 项目标记。深底区域的 `keep-light-text` 由 core 处理，已移除本地兼容规则。
- 应用窗口和 Dock 复用框架的材质、标题栏与图标样式。窗口切换、拖拽、应用的启动与移除、移动端自动隐藏仍由业务层管理。多层预览由框架传送到 body，遮罩不做模糊。

## 0.2.1 之后的接入与回补

- [Anydrop](../web/src/pages/AnydropPage.vue) 使用单行起始的 `MyTextarea`。Enter 换行，Ctrl / Command + Enter 发送，中文选字时不触发发送。粘贴文件走附件上传，粘贴文本仍由浏览器处理。
- [Docker](../web/src/pages/DockerPage.vue) 使用 `MyInput` 输入镜像名。提交中的重复请求会被忽略，成功后保留用户键入的下一个镜像名。
- 两处均在外层容器添加 `.my-input-group`，直接子级输入控件共用外层背景和焦点环。样式、文档示例和 AI 清单已回补到 [mingyue-ui 929f173](https://github.com/KOPElan/mingyue-ui/commit/929f173)。**待新版 core 发布后**，升级依赖并移除 [main.css](../web/src/assets/main.css) 中标注的同名兼容规则，保留模板类名。
- 文件管理、Anydrop 上传和已挂载分区用量使用带无障碍名称的 `MyProgress`。文件上传和隐藏提交字段继续使用原生控件。文件列表复选框由表格提供。
- Anydrop 和 Agent Hub 的高度由 [AppPageLayout](../web/src/layouts/AppPageLayout.vue) 根据可用视口分配。移动端为 Dock 预留空间，顶栏换行高度只在布局层计算一次。

## 复杂弹窗、表格和浮动菜单

本轮使用 npm 0.2.1 的公开接口。以下业务适配放在 MingYue，待回补项尚未发布。

| 接入范围 | 业务层保留的行为 | 建议回补到 mingyue-ui |
| --- | --- | --- |
| 35 处业务弹窗接入 `MyModal`，包括[计划任务](../web/src/pages/CronPage.vue)、[商店安装与预检](../web/src/pages/AppStorePage.vue)、[Agent](../web/src/pages/AgentsPage.vue) 和文件操作 | 用 `useId()` 和 `form` 关联固定页脚与可滚动表单，保留原生校验、保存中禁止关闭、日志自动滚动和多层关闭顺序。 | 提供窄屏紧凑间距、正文滚动容器引用，以及固定页脚提交按钮与表单关联的示例。 |
| [AppImagePreview](../web/src/components/AppImagePreview.vue) 统一 Agent、Anydrop、应用商店的图片预览 | 业务提供图片地址、当前下标、切图逻辑和原图链接。方向键仅响应当前预览。 | 基于 `MyModal` 增加图片预览组件，支持自适应宽高、序号、上一张与下一张、打开原图和嵌套焦点恢复。 |
| 文件、磁盘、Docker、运维新增 6 处 `MyDataTable`，共 8 处。Agent Markdown 使用 `.my-table-wrap` 和 `.my-table` | [文件页](../web/src/pages/FilesPage.vue) 在捕获阶段读取 Shift，保留筛选范围外的选择。窄屏按列隐藏权限和时间，批量操作折叠进菜单。 | 选择事件提供行、索引、修饰键和全选范围。支持保留不可见项、复选框译文、函数行键、表头插槽和按列设置响应式样式，移除页面对列序号的依赖。 |
| [AppActionMenu](../web/src/components/AppActionMenu.vue) 基于 `MyPopover` 和 `.my-menu`，覆盖语言、商店分类、Dock、快传主题、文件批量操作、Agent 指派与引擎信息 | 指派项展示模型和命令行类型，Dock 区分打开、移除。使用方向键、Home、End、Tab 和 Esc，跳过禁用项。打开弹窗前先把焦点还给菜单按钮。 | `MyMenu` 增加富内容、图标、独立次操作插槽和键盘导航。浮层支持根据可用空间自动翻转、动态内容重新定位，Esc 只关闭最上层。 |
| [AgentMentionEditor](../web/src/components/AgentMentionEditor.vue) 使用框架菜单样式和 `listbox` | 编辑器持有光标和选区，保留独立 Teleport 与上下定位。通过 `aria-activedescendant` 指示选项，中文选字时不提交。 | 为 `MyPopover` 增加外部锚点与虚拟锚点，提供焦点留在输入区的建议列表模式。 |

## 回归检查

在 `web` 目录执行以下命令。

```sh
npm run build
npm run ai:check
npm run test -- BusinessModals.test AppImagePreview.test AppActionMenu.test AgentMentionEditor.test AgentRichText.test AppDialog.test AppFormModal.test PathInput.test SearchInput.test NotificationBell.test PortalDock.test theme.test liquidGlass.test i18n.test portal.test AgentSettingsPage.test AgentsPage.test AnydropPage.test FilesPage.test DockerPage.test DisksPage.test
```

在 Chromium 中切换明暗主题并调整玻璃参数。用 320px 宽度打开新建应用，检查正文滚动、保存按钮可见、必填校验和 Esc 关闭后的焦点恢复。在文件管理器检查搜索、上传和取消新建文件夹。商店每页 24 项时翻到第二页，请求偏移量应为 24，改成每页 12 项后偏移量应回到 0。

在 320px、390px 和桌面宽度下检查 Anydrop 和 Docker 的输入框，确保聚焦后只有一层焦点环，发送栏在 Dock 上方，键盘提交不会清掉下一次输入。

在文件列表中单选后按 Shift 跨行勾选，筛选后全选和取消全选不应改变隐藏项。在 320px 和 390px 下从批量操作菜单打开移动弹窗，按 Esc 后焦点应回到菜单按钮。用键盘从快传主题菜单打开编辑弹窗，重复同一检查。商店安装时先关闭预检，底层安装页应保留。检查 Agent 输入法选字不会触发提及确认或提交。
