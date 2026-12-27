# MingYue UI 接入与回同步清单

MingYue 使用 npm 发布的 `@mingyue-ui/core`、`@mingyue-ui/vue`、`@mingyue-ui/ai`，本次验证版本为 0.2.0。构建不依赖相邻的 mingyue-ui 源码目录。

## 已接入

- [入口](../web/src/main.ts) 注册 Vue 插件和唯一的 SVG 滤镜根节点。浮动玻璃使用 `v-my-glass`，主题、强调色、壁纸预设和玻璃参数由 core 提供。[主题适配](../web/src/utils/theme.ts) 保留旧版的三个本地缓存键。
- [全局样式](../web/src/assets/main.css) 在 Tailwind 的 components 层引入框架样式，让页面可以调整尺寸和响应式布局。通用控件与面板使用 `my-*` 和 `--my-*`。原有 `fluent-acrylic`、`fluent-popover`、`ui-modal-backdrop` 保留为项目标记，材质由框架提供。
- 表单、分段选择、筛选、进度、空状态与通用表格使用 Vue 组件。中文输入法组合事件、数字转换、文件选择和需要 DOM 引用的控件保留原生元素，配合 core 样式。文件列表与运维表格保留业务列、选择逻辑及响应式隐藏规则。
- 应用窗口和 Dock 复用框架的玻璃、标题栏与图标样式。窗口切换、Dock 拖拽、溢出菜单和移动端自动隐藏由 MingYue 管理。复杂表单与多层预览保留 Teleport 结构，遮罩不做模糊。

## 建议回同步到 mingyue-ui

| 优先项 | MingYue 实现 | 建议的框架能力与验收场景 |
| --- | --- | --- |
| 文本输入对话框 | [AppDialog.vue](../web/src/components/AppDialog.vue) 和 [useAppDialog.ts](../web/src/composables/useAppDialog.ts) | 在 `useConfirm` 上增加文本输入模式。支持默认值、选中文本、回车提交、取消返回 null。确认框默认聚焦取消，Tab 循环，Esc 只关闭最上层，关闭后恢复焦点。用文件夹新建、重命名和撤销令牌验证。 |
| 窄屏分栏导航 | [AppPageLayout.vue](../web/src/layouts/AppPageLayout.vue) | `MyNavbar` 的 split 模式可选窄屏换行。中间有搜索框或标签栏才占第二行，内容区和顶层渐变同步留出高度。当前小于 640px 时预留 52px，需兼容延迟挂载的 header portal。 |
| 开关的独立可访问名称 | [PortalSettingsPage.vue](../web/src/pages/PortalSettingsPage.vue)、[AppSettingsPage.vue](../web/src/pages/AppSettingsPage.vue) | `MySwitch` 支持将 aria-label 或 aria-labelledby 直接传给内部 checkbox。当前通过 label 和 sr-only 避免重复显示已有标题。 |
| 控件类型与输入法 | [AccountSettingsPage.vue](../web/src/pages/AccountSettingsPage.vue)、[AppFormModal.vue](../web/src/components/AppFormModal.vue) | `MyInput`、`MyTextarea` 支持中文组合输入完成后再更新模型。`MySelect` 保留数字选项类型，输入框支持 number 修饰符，明确清空时的值。 |
| 指标进度条 | [PortalWidgetCard.vue](../web/src/components/PortalWidgetCard.vue) | `MyProgress` 提供轨道高度与填充色或渐变变量，覆盖 CPU、内存、磁盘的常规和迷你显示，减少对内部选择器的依赖。 |
| 弹窗与多语言 | [AppFormModal.vue](../web/src/components/AppFormModal.vue)、[AppStorePage.vue](../web/src/pages/AppStorePage.vue) | `MyModal` 支持可滚动正文、固定页脚和可配置关闭按钮文案。`MyPagination` 提供总数与前后页文案插槽，保留简中、繁中、英语的当前体验。 |

## 框架源码已有，等 npm 升级后清理

下列提交来自配套的 mingyue-ui 仓库。先核对新包的类型和 CSS，再移除对应兼容代码。

| 框架提交 | MingYue 后续操作 |
| --- | --- |
| `35eecc9` | 移除 main.css 中针对 keep-light-text 的 0.2.0 保护规则。验证彩色图标、徽标和深色代码块。 |
| `2acb47a` | 在 SearchInput 和 PathInput 直接传 inputClass、required，移除本地类名和校验补丁。路径输入的 size 仍需单独核对。NotificationBell 可直接传 compact，独立触发器可用 glass，位于玻璃导航内的按钮继续避免嵌套模糊。 |
| `607626c` | 核对 useAppHeader 的 label、icon，删除重复元数据。检查分栏导航的点击穿透和应用视口布局，移除已由框架覆盖的规则。 |

## 回归检查

在 web 目录执行以下命令。

```sh
npm run build
npm run ai:check
npm run test -- src/utils/theme.test.ts src/utils/liquidGlass.test.ts src/stores/portal.test.ts src/components/AppDialog.test.ts src/components/PathInput.test.ts src/components/SearchInput.test.ts src/components/NotificationBell.test.ts src/components/PortalDock.test.ts src/i18n/i18n.test.ts
```

在 Chromium 中切换明暗主题，拖动玻璃滑块，检查窗口内外的浮层。用手机宽度打开文件管理器，确认搜索可用、上传按钮可见，取消新建文件夹后仍停留在当前目录。
