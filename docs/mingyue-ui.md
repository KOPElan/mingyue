# MingYue UI 接入与回同步清单

MingYue 从 npm 安装 `@mingyue-ui/core`、`@mingyue-ui/vue` 和开发工具 `@mingyue-ui/ai`。[依赖锁文件](../web/package-lock.json)锁定三个包的 [0.3.4 版本](https://github.com/KOPElan/mingyue-ui/tree/v0.3.4)。在 `web` 目录执行 `npm ci`，无需相邻的框架源码目录。

## 0.2.1 已回补并接入

| 使用场景 | 框架能力与业务边界 |
| --- | --- |
| [确认和文本输入](../web/src/composables/useAppDialog.ts) | `MyConfirmDialog` 统一处理焦点和键盘操作。`useConfirm().prompt()` 支持初始文本，取消返回 `null`。业务层保留翻译、操作类型和调用接口。 |
| [移动端导航](../web/src/layouts/AppPageLayout.vue) | 全屏页现由 `MyAppShell` 接收延迟挂载的搜索框与标签栏。内容区和顶部渐变跟随 `--my-header-extra`，没有中间内容时不留空行。应用直接使用框架的 `MyHeaderPortal` 和 `useAppHeader`。刷新译文由布局传给 `MyAppShell`。 |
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

### 业务卡片、工具栏与页面布局

以下记录基于 0.2.2。下表统计相对 `6e87404` 新增的 Vue 模板调用位置，列表中的一处模板可以渲染多张卡片。

| 接入范围 | 框架与业务分工 |
| --- | --- |
| 38 处 `MyCard`、112 处 `MyPanel` | [功能授权卡](../web/src/components/FeatureGateCard.vue)和[商店应用卡](../web/src/pages/AppStorePage.vue)用插槽分离内容与操作。功能状态使用 `MyBadge`。设置页、运维、磁盘、共享等按分区组织卡片。简单面板用 `as`、`sub` 保留原生表单、链接、按钮和折叠详情的行为。 |
| 21 处 `MyCapsule`、3 处 `MySegmented` | 门户、文件、应用、快传等共用工具栏胶囊。Docker 拉取仍为可按 Enter 提交的表单。Docker、共享、运维保留各自切换视图后的加载逻辑。文件列表与网格使用带名称、按下状态的图标按钮。 |
| [应用页](../web/src/layouts/AppPageLayout.vue)与[系统设置](../web/src/layouts/SystemLayout.vue) | `MyAppShell` 提供全屏顶栏、搜索和操作挂载点。原有窗口保留 `MyNavbar` 和窗口控制。系统设置用 `MySplitLayout` 和 `MyResponsiveNav`，桌面常驻侧栏，窄屏使用抽屉。 |
| [Agent Hub 与快传共用布局](../web/src/components/AppWorkspace.vue)、[文件管理](../web/src/pages/FilesPage.vue) | `MySplitLayout` 和 `MySidebar` 负责桌面分栏，`MyDrawer` 负责窄屏导航。桌面折叠后保留 60px 图标栏。Agent Hub 和快传在 48rem 以下切换为抽屉。文件管理在 64rem 以下将常用位置与收藏夹收入抽屉。 |

仍使用框架样式类的场景包括分栏根节点与空状态的面板材质、提及编辑器的原生定位锚点、主题图标的动态选中样式。保留这些节点可以避免增加容器或改变 DOM 引用。

## 0.2.3 已回补并接入

| 场景 | 框架能力与业务用法 |
| --- | --- |
| [门户](../web/src/pages/PortalHomePage.vue)系统操作与全部应用 | `MyCapsule` 支持分组名称，浅色模式下胶囊内的幽灵按钮不再各自绘制轮廓和阴影。悬停反馈和键盘焦点环保留。 |
| 门户、[全部应用](../web/src/pages/AllAppsPage.vue)与商店来源筛选 | 新增 `MyChipGroup`，支持横向滚动和 `--my-chip-gap`。组内使用内侧描边，消除滚动区域裁剪外阴影形成的矩形边缘。`MyChip` 提供 `aria-pressed`。 |
| 桌面与 Dock 管理、[商店详情](../web/src/pages/AppStorePage.vue) | `MyModal` 默认背景不透明度取主题浮层值和 0.86 中较大者。可设置 `--my-modal-opacity`，也可用 `:surface-opacity="0.94"` 单独指定。数值限制在 0 到 1，越大越实，只影响背景。这两处信息密集的弹窗均使用 0.94。系统要求减少透明效果时使用不透明背景。 |
| 应用外壳与分栏 | `MyAppShell` 处理动态视口、移动端内容伸缩、底部留白与刷新译文。`MySplitLayout` 的 `overflow` 和 `mainOverflow` 分别控制外层与主栏，系统设置保留吸顶导航。 |
| [快传与 Agent Hub](../web/src/components/AppWorkspace.vue) | `MySidebar` 接收原生属性、`collapsedWidth`、`drawerBelow` 和 `--my-sidebar-drawer-bg`。桌面折叠宽度 60px，48rem 以下使用抽屉。框架管理断点、主栏禁用、焦点限制与恢复。 |
| 业务卡片和[文件管理](../web/src/pages/FilesPage.vue) | `MyCard` 支持 `bodyClass` 和 `--my-card-body-gap`，页面用正文类继承卡片间距，移除对内部结构的全局选择器。文件视图用 `MySegmented` 的图标模式与无障碍名称，保留切换偏好和横向快捷位置。 |

## 0.2.4 框架回补和业务迁移

| 使用场景 | 接入说明 |
| --- | --- |
| [应用商店](../web/src/pages/AppStorePage.vue) | 分类栏使用 `MyChipGroup` 和 `MyChip`。通过组件的 `el` 读取“全部”和“更多”按钮的宽度，按空间将多出的分类收进 `MyMenu`。页面继续管理类别排序、计数和分页。 |
| [快传](../web/src/pages/AnydropPage.vue) | 日期和消息类型筛选改用带名称的 `MyChipGroup`，窄屏横向滚动。主题操作由 `MyMenu` 渲染，默认主题不能归档或删除。多选使用 `MyCheckbox` 和 `MyBadge`，窄屏全选及删除按钮保留读屏文案。 |
| [共享工作区](../web/src/components/AppWorkspace.vue) | `MySidebar` 关闭抽屉后移除投影，左侧与右侧规则一致。业务层不再需要覆盖阴影。 |
| 门户与设置 | `MyModal` 的关闭按钮对齐标题区右上角，`:show-close="false"` 只隐藏按钮，保存期间仍用 `closeDisabled` 阻止关闭。`MyChipGroup` 预留短阴影空间，选中态移除顶部白线。`MyRange` 两端预留 8px，避免拖动到端点时截断或触发横向滚动。 |

[框架 issue #1](https://github.com/KOPElan/mingyue-ui/issues/1) 涉及三个包的 ESM 类型声明。框架在生成声明后补全相对模块路径，并在发布前使用 NodeNext 和 Bundler 对 npm 压缩包执行严格类型检查。明月继续使用 Bundler。

## 0.2.5 应用窗口、Dock 与侧栏导航

| 入口 | 框架已回补 | 明月接入 |
| --- | --- | --- |
| [应用窗口](../web/src/components/AppWindowModal.vue) | `MyWindowModal` 新增 `labels`、`zIndex`、`minHeight`、`bottomInset`。窗口标题作为对话框名称，最小高度受可用空间限制。 | 移除按按钮顺序改写 DOM 的译文适配与遮罩样式覆盖。传入五个本地化标签和层级 30，保留 Dock 在上、文件目录继承、终端 Esc 及全部应用的遮罩关闭策略。 |
| [快捷 Dock](../web/src/components/PortalDock.vue) | `MyDock` 支持 `fit`、内联布局、受控显隐与菜单、按项拖拽、独立操作和溢出图标。内置 `MyMenu` 管理键盘和焦点。 | 移除重复的定制行、菜单与容量估算。以 `--my-dock-size`、`--my-dock-gap`、`--my-dock-padding`、`--my-dock-radius` 配置尺寸。触屏唤醒、480ms 隐藏、启动、排序持久化和失败回滚仍由门户管理。 |
| [侧栏导航](../web/src/components/AppSidebarNav.vue) | `MyNavList` 提供副标题、状态信息、徽标、紧凑及横向布局。`item-action` 与主按钮同级，`item-enter` 和 `item-leave` 覆盖鼠标及键盘焦点。 | 快传主题、Agent Hub 范围与项目、文件常用位置与收藏共用组件。删除独立行模板、绝对定位的副标题和 DOM 事件代理。从 0.3.0 起三页均使用窄屏抽屉。 |

系统设置在视口宽度小于 64rem 时，顶部显示当前栏目和返回门户入口。点击栏目打开左侧抽屉，八个入口与桌面共用同一份导航，横屏时可纵向滚动。选中栏目、按 Esc 或点击遮罩后收起抽屉并恢复焦点。商店详情页保持“商店设置”高亮。

本轮三个回补项均已接入。路由、未读来源、项目归档权限、拖拽移除判定与持久化留在业务层。文档站示例见 `#/window-header`、`#/dock` 和 `#/nav-list`。

## 0.3.0 接入

| 范围 | 行为和边界 |
| --- | --- |
| [系统导航](../web/src/layouts/SystemLayout.vue)与[应用工作区](../web/src/components/AppWorkspace.vue) | 设置页用 `MyResponsiveNav` 的外部触发按钮显示当前栏目。文件管理与设置页断点为 64rem，快传和 Agent Hub 为 48rem。抽屉传送到 body，打开时禁用背景交互。桌面图标栏复用 `MyNavList` 标题与 `MyTooltip`。 |
| [文件管理](../web/src/pages/FilesPage.vue)、磁盘、系统中心、运维与 Docker | 8 处 `MyDataTable` 在容器窄于 40rem 时切换为卡片。`MyToolbar` 组织磁盘工具和文件批量操作，后者按空间收纳命令，保留选中数和打包下载。Shift 跨行选择和隐藏项保留由原选择逻辑处理。 |
| 表单与输入 | 30 处提交使用 `MyForm`，登录、初始化、账户、门户和应用编辑使用字段校验。其他弹窗保留原生约束提示。ZIP 下载继续用原生 POST。密码显隐使用 `MyPasswordInput`，Docker 拉取与告警阈值使用 `MyInputGroup`，快传按日检索使用 `MyDatePicker`。 |
| 设置与加载 | 门户、应用权限、共享、通知和账户令牌使用 `MyList` 与 `MyListItem`。原有即时保存和显式提交方式不变。页面加载使用 `MyLoading`，本地商店使用 `MySkeleton`。 |

## 0.3.1 回补与接入

### 第五阶段审查

检查 54 个 Vue 文件中的导航、分栏、数据展示、输入和反馈。复用现有的 82 个框架组件，未新增明月专属组件。以下交互保留在业务层。

- 系统页用两个 `MyCapsule` 分别触发设置抽屉和返回桌面，中间区域透明且不拦截点击。常驻侧栏与抽屉共用路由和选中状态。文件、快传与 Agent Hub 的断点和侧栏内容仍由应用决定。
- 8 个文件输入涉及流式传输、粘贴附件、壁纸或备份导入，保留原文件处理链路。三个复选框分别依赖网格 Shift 选择、编辑态图标定位、架构数组绑定，沿用 Core 样式。批量 ZIP 继续原生 POST 下载。Agent Markdown 输出的静态表格沿用 Core。
- 路径建议依赖服务器权限与目录查询，图标搜索依赖应用源。当前业务适配器保留。若增加第二种跨网格区间选择场景，再评估提取稳定键选择逻辑。

### 第六、七阶段交付

| 框架能力 | 明月接入与验证 |
| --- | --- |
| `MyDataTable` 的 `responsive="list"` 与 `actionColumn` | 文件列表在容器宽度小于 40rem 时把首列作为标题，复选框与文件名相邻，操作靠右，元数据在下面换行。桌面固定表格列布局，长文件名省略并提供标题。其余 7 处保留布尔卡片模式。 |
| `MyToolbar` 的 `priority` 和 `#icon` | 文件批量移动与复制优先显示。按钮和菜单共用图标、名称与禁用状态，打包下载保留在尾部。 |
| `MyDatePicker` 的 `width` 与固有尺寸 | 快传检索移除临时包裹层，直接指定 13rem。检查 320px 下日期选择、清空和弹层边界。 |
| `MyForm` 的 `nativeValidation` | 23 处表单改用显式属性。计划任务等弹窗仍可用固定页脚提交，字段内联错误仍为其他表单的默认行为。 |
| `createMingYueLocale` 的响应式 locale | 入口传入读取当前语言的 getter。日历、默认按钮文案和数字格式随语言更新。业务显式指定的标签优先。 |

[发布流程](https://github.com/KOPElan/mingyue-ui/actions/runs/52285919963)发布的 0.3.1 三个包已通过公共 registry 全新安装验证。文档站交互示例见 `#/responsive-table`、`#/toolbar`、`#/date-picker` 和 `#/form`。

### 第八阶段视觉与交互验收

- 门户在 400px 以下将搜索与系统操作移到第二行。应用页在 380px 以下让出图标和分隔线的空间，优先显示标题。
- 运维、Docker 和共享使用同一套分段导航规则。父容器不足 24rem 时收紧间距并优先保留文字。运维趋势指标可换行，长命令行不撑宽列表。本地商店操作能换行，搜索可缩窄，保留添加按钮。
- 快传使用三种语言的单行短提示，悬停和辅助技术仍可获取完整说明。横屏空状态图标保持正方形。
- 第八阶段验证的分段导航和紧凑标题区已在第十阶段回补到框架。

复测覆盖门户、11 个应用页和 9 个系统页面。使用 320×640、390×844、572×746、839×900、1366×850 和 667×375 六种视口检查明暗主题，关注整页横向滚动和嵌套模糊。在独立开发实例中使用模拟文件、Agent、Docker 与本地商店数据检查布局。实际部署、发布商店和文件写入不在这次视觉验收范围内。

## 0.3.2 迁移收尾与框架回补

### 第九阶段

- 删除未接入路由的里程碑占位页及标题栏组件与组合函数的转发层。应用直接导入 `MyHeaderPortal` 和 `useAppHeader`。
- 页面底色和正文使用 Core 主题变量。命令、日志、编辑器和终端用 `app-code-surface` 配合 `keep-light-text` 维持固定深底。移除依赖颜色字面值的选择器。
- 审批操作与 Dock 移除操作使用 `MyButton`。下载与导出保留原生链接，使用 `my-btn` 和 `data-variant`、`data-size`。
- 明月继续管理审批决策、系统设置、Dock 排序、文件传输和图片预览数据。主题色与壁纸选择保留专门的色板和图片缩略图。

### 第十阶段

| 组件和文档路径 | 使用方式 |
| --- | --- |
| `MySegmented` · `#/segmented` | Docker、共享与运维开启 `responsive`。父容器小于 384px 时收起装饰图标并缩小间距，超长标签可滚动。仅图标模式保留图标。 |
| `MyAppShell` · `#/window-header` | 全屏页开启 `compactTitle`。标题栏小于 380px 时隐藏图标和分隔线。原有 `wrapCenter` 控制搜索栏换行。 |
| `MyRadioGroup` · `#/form-radio` | 门户语言、启动方式和主题使用 `variant="card"`。保留单选键盘行为，使用 `icon` 插槽展示主题图标。 |

[0.3.2 发布流水线](https://github.com/KOPElan/mingyue-ui/actions/runs/52298089593)提交的三个包均已通过审批。npm 正式包与联调包逐字节一致，已使用公共 registry 和锁文件执行 `npm ci` 验证。

回归时在门户设置修改标题和启动方式，用方向键切换主题并更改语言，确认草稿仍在，保存后刷新核对。分别在 320px 竖屏和 667px 横屏下切换应用标签，并在浅色主题检查命令和复制按钮的对比度。

### 第十一阶段 · 触屏、软键盘和安全区

- 应用标题栏、系统导航、弹窗和 Dock 沿用 Core 的安全区变量。普通滚动页面给 Dock 入口留出底部空间，快传等固定高度页面单独计算输入区高度。
- `useKeyboardViewport` 在输入控件聚焦时监听可见视口变化。软键盘遮挡页面时收起 Dock，约束弹窗和聊天区域。失焦、缩放或卸载后清理临时样式。
- 用键盘打开桌面应用和 Dock，检查关闭后的焦点。横屏检查快传输入框，竖屏检查新建应用的保存按钮。Chromium 模拟视口、安全区和触摸事件，实际输入法动画仍需在真机上复核。

### 第十二阶段 · 长目录、渲染与无障碍

- 文件列表和网格共用 `MyPagination`，超过 60 项才分页。接口仍返回整个目录。表头全选只操作本页，页脚全选作用于全部筛选结果。跨页 Shift 连选按路径定位，清除筛选后保留已选项。
- 用 1,000 个模拟压缩包在 390px 宽的 Chromium 中对照，首屏表格从 1,000 行降至 60 行。检查翻页后首项焦点、跨页选择、筛选回到首页和末页清空后回退。
- 桌面图标按需合成。浏览器支持相应媒体查询时，减少动态效果会禁用图标弹跳，降低透明度会关闭玻璃模糊并使用主题底色。Agent 提及编辑器提供读屏名称和禁用状态。
- 这两阶段沿用 0.3.2 的组件和主题变量，视口管理、Dock 避让和文件选择范围由明月负责。

### 应用顶栏搜索

文件管理器、全部应用、应用商店、快传、Agent Hub、运维中心和计划任务共用 [AppHeaderSearch](../web/src/components/AppHeaderSearch.vue)。它通过 `MyHeaderPortal` 将搜索入口放入操作区，将输入框放入中间区域。低于 `md` 断点时，点击图标展开并聚焦，点击外部收起并保留筛选。已有关键词时图标显示圆点。宽屏和桌面应用窗口常显搜索框。

在 320px 和 572px 下检查搜索、清空与收起，确认全部应用的排序按钮、商店的 `/` 快捷键和快传的筛选按钮仍然可用。门户定制栏的两个添加按钮均使用 `secondary` 样式。

## 0.3.3 维护更新

- [发布记录](https://github.com/KOPElan/mingyue-ui/actions/runs/52320961933)包含 `MyUpload` 的排队取消、在途请求等待，以及 `MyDatePicker` 的时间边界修复。
- 快传的日期筛选仍使用日期模式。文件管理器继续使用现有的上传接口和进度回调。

## 0.3.4 表单与正文排版

[发布记录](https://github.com/KOPElan/mingyue-ui/actions/runs/52438299835)涵盖 Core、Vue 和 AI 三个包。明月沿用默认布局密度。

### 日常样式约定

- 保留 Tailwind CSS v4 处理布局、间距和断点。[main.css](../web/src/assets/main.css) 通过 `@theme inline` 将 `text-fg`、`text-muted`、`text-info`、`text-success`、`text-warning`、`text-danger` 和 `size-icon-xs/sm/md` 映射到 MingYue UI 的主题变量。切换明暗主题时，弹窗和页面共用这些变量。
- Agent 和商店设置用 `MyBadge` 表示状态，用 `my-xs my-muted` 显示辅助说明。表单用 `MyFormField` 的 `control` 关联标签、必填标记和输入框。
- 门户卡片的指标配色与壁纸对比度、Agent 消息的段落间距与文件链接由明月维护。跨页面复用的控件行为和基础排版问题回补到 MingYue UI。

### 已接入的修复

- Agent 和商店设置中的 6 个路径字段均使用 `MyFormField` 配合 `v-bind="control"`。[PathInput](../web/src/components/PathInput.vue) 继续提供业务路径建议，`MyPathInput` 将标签、名称和提示关联到原生输入框。切换导入方式时，字段标签更新，已填写的路径保留。
- [AgentRichText](../web/src/components/AgentRichText.vue) 复用 `my-prose` 的列表标记和 `my-code-block` 的代码框。已移除 0.3.3 的列表与代码边框兼容样式。明月保留对话间距、文件跳转、提及和复制交互。

### 待回补 · 通知浮层的视口边界

`MyNotificationBell` 以触发按钮的右边缘定位。在 390px 宽的门户上，按钮右侧还有多项操作，导致部分通知被裁到屏幕左侧。明月暂时在窄屏将通知面板居中，保留安全区，并提高底色不透明度。建议组件库在打开和调整尺寸时按实际面板宽度限制左右偏移，优先跟随按钮，两侧至少保留 12px。组件库验证后可移除明月的居中规则。收件箱同步和目标跳转继续由明月负责。

### 待回补 · Dock 角标跟随图标

`MyDock` 0.3.4 将应用角标和「更多应用」计数放在图标旁，悬停和按压时只有图标移动。明月暂时让两者共用动画和缩放中心。建议组件库把角标和图标放入同一个动画容器，底部活动指示点和点击区域保持固定。用单个数字、`99+` 和「更多应用」计数验证后，可移除明月的兼容样式。

### 待评估 · 命令面板的异步搜索

明月的全局搜索需要同时展示本地快捷动作和服务端记录。`MyCommandPalette` 目前只按内部输入值过滤传入的条目，无法响应异步查询或显示不同来源的分组。明月使用 `MyModal`、`MyBadge`、`MyButton` 和现有搜索框、菜单样式组合面板。若其他项目也有这类需求，可为组件增加受控查询值、分组和加载反馈。权限、检索接口、记录定位及快捷动作继续由明月提供。

## 回归检查

在手机宽度下分别从门户和全屏应用打开铃铛，检查标题、未读数、全部已读和清空按钮都在视口内。点击 Anydrop 提醒后应进入对应主题并高亮消息。

在 `web` 目录执行以下命令。

```sh
npm run build
npm run ai:check
npm run test -- useKeyboardViewport.test SystemLayout.test AppSidebarNav.test AppWorkspace.test FeatureGateCard.test BusinessModals.test AppImagePreview.test AgentAssignMenu.test AgentMentionEditor.test AgentRichText.test AppDialog.test AppFormModal.test AppHeaderSearch.test PathInput.test SearchInput.test NotificationBell.test PortalDock.test theme.test liquidGlass.test i18n.test portal.test PortalSettingsPage.test AgentSettingsPage.test SettingsFields.test AgentApprovals.test AgentsPage.test AnydropPage.test FilesPage.test DockerPage.test DisksPage.test
```

在 Agent 设置中点击目录标签，检查路径框聚焦和目录建议。在商店设置中切换本地与 Git 导入，检查字段提示和必填校验。用两种主题查看 Agent 消息的列表编号和代码框，检查长行滚动与复制按钮。

在 Chromium 中切换明暗主题并调整玻璃参数。用 320px 宽度打开新建应用，检查正文滚动、保存按钮可见、必填校验和 Esc 关闭后的焦点恢复。在文件管理器检查搜索、上传和取消新建文件夹。商店每页 24 项时翻到第二页，请求偏移量应为 24，改成每页 12 项后偏移量应回到 0。

在 320px、390px 和桌面宽度下检查 Anydrop 和 Docker 的输入框，确保聚焦后只有一层焦点环，发送栏在 Dock 上方，键盘提交不会清掉下一次输入。

在文件列表中单选后按 Shift 跨行勾选，筛选后全选和取消全选不应改变隐藏项。在 320px 和 390px 下从批量操作菜单打开移动弹窗，按 Esc 后焦点应回到菜单按钮。用键盘从快传主题菜单打开编辑弹窗，重复同一检查。商店安装时先关闭预检，底层安装页应保留。检查 Agent 输入法选字不会触发提及确认或提交。

桌面端分别折叠 Agent Hub、快传和文件管理侧栏，再切换到手机宽度。三页均应能用 Esc 和遮罩关闭抽屉，焦点返回打开按钮。文件管理应能从抽屉访问收藏夹。恢复桌面宽度后仍为图标栏。检查两种主题下授权状态可读、卡片页脚操作可用，切换 Docker、共享和运维标签时选中状态与内容一致。

检查浅色模式下两组胶囊按钮与分类筛选，再切换到暗色模式对照。用 Tab 确认焦点可见。打开桌面与 Dock 管理，背景时钟和图标不应干扰列表阅读，窄屏下两个开关均应可操作。文件视图切换支持方向键、Home 和 End，刷新后保留所选视图。

商店分类较多时，在 320px 和桌面宽度间切换，确认“更多”菜单按空间增减，选择分类后回到第一页。快传用键盘打开主题菜单，编辑后退出应恢复焦点。逐条勾选、全选、取消时核对计数，确认窄屏工具栏不遮挡按钮。

从 Dock 打开文件管理，检查搜索和刷新、最大化与还原、全屏目录继承。按 Esc 先收起当前菜单，终端窗口不响应 Esc。定制模式下验证拖拽排序、拖出移除和保存失败回滚。320px 下使用“更多应用”，检查所有应用可达且页面无横向滚动。
