<template>
  <div
    class="relative flex flex-col min-h-0 flex-1 overflow-hidden"
    :class="
      inAppModal
        ? 'h-full'
        : 'h-[calc(100dvh-96px)] md:h-full'
    "
  >
    <!-- 顶部标题栏居中搜索框 + 右侧 AI Agent 设置按钮 -->
    <AppHeaderPortal position="center">
      <SearchInput
        v-if="featureEnabled"
        v-model="searchQuery"
        variant="glass"
        :placeholder="t('agents.searchTasks')"
        :clear-label="t('common.clear')"
        class="w-full max-w-md min-w-0"
        @keydown="onHeaderSearchKeydown"
      />
    </AppHeaderPortal>

    <AppHeaderPortal>
      <button
        type="button"
        class="btn-secondary btn-icon-sm shrink-0"
        :title="t('layout.navAgents')"
        :aria-label="t('layout.navAgents')"
        @click="router.push('/system/agents')"
      >
        <Settings2 class="w-4 h-4" />
      </button>
    </AppHeaderPortal>

    <!-- 移动端左侧导航抽屉遮罩（无 backdrop-filter，遵循零嵌套约束） -->
    <div
      v-if="mobileSidebarOpen"
      class="md:hidden fixed inset-0 z-20 bg-black/35"
      aria-hidden="true"
      @click="mobileSidebarOpen = false"
    />

    <!-- 初始加载态 -->
    <AppLoadingState v-if="!statusLoaded" fill />

    <!-- 未解锁门禁提示 -->
    <section
      v-else-if="!featureEnabled"
      class="app-panel rounded-2xl p-6 sm:p-8 max-w-2xl mx-auto my-auto text-center space-y-4 border border-violet-400/25"
    >
      <div class="w-14 h-14 rounded-2xl bg-violet-500/15 text-violet-400 ring-1 ring-violet-400/30 mx-auto flex items-center justify-center">
        <Bot class="w-7 h-7" />
      </div>
      <div class="space-y-1.5">
        <h2 class="text-lg font-semibold text-white">{{ t('agents.lockedTitle') }}</h2>
        <p class="text-sm text-zinc-300 leading-relaxed">{{ t('agents.lockedDesc') }}</p>
      </div>
      <div class="keep-light-text flex items-center justify-between gap-2 rounded-xl bg-[#0b0d14] border border-white/10 px-4 py-2.5 text-left">
        <code class="text-xs sm:text-sm font-mono text-sky-300 truncate">{{ enableCommand }}</code>
        <button
          type="button"
          class="btn-secondary btn-xs shrink-0"
          @click="copyText(enableCommand)"
        >
          <Copy class="w-3.5 h-3.5" />
          <span>{{ t('common.copy') }}</span>
        </button>
      </div>
      <div class="pt-1 flex justify-center gap-2">
        <button type="button" class="btn-secondary btn-sm" @click="loadAll()">
          <RefreshCw class="w-3.5 h-3.5" />
          <span>{{ t('common.refresh') }}</span>
        </button>
        <button type="button" class="btn-secondary btn-sm" @click="router.push('/system/agents')">
          <Settings2 class="w-3.5 h-3.5" />
          <span>{{ t('layout.navAgents') }}</span>
        </button>
      </div>
    </section>

    <!-- 已解锁一体化工作台：左侧导航轨道 + 右侧独立滚动主内容区 -->
    <div
      v-else
      class="app-panel rounded-2xl overflow-hidden flex flex-1 min-h-0 min-w-0 relative"
    >
      <!-- 左侧导航轨道 -->
      <aside
        class="app-sidebar-rail shrink-0 flex flex-col overflow-hidden border-r border-[var(--canvas-border)] transition-[width] duration-200 ease-out"
        :class="[
          mobileSidebarOpen
            ? 'flex absolute inset-y-0 left-0 z-30 shadow-2xl w-56 lg:w-64'
            : [
                'hidden md:flex',
                isSidebarCompact ? 'md:w-[60px]' : 'w-56 lg:w-64',
              ],
        ]"
      >
        <!-- 顶部折叠/展开控制条 -->
        <div
          class="border-b border-[var(--canvas-border)] shrink-0 flex items-center"
          :class="isSidebarCompact ? 'py-2 justify-center' : 'px-3.5 py-2 justify-between gap-2'"
        >
          <span v-if="!isSidebarCompact" class="text-[11px] font-semibold tracking-wide text-zinc-400 truncate">
            AI Agents
          </span>
          <button
            type="button"
            class="hidden md:inline-flex btn-ghost btn-icon-xs shrink-0"
            :title="isSidebarCompact ? t('common.expandSidebar') : t('common.collapseSidebar')"
            :aria-label="isSidebarCompact ? t('common.expandSidebar') : t('common.collapseSidebar')"
            @mouseenter="
              showSidebarHover($event, {
                label: t('common.expandSidebar'),
                icon: PanelLeftOpen,
                iconClass: 'text-zinc-300',
              })
            "
            @focus="
              showSidebarHover($event, {
                label: t('common.expandSidebar'),
                icon: PanelLeftOpen,
                iconClass: 'text-zinc-300',
              })
            "
            @mouseleave="hideSidebarHover"
            @blur="hideSidebarHover"
            @click="toggleSidebarCollapsed"
          >
            <PanelLeftOpen v-if="isSidebarCompact" class="w-3.5 h-3.5" />
            <PanelLeftClose v-else class="w-3.5 h-3.5" />
          </button>
        </div>

        <!-- 顶部主导航：概览 / 全部任务 -->
        <nav
          class="space-y-1 border-b border-[var(--canvas-border)] shrink-0"
          :class="isSidebarCompact ? 'p-2' : 'p-2.5'"
        >
          <button
            type="button"
            class="app-nav-item relative flex items-center rounded-xl text-[13px] cursor-pointer"
            :class="[
              activeView === 'overview' && !activeTaskDetail ? 'app-nav-item-active' : '',
              isSidebarCompact
                ? 'w-10 h-10 mx-auto p-0 justify-center transition-transform duration-150 hover:scale-110'
                : 'w-full justify-between gap-2 px-3 py-2',
            ]"
            @mouseenter="
              showSidebarHover($event, {
                label: t('agents.overview'),
                icon: LayoutDashboard,
                iconClass: 'text-violet-400',
                iconWrapClass: 'bg-violet-500/15',
                badge:
                  summary.waiting_approval_count > 0 || inboxCount > 0
                    ? summary.waiting_approval_count > 0
                      ? summary.waiting_approval_count
                      : inboxCount
                    : '',
                badgeClass:
                  summary.waiting_approval_count > 0
                    ? 'bg-amber-500/20 text-amber-400'
                    : 'bg-violet-500/18 text-violet-400',
              })
            "
            @focus="
              showSidebarHover($event, {
                label: t('agents.overview'),
                icon: LayoutDashboard,
                iconClass: 'text-violet-400',
                iconWrapClass: 'bg-violet-500/15',
                badge:
                  summary.waiting_approval_count > 0 || inboxCount > 0
                    ? summary.waiting_approval_count > 0
                      ? summary.waiting_approval_count
                      : inboxCount
                    : '',
                badgeClass:
                  summary.waiting_approval_count > 0
                    ? 'bg-amber-500/20 text-amber-400'
                    : 'bg-violet-500/18 text-violet-400',
              })
            "
            @mouseleave="hideSidebarHover"
            @blur="hideSidebarHover"
            @click="hideSidebarHover(); selectScope('overview', 0)"
          >
            <span class="inline-flex items-center gap-2.5 min-w-0">
              <LayoutDashboard class="w-4 h-4 text-violet-400 shrink-0" />
              <span v-if="!isSidebarCompact" class="truncate">{{ t('agents.overview') }}</span>
            </span>
            <span
              v-if="isSidebarCompact && (summary.waiting_approval_count > 0 || inboxCount > 0)"
              class="absolute top-1.5 right-1.5 w-2 h-2 rounded-full"
              :class="summary.waiting_approval_count > 0 ? 'bg-amber-400 animate-pulse' : 'bg-violet-400'"
            />
            <span
              v-else-if="!isSidebarCompact && (summary.waiting_approval_count > 0 || inboxCount > 0)"
              class="min-w-[24px] h-5 px-1.5 rounded-full inline-flex items-center justify-center text-[11px] font-mono font-medium tabular-nums shrink-0"
              :class="
                summary.waiting_approval_count > 0
                  ? 'bg-amber-500/20 text-amber-400'
                  : 'bg-violet-500/18 text-violet-400'
              "
            >
              {{ summary.waiting_approval_count > 0 ? summary.waiting_approval_count : inboxCount }}
            </span>
          </button>

          <button
            type="button"
            class="app-nav-item flex items-center rounded-xl text-[13px] cursor-pointer"
            :class="[
              activeView === 'all' && !activeTaskDetail ? 'app-nav-item-active' : '',
              isSidebarCompact
                ? 'w-10 h-10 mx-auto p-0 justify-center transition-transform duration-150 hover:scale-110'
                : 'w-full justify-between gap-2 px-3 py-2',
            ]"
            @mouseenter="
              showSidebarHover($event, {
                label: t('agents.allTasks'),
                icon: ListTodo,
                iconClass: 'text-sky-400',
                iconWrapClass: 'bg-sky-500/15',
              })
            "
            @focus="
              showSidebarHover($event, {
                label: t('agents.allTasks'),
                icon: ListTodo,
                iconClass: 'text-sky-400',
                iconWrapClass: 'bg-sky-500/15',
              })
            "
            @mouseleave="hideSidebarHover"
            @blur="hideSidebarHover"
            @click="hideSidebarHover(); selectScope('all', 0)"
          >
            <span class="inline-flex items-center gap-2.5 min-w-0">
              <ListTodo class="w-4 h-4 text-sky-400 shrink-0" />
              <span v-if="!isSidebarCompact" class="truncate">{{ t('agents.allTasks') }}</span>
            </span>
          </button>
        </nav>

        <!-- 项目工作区列表 -->
        <div
          class="flex-1 overflow-y-auto space-y-2 no-scrollbar"
          :class="isSidebarCompact ? 'p-2' : 'p-2.5'"
          @scroll="hideSidebarHover"
        >
          <div
            class="flex items-center pt-0.5"
            :class="isSidebarCompact ? 'justify-center' : 'justify-between px-1.5'"
          >
            <span v-if="!isSidebarCompact" class="text-[11px] font-medium text-zinc-400">
              {{ t('agents.projects') }}
            </span>
            <button
              type="button"
              class="btn-ghost btn-icon-xs"
              :title="t('agents.newProject')"
              :aria-label="t('agents.newProject')"
              @mouseenter="
                showSidebarHover($event, {
                  label: t('agents.newProject'),
                  icon: Plus,
                  iconClass: 'text-amber-400',
                  iconWrapClass: 'bg-amber-500/15',
                })
              "
              @focus="
                showSidebarHover($event, {
                  label: t('agents.newProject'),
                  icon: Plus,
                  iconClass: 'text-amber-400',
                  iconWrapClass: 'bg-amber-500/15',
                })
              "
              @mouseleave="hideSidebarHover"
              @blur="hideSidebarHover"
              @click="hideSidebarHover(); openProjectModal()"
            >
              <Plus class="w-3.5 h-3.5" />
            </button>
          </div>

          <div
            v-if="projects.length === 0 && !isSidebarCompact"
            class="app-subpanel rounded-xl p-3 text-xs text-zinc-400 leading-relaxed"
          >
            {{ t('agents.emptyProjects') }}
          </div>

          <div v-else-if="projects.length > 0" class="space-y-1">
            <div
              v-for="proj in activeProjects"
              :key="proj.id"
              class="app-nav-item group relative flex items-center rounded-xl text-sm cursor-pointer"
              :class="[
                activeView === 'project' && selectedProjectId === proj.id && !activeTaskDetail ? 'app-nav-item-active' : '',
                isSidebarCompact
                  ? 'w-10 h-10 mx-auto p-0 justify-center transition-transform duration-150 hover:scale-110'
                  : 'justify-between gap-1.5 px-2 py-2',
              ]"
              @mouseenter="
                showSidebarHover($event, {
                  label: proj.name,
                  subtitle: proj.work_dir,
                  icon: FolderGit2,
                  iconClass: 'text-amber-400',
                  iconWrapClass: 'bg-amber-500/15',
                  badge: proj.open_task_count,
                })
              "
              @mouseleave="hideSidebarHover"
              @click="hideSidebarHover(); selectScope('project', proj.id)"
            >
              <div
                class="flex items-center min-w-0"
                :class="isSidebarCompact ? 'justify-center' : 'gap-2.5 flex-1'"
              >
                <div class="w-7 h-7 rounded-lg bg-amber-500/12 text-amber-400 flex items-center justify-center shrink-0">
                  <FolderGit2 class="w-3.5 h-3.5" />
                </div>
                <div v-if="!isSidebarCompact" class="min-w-0 flex-1">
                  <div class="text-[13px] font-medium truncate">{{ proj.name }}</div>
                  <div class="text-[10px] font-mono text-zinc-500 truncate" :title="proj.work_dir">
                    {{ proj.work_dir }}
                  </div>
                </div>
              </div>

              <span
                v-if="isSidebarCompact && proj.running_task_count > 0"
                class="absolute top-1.5 right-1.5 w-2 h-2 rounded-full bg-violet-400 animate-pulse"
              />

              <div v-if="!isSidebarCompact" class="flex items-center gap-0.5 shrink-0">
                <span
                  v-if="proj.running_task_count > 0"
                  class="w-2 h-2 rounded-full bg-violet-400 animate-pulse mr-0.5"
                  :title="t('agents.statusRunning')"
                />
                <span class="text-[11px] font-mono text-zinc-400 px-1 group-hover:hidden">
                  {{ proj.open_task_count }}
                </span>
                <button
                  type="button"
                  class="btn-ghost btn-icon-xs hidden group-hover:inline-flex hover:!text-amber-400"
                  :title="t('agents.archiveProject')"
                  @click.stop="toggleArchiveProject(proj, true)"
                >
                  <Archive class="w-3 h-3" />
                </button>
                <button
                  type="button"
                  class="btn-ghost btn-icon-xs hidden group-hover:inline-flex"
                  :title="t('common.edit')"
                  @click.stop="openProjectModal(proj)"
                >
                  <Pencil class="w-3 h-3" />
                </button>
                <button
                  type="button"
                  class="btn-ghost btn-icon-xs hidden group-hover:inline-flex hover:!bg-rose-500/18 hover:!text-rose-400"
                  :title="t('common.delete')"
                  @click.stop="confirmDeleteProject(proj)"
                >
                  <Trash2 class="w-3 h-3" />
                </button>
              </div>
            </div>

            <!-- 已归档项目折叠区 -->
            <div v-if="archivedProjects.length > 0" class="pt-2 mt-2 border-t border-[var(--canvas-border)] space-y-1">
              <button
                type="button"
                class="app-nav-item flex items-center rounded-xl text-[11px] cursor-pointer"
                :class="
                  isSidebarCompact
                    ? 'w-10 h-10 mx-auto p-0 justify-center transition-transform duration-150 hover:scale-110'
                    : 'w-full justify-between px-2 py-1.5'
                "
                @mouseenter="
                  showSidebarHover($event, {
                    label: t('agents.archivedProjects', { count: archivedProjects.length }),
                    icon: Archive,
                    iconClass: 'text-zinc-300',
                  })
                "
                @focus="
                  showSidebarHover($event, {
                    label: t('agents.archivedProjects', { count: archivedProjects.length }),
                    icon: Archive,
                    iconClass: 'text-zinc-300',
                  })
                "
                @mouseleave="hideSidebarHover"
                @blur="hideSidebarHover"
                @click="showArchivedProjects = !showArchivedProjects"
              >
                <span class="inline-flex items-center gap-1.5">
                  <Archive class="w-3 h-3 text-zinc-500" />
                  <span v-if="!isSidebarCompact">{{ t('agents.archivedProjects', { count: archivedProjects.length }) }}</span>
                </span>
                <ChevronDown
                  v-if="!isSidebarCompact"
                  class="w-3.5 h-3.5 transition-transform"
                  :class="showArchivedProjects ? 'rotate-180' : ''"
                />
              </button>

              <template v-if="showArchivedProjects">
                <div
                  v-for="proj in archivedProjects"
                  :key="proj.id"
                  class="app-nav-item group flex items-center rounded-xl text-sm cursor-pointer opacity-75 hover:opacity-100"
                  :class="[
                    activeView === 'project' && selectedProjectId === proj.id && !activeTaskDetail ? 'app-nav-item-active' : '',
                    isSidebarCompact
                      ? 'w-10 h-10 mx-auto p-0 justify-center transition-transform duration-150 hover:scale-110'
                      : 'justify-between gap-1.5 px-2 py-2',
                  ]"
                  @mouseenter="
                    showSidebarHover($event, {
                      label: proj.name,
                      subtitle: proj.work_dir,
                      icon: FolderGit2,
                      iconClass: 'text-zinc-400',
                    })
                  "
                  @mouseleave="hideSidebarHover"
                  @click="hideSidebarHover(); selectScope('project', proj.id)"
                >
                  <div
                    class="flex items-center min-w-0"
                    :class="isSidebarCompact ? 'justify-center' : 'gap-2.5 flex-1'"
                  >
                    <div class="w-7 h-7 rounded-lg bg-zinc-500/10 text-zinc-400 flex items-center justify-center shrink-0">
                      <FolderGit2 class="w-3.5 h-3.5" />
                    </div>
                    <div v-if="!isSidebarCompact" class="min-w-0 flex-1">
                      <div class="text-[13px] font-medium truncate">{{ proj.name }}</div>
                      <div class="text-[10px] font-mono text-zinc-500 truncate" :title="proj.work_dir">
                        {{ proj.work_dir }}
                      </div>
                    </div>
                  </div>

                  <div v-if="!isSidebarCompact" class="flex items-center gap-0.5 shrink-0">
                    <button
                      type="button"
                      class="btn-ghost btn-icon-xs hidden group-hover:inline-flex hover:!text-emerald-400"
                      :title="t('agents.unarchiveProject')"
                      @click.stop="toggleArchiveProject(proj, false)"
                    >
                      <ArchiveRestore class="w-3 h-3" />
                    </button>
                    <button
                      type="button"
                      class="btn-ghost btn-icon-xs hidden group-hover:inline-flex"
                      :title="t('common.edit')"
                      @click.stop="openProjectModal(proj)"
                    >
                      <Pencil class="w-3 h-3" />
                    </button>
                    <button
                      type="button"
                      class="btn-ghost btn-icon-xs hidden group-hover:inline-flex hover:!bg-rose-500/18 hover:!text-rose-400"
                      :title="t('common.delete')"
                      @click.stop="confirmDeleteProject(proj)"
                    >
                      <Trash2 class="w-3 h-3" />
                    </button>
                  </div>
                </div>
              </template>
            </div>
          </div>
        </div>

        <!-- 侧栏底部 Agent 状态摘要 -->
        <div
          class="border-t border-[var(--canvas-border)] text-[11px] text-zinc-400 flex items-center shrink-0"
          :class="isSidebarCompact ? 'py-2 justify-center' : 'px-3 py-2 justify-between'"
        >
          <span v-if="!isSidebarCompact" class="inline-flex items-center gap-1.5 truncate">
            <span
              class="w-1.5 h-1.5 rounded-full shrink-0"
              :class="enabledProfiles.length > 0 ? 'bg-emerald-400' : 'bg-zinc-500'"
            />
            <span class="truncate">{{ enabledProfiles.length }} {{ t('agents.activeAgents') }}</span>
          </span>
          <button
            type="button"
            class="btn-ghost btn-icon-xs relative shrink-0"
            :class="agentStatusPopoverOpen ? 'bg-white/12 text-white' : ''"
            :title="t('agents.engineStatusTitle')"
            @mouseenter="
              !agentStatusPopoverOpen &&
                showSidebarHover($event, {
                  label: t('agents.engineStatusTitle'),
                  subtitle: `${enabledProfiles.length} ${t('agents.activeAgents')}`,
                  icon: Info,
                  iconClass: 'text-zinc-300',
                })
            "
            @focus="
              !agentStatusPopoverOpen &&
                showSidebarHover($event, {
                  label: t('agents.engineStatusTitle'),
                  subtitle: `${enabledProfiles.length} ${t('agents.activeAgents')}`,
                  icon: Info,
                  iconClass: 'text-zinc-300',
                })
            "
            @mouseleave="hideSidebarHover"
            @blur="hideSidebarHover"
            @click.stop="hideSidebarHover(); toggleAgentStatusPopover($event)"
          >
            <Info class="w-3.5 h-3.5" />
            <span
              v-if="isSidebarCompact"
              class="absolute top-1 right-1 w-1.5 h-1.5 rounded-full"
              :class="enabledProfiles.length > 0 ? 'bg-emerald-400' : 'bg-zinc-500'"
            />
          </button>
        </div>
      </aside>

      <!-- 右侧主内容区：独立 relative 容器挂载右侧收起后的悬浮操作胶囊 -->
      <div class="flex-1 min-w-0 flex flex-col min-h-0 relative overflow-hidden">
        <!-- PR 顶部操作胶囊：统一悬浮定位，收起摘要时常驻，展开摘要时随滚动淡出 -->
        <div
          v-if="activeTaskDetail"
          v-liquid-glass
          class="liquid-glass liquid-pill liquid-glass-popover absolute top-5 right-5 sm:right-6 z-30 h-[36px] px-1 inline-flex items-center gap-0.5 transition-[opacity,transform] duration-150"
          :class="
            prSidebarCollapsed || !taskPaneScrolled
              ? 'opacity-100 translate-y-0 pointer-events-auto'
              : 'opacity-0 -translate-y-1 pointer-events-none'
          "
          :aria-hidden="!prSidebarCollapsed && taskPaneScrolled"
        >
          <button
            type="button"
            class="btn-ghost btn-icon-sm shrink-0"
            title="摘要"
            aria-label="摘要"
            @click="prSidebarCollapsed = !prSidebarCollapsed"
          >
            <LayoutList
              class="w-4 h-4"
              :class="prSidebarCollapsed ? 'text-sky-400' : 'ui-accent-text'"
            />
          </button>
          <div class="h-4 w-px bg-[var(--canvas-border)] mx-0.5 shrink-0" />
          <button
            type="button"
            class="btn-ghost btn-icon-sm shrink-0"
            :title="t('agents.viewDiff')"
            :aria-label="t('agents.viewDiff')"
            @click="openDiffModal(activeTaskDetail.task.id)"
          >
            <FileDiff class="w-4 h-4 text-emerald-400" />
          </button>
          <button
            v-if="activeTaskDetail.task.work_dir"
            type="button"
            class="btn-ghost btn-icon-sm shrink-0"
            :title="t('agents.openProjectDir')"
            :aria-label="t('agents.openProjectDir')"
            @click="openProjectInFiles(activeTaskDetail.task.work_dir)"
          >
            <FolderOpen class="w-4 h-4 text-amber-400" />
          </button>
          <button
            v-if="isTaskBusy(activeTaskDetail.task.status)"
            type="button"
            class="btn-ghost btn-icon-sm shrink-0 hover:!bg-rose-500/18 hover:!text-rose-400"
            :title="t('agents.stopRun')"
            :aria-label="t('agents.stopRun')"
            @click="cancelActiveRun(activeTaskDetail.task.id)"
          >
            <Square class="w-4 h-4 text-rose-400" />
          </button>
          <button
            v-if="activeTaskDetail.task.status !== 'closed'"
            type="button"
            class="btn-ghost btn-icon-sm shrink-0"
            :title="t('agents.closeTask')"
            :aria-label="t('agents.closeTask')"
            @click="toggleCloseTask(activeTaskDetail.task, 'closed')"
          >
            <CheckCircle2 class="w-4 h-4 text-emerald-400" />
          </button>
          <button
            v-else
            type="button"
            class="btn-ghost btn-icon-sm shrink-0"
            :title="t('agents.reopenTask')"
            :aria-label="t('agents.reopenTask')"
            @click="toggleCloseTask(activeTaskDetail.task, 'open')"
          >
            <RotateCcw class="w-4 h-4" />
          </button>
          <button
            type="button"
            class="btn-ghost btn-icon-sm shrink-0 hover:!bg-rose-500/18 hover:!text-rose-400"
            :title="t('common.delete')"
            :aria-label="t('common.delete')"
            @click="confirmDeleteTask(activeTaskDetail.task)"
          >
            <Trash2 class="w-4 h-4" />
          </button>
        </div>

        <section
          ref="taskPaneRef"
          class="flex-1 min-h-0 overflow-y-auto min-w-0"
          style="scrollbar-gutter: stable"
          @scroll="handleTaskPaneScroll"
        >
          <!-- ================= MODE A: 任务详情（GitHub PR 风格） ================= -->
          <template v-if="activeTaskDetail">
            <!-- PR Hero Header -->
            <header
              class="px-5 sm:px-6 pt-5 pb-1 space-y-3"
            >
              <!-- 面包屑（右侧预留统一悬浮操作胶囊空间） -->
              <div class="flex flex-wrap items-center justify-between gap-2.5 min-h-[36px] pr-48 sm:pr-56">
                <div class="flex items-center gap-1.5 text-xs text-zinc-400 min-w-0">
                  <button
                    type="button"
                    class="md:hidden btn-ghost btn-icon-sm shrink-0"
                    @click="mobileSidebarOpen = !mobileSidebarOpen"
                  >
                    <Menu class="w-4 h-4" />
                  </button>
                  <button
                    type="button"
                    class="btn-ghost btn-icon-sm shrink-0"
                    :title="t('common.back')"
                    :aria-label="t('common.back')"
                    @click="closeTaskDetail()"
                  >
                    <ArrowLeft class="w-4 h-4" />
                  </button>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1.5 hover:text-sky-400 transition-colors cursor-pointer truncate"
                    @click="openProjectFromTask(activeTaskDetail.task.project_id)"
                  >
                    <FolderGit2 class="w-3.5 h-3.5 text-amber-400 shrink-0" />
                    <span class="truncate font-medium">{{ activeTaskDetail.task.project_name }}</span>
                  </button>
                  <span class="text-zinc-500">/</span>
                  <span class="font-mono text-zinc-400 shrink-0">#{{ activeTaskDetail.task.seq_no }}</span>
                </div>
              </div>

              <!-- PR 大标题 -->
              <div class="flex flex-wrap items-baseline gap-2.5">
                <h1 class="text-lg sm:text-xl font-semibold text-white leading-snug break-words">
                  {{ activeTaskDetail.task.title }}
                </h1>
                <span class="text-base sm:text-lg font-mono text-zinc-500 font-normal">
                  #{{ activeTaskDetail.task.seq_no }}
                </span>
              </div>

              <!-- PR 状态胶囊 + 汇总元信息 -->
              <div class="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-xs text-zinc-400">
                <span
                  class="px-2.5 py-1 rounded-full text-xs font-medium inline-flex items-center gap-1.5"
                  :class="statusBadgeClass(activeTaskDetail.task.status)"
                >
                  <ShieldAlert v-if="activeTaskDetail.task.status === 'waiting_approval'" class="w-3.5 h-3.5" />
                  <Loader2 v-else-if="activeTaskDetail.task.status === 'running'" class="w-3.5 h-3.5 animate-spin" />
                  <CheckCircle2 v-else-if="activeTaskDetail.task.status === 'closed'" class="w-3.5 h-3.5" />
                  <GitPullRequest v-else class="w-3.5 h-3.5" />
                  <span>{{ statusLabel(activeTaskDetail.task.status) }}</span>
                </span>
                <span>{{ formatTime(activeTaskDetail.task.created_at) }}</span>
                <span>· {{ activeTaskDetail.entries.length + 1 }} 条对话</span>
                <span>
                  · {{ activeTaskDetail.task.approval_mode === 'unattended' ? t('agents.modeUnattended') : t('agents.modeApproval') }}
                </span>
              </div>
            </header>

            <!-- PR 双栏主体：左侧时间线 + 右侧粘性属性栏（支持收起） -->
            <div
              class="grid gap-6 px-5 sm:px-6 pt-3 pb-6 items-start"
              :class="
                prSidebarCollapsed
                  ? 'grid-cols-1'
                  : 'grid-cols-1 xl:grid-cols-[minmax(0,1fr)_248px]'
              "
            >
              <!-- 左侧对话时间线（含纵向连接轴线） -->
              <div class="relative sm:pl-10 space-y-4 min-w-0">
                <div
                  class="hidden sm:block absolute left-[15px] top-4 bottom-8 w-px bg-[var(--canvas-border)]"
                  aria-hidden="true"
                />

                <!-- #1 原始需求 -->
                <div class="relative">
                  <div class="hidden sm:flex absolute -left-10 top-1.5 w-8 h-8 rounded-full bg-[var(--canvas-bg)] z-10">
                    <div class="w-full h-full rounded-full bg-sky-500/15 border border-sky-400/30 text-sky-400 flex items-center justify-center">
                      <User class="w-4 h-4" />
                    </div>
                  </div>
                  <article class="app-subpanel rounded-2xl overflow-hidden">
                    <div class="px-4 py-2.5 bg-[var(--canvas-surface)] border-b border-[var(--canvas-border)] flex flex-wrap items-center justify-between gap-2 text-xs">
                      <div class="flex items-center gap-2 min-w-0">
                        <span class="font-semibold text-white">#1 · @{{ currentUserNickname }}</span>
                        <span class="px-1.5 py-0.5 rounded bg-zinc-500/12 text-[10px] text-zinc-400 shrink-0">
                          原始需求
                        </span>
                        <span class="text-zinc-400">{{ formatTime(activeTaskDetail.task.created_at) }}</span>
                      </div>
                      <div class="flex items-center gap-1.5 shrink-0">
                        <button
                          v-if="canAssignFloor1"
                          type="button"
                          class="btn-soft btn-xs"
                          :disabled="dispatchingLatest"
                          @click.stop="toggleAssignMenu($event)"
                        >
                          <Bot class="w-3 h-3" />
                          <span>{{ t('agents.assignAgent') }}</span>
                          <ChevronDown class="w-3 h-3 opacity-80" />
                        </button>
                        <button
                          v-if="!editingTaskBody"
                          type="button"
                          class="btn-ghost btn-xs"
                          @click="startEditTaskBody"
                        >
                          <Pencil class="w-3 h-3" />
                          <span>{{ t('common.edit') }}</span>
                        </button>
                      </div>
                    </div>

                    <div class="p-4 sm:p-5 space-y-3">
                      <!-- 1 楼编辑态 -->
                      <form v-if="editingTaskBody" class="space-y-3" @submit.prevent="saveTaskBodyEdit">
                        <input
                          v-model="editTaskForm.title"
                          type="text"
                          required
                          class="ui-input w-full text-sm font-medium"
                          :placeholder="t('agents.taskTitle')"
                        />
                        <AgentMentionEditor
                          v-model="editTaskForm.body"
                          :profiles="profiles"
                          :attachments="editTaskAttachments"
                          :uploading="uploadingEditAtts"
                          placeholder="继续补充需求细节与验收标准..."
                          @upload-files="uploadFilesTo($event, editTaskAttachments, (v) => (uploadingEditAtts = v))"
                          @remove-attachment="removeAttachmentFrom(editTaskAttachments, $event)"
                        />
                        <div class="flex flex-wrap items-center justify-between gap-2">
                          <select v-model="editTaskForm.approval_mode" class="ui-input ui-input-sm !w-auto !text-xs">
                            <option value="approval">{{ t('agents.modeApproval') }}</option>
                            <option value="unattended">{{ t('agents.modeUnattended') }}</option>
                          </select>
                          <div class="flex items-center gap-2">
                            <button type="button" class="btn-ghost btn-xs" @click="editingTaskBody = false">
                              {{ t('common.cancel') }}
                            </button>
                            <button type="submit" class="btn-primary btn-xs" :disabled="savingTaskEdit">
                              {{ savingTaskEdit ? t('common.saving') : t('common.save') }}
                            </button>
                          </div>
                        </div>
                      </form>

                      <!-- 1 楼只读展示态 -->
                      <template v-else>
                        <div class="text-sm text-zinc-100">
                          <AgentRichText
                            :text="activeTaskDetail.task.body || activeTaskDetail.task.title"
                            :profiles="profiles"
                            :work-dir="activeTaskDetail.task.work_dir"
                            @open-file="openWorkspaceFile"
                          />
                        </div>

                        <div v-if="attachmentsForFloor(0).length > 0" class="flex flex-wrap gap-2.5 pt-1">
                          <template v-for="att in attachmentsForFloor(0)" :key="att.id">
                            <button
                              v-if="att.is_image"
                              type="button"
                              class="group relative rounded-xl overflow-hidden border border-[var(--canvas-border)] bg-black/40 hover:border-violet-400/50 transition-colors cursor-pointer"
                              @click="lightboxImage = att"
                            >
                              <img
                                :src="att.url"
                                :alt="att.filename"
                                class="h-28 max-w-[220px] object-cover group-hover:scale-[1.02] transition-transform"
                              />
                              <div class="keep-light-text px-2 py-1 text-[10px] text-zinc-200 truncate max-w-[220px] bg-black/65 text-left">
                                {{ att.filename }}
                              </div>
                            </button>
                            <a
                              v-else
                              :href="att.url"
                              target="_blank"
                              class="app-panel inline-flex items-center gap-2 rounded-xl hover:border-sky-400/40 px-3 py-2 text-xs text-zinc-200 transition-colors"
                            >
                              <Paperclip class="w-3.5 h-3.5 text-sky-400 shrink-0" />
                              <span class="truncate max-w-[220px]">{{ att.filename }}</span>
                              <span class="text-[10px] font-mono text-zinc-500">{{ formatSize(att.size_bytes) }}</span>
                            </a>
                          </template>
                        </div>
                      </template>
                    </div>
                  </article>
                </div>

                <!-- #2..N 楼层时间线 -->
                <div
                  v-for="(entry, idx) in activeTaskDetail.entries"
                  :key="entry.id"
                  class="relative"
                >
                  <div class="hidden sm:flex absolute -left-10 top-1.5 w-8 h-8 rounded-full bg-[var(--canvas-bg)] z-10">
                    <div
                      class="w-full h-full rounded-full border flex items-center justify-center"
                      :class="
                        entry.run_status === 'waiting_approval'
                          ? 'bg-amber-500/15 border-amber-400/40 text-amber-400'
                          : entry.kind === 'agent_reply'
                            ? 'bg-violet-500/15 border-violet-400/35 text-violet-400'
                            : 'bg-sky-500/15 border-sky-400/30 text-sky-400'
                      "
                    >
                      <ShieldAlert v-if="entry.run_status === 'waiting_approval'" class="w-4 h-4" />
                      <Bot v-else-if="entry.kind === 'agent_reply'" class="w-4 h-4" />
                      <MessageSquare v-else class="w-3.5 h-3.5" />
                    </div>
                  </div>

                  <article
                    class="app-subpanel rounded-2xl overflow-hidden border"
                    :class="entryCardBorderClass(entry)"
                  >
                    <div class="px-4 py-2.5 bg-[var(--canvas-surface)] border-b border-[var(--canvas-border)] flex flex-wrap items-center justify-between gap-2 text-xs">
                      <div class="flex flex-wrap items-center gap-2 min-w-0">
                        <span
                          class="font-semibold"
                          :class="entry.kind === 'agent_reply' ? 'text-violet-400' : 'text-sky-400'"
                        >
                          #{{ idx + 2 }} ·
                          {{
                            entry.kind === 'agent_reply'
                              ? profileDisplayName(entry.author, parseSummary(entry).profile_name)
                              : userCommentAuthorLabel(entry.author)
                          }}
                        </span>
                        <span
                          v-if="entry.kind === 'agent_reply' && parseSummary(entry).model"
                          class="px-1.5 py-0.5 rounded bg-zinc-500/12 text-[10px] font-mono text-zinc-300"
                        >
                          {{ parseSummary(entry).model }}
                        </span>
                        <span
                          v-if="entry.kind === 'agent_reply' && parseSummary(entry).reasoning_effort"
                          class="px-1.5 py-0.5 rounded bg-zinc-500/12 text-[10px] font-mono text-zinc-400"
                        >
                          {{ parseSummary(entry).reasoning_effort }}
                        </span>
                        <span
                          v-if="entry.kind === 'agent_reply' && entry.run_status"
                          class="px-2 py-0.5 rounded-full text-[10px] font-medium"
                          :class="runStatusBadgeClass(entry.run_status)"
                        >
                          {{ runStatusLabel(entry.run_status) }}
                        </span>
                        <span v-if="parseSummary(entry).duration_ms" class="text-[11px] font-mono text-zinc-500">
                          {{ formatDuration(parseSummary(entry).duration_ms) }}
                        </span>
                      </div>

                      <div class="flex items-center gap-2 text-zinc-400 shrink-0">
                        <button
                          v-if="canAssignEntry(entry, idx)"
                          type="button"
                          class="btn-soft btn-xs"
                          :disabled="dispatchingLatest"
                          @click.stop="toggleAssignMenu($event)"
                        >
                          <Bot class="w-3 h-3" />
                          <span>{{ t('agents.assignAgent') }}</span>
                          <ChevronDown class="w-3 h-3 opacity-80" />
                        </button>
                        <button
                          v-if="entry.kind === 'agent_reply' && entry.content && !isEntryRunning(entry)"
                          type="button"
                          class="btn-ghost btn-icon-xs"
                          :title="t('common.copy')"
                          @click="copyText(entry.content)"
                        >
                          <Copy class="w-3 h-3" />
                        </button>
                        <button
                          v-if="entry.kind === 'agent_reply' && entry.log_path"
                          type="button"
                          class="text-[11px] text-zinc-400 hover:text-white underline-offset-2 hover:underline cursor-pointer"
                          @click="openEntryLogModal(entry.id)"
                        >
                          {{ t('agents.viewLog') }}
                        </button>
                        <span class="text-[11px] text-zinc-500">{{ formatTime(entry.created_at) }}</span>
                      </div>
                    </div>

                    <div class="p-4 sm:p-5 space-y-3">
                      <!-- 实时运行中的流式内容与审批卡片 -->
                      <template v-if="entry.kind === 'agent_reply' && isEntryRunning(entry)">
                        <div
                          v-for="appr in pendingApprovalsForEntry(entry.id)"
                          :key="appr.approval_id"
                          class="rounded-xl bg-amber-500/10 border border-amber-400/40 p-3.5 space-y-2.5"
                        >
                          <div class="flex items-center gap-2 text-xs font-semibold text-amber-400">
                            <ShieldAlert class="w-4 h-4 shrink-0" />
                            <span>{{ t('agents.approvalRequired') }} · {{ appr.title }}</span>
                          </div>
                          <div
                            v-if="appr.command"
                            class="keep-light-text rounded-lg bg-[#0b0e16] border border-white/10 px-3 py-2 font-mono text-xs text-amber-200 overflow-x-auto"
                          >
                            {{ appr.command }}
                          </div>
                          <div v-if="appr.cwd" class="text-[11px] font-mono text-zinc-400">
                            cwd: {{ appr.cwd }}
                          </div>
                          <pre
                            v-if="appr.diff"
                            class="keep-light-text rounded-lg bg-[#0b0e16] border border-white/10 p-2.5 text-[11px] font-mono text-zinc-200 max-h-40 overflow-auto"
                          >{{ appr.diff }}</pre>
                          <div class="flex flex-wrap items-center gap-2 pt-1">
                            <button
                              v-for="choice in approvalChoices(appr)"
                              :key="choice.decision"
                              type="button"
                              class="btn-xs"
                              :class="choice.style"
                              :disabled="submittingApprovalId === appr.approval_id"
                              @click="respondApproval(activeTaskDetail.task.id, appr.approval_id, choice.decision)"
                            >
                              {{ choice.name }}
                            </button>
                          </div>
                        </div>

                        <div v-if="liveState.steps.length > 0" class="space-y-1.5">
                          <div
                            v-for="step in liveState.steps"
                            :key="step.item_id"
                            class="app-panel rounded-xl px-3 py-2 text-xs flex items-center justify-between gap-2"
                          >
                            <span class="inline-flex items-center gap-2 min-w-0 text-zinc-200">
                              <Loader2 v-if="step.status === 'running'" class="w-3.5 h-3.5 text-violet-400 animate-spin shrink-0" />
                              <CheckCircle2 v-else class="w-3.5 h-3.5 text-emerald-400 shrink-0" />
                              <span class="font-mono truncate">{{ step.title || step.command || step.kind }}</span>
                            </span>
                            <span class="text-[10px] text-zinc-500 uppercase shrink-0">{{ step.status || 'done' }}</span>
                          </div>
                        </div>

                        <details v-if="liveState.reasoning" class="app-panel rounded-xl px-3 py-2 text-xs">
                          <summary class="cursor-pointer text-zinc-400 hover:text-zinc-200 select-none">
                            思考过程（实时）
                          </summary>
                          <div class="mt-2 text-zinc-300 whitespace-pre-wrap leading-relaxed max-h-48 overflow-y-auto font-mono text-[11px]">
                            {{ liveState.reasoning }}
                          </div>
                        </details>

                        <div v-if="liveState.text" class="text-zinc-100">
                          <AgentRichText
                            :text="liveState.text"
                            :profiles="profiles"
                            :work-dir="activeTaskDetail.task.work_dir"
                            @open-file="openWorkspaceFile"
                          />
                        </div>
                        <div v-else class="flex items-center gap-2 text-xs text-violet-400 py-1">
                          <Loader2 class="w-4 h-4 animate-spin" />
                          <span>{{ profileDisplayName(entry.author) }} 正在后台处理中，你可以随时关闭页面，完成后会收到门户通知...</span>
                        </div>
                      </template>

                      <!-- 已完成楼层 -->
                      <template v-else>
                        <details
                          v-if="entry.kind === 'agent_reply' && (parseSummary(entry).steps?.length ?? 0) > 0"
                          class="app-panel rounded-xl px-3 py-2 text-xs"
                        >
                          <summary class="cursor-pointer text-zinc-400 hover:text-zinc-200 select-none">
                            {{ t('agents.stepsCount', { count: parseSummary(entry).steps?.length ?? 0 }) }}
                          </summary>
                          <div class="mt-2 space-y-1">
                            <div
                              v-for="step in parseSummary(entry).steps"
                              :key="step.item_id"
                              class="flex items-center justify-between gap-2 text-[11px] font-mono text-zinc-300"
                            >
                              <span class="truncate">• {{ step.title || step.command || step.kind }}</span>
                              <span class="text-zinc-500 shrink-0">{{ step.status || 'done' }}</span>
                            </div>
                          </div>
                        </details>

                        <div v-if="entry.content" class="text-sm text-zinc-100">
                          <AgentRichText
                            :text="entry.content"
                            :profiles="profiles"
                            :work-dir="activeTaskDetail.task.work_dir"
                            @open-file="openWorkspaceFile"
                          />
                        </div>

                        <div v-if="attachmentsForFloor(entry.id).length > 0" class="flex flex-wrap gap-2.5 pt-1">
                          <template v-for="att in attachmentsForFloor(entry.id)" :key="att.id">
                            <button
                              v-if="att.is_image"
                              type="button"
                              class="group relative rounded-xl overflow-hidden border border-[var(--canvas-border)] bg-black/40 hover:border-violet-400/50 transition-colors cursor-pointer"
                              @click="lightboxImage = att"
                            >
                              <img
                                :src="att.url"
                                :alt="att.filename"
                                class="h-28 max-w-[220px] object-cover group-hover:scale-[1.02] transition-transform"
                              />
                              <div class="keep-light-text px-2 py-1 text-[10px] text-zinc-200 truncate max-w-[220px] bg-black/65 text-left">
                                {{ att.filename }}
                              </div>
                            </button>
                            <a
                              v-else
                              :href="att.url"
                              target="_blank"
                              class="app-panel inline-flex items-center gap-2 rounded-xl hover:border-sky-400/40 px-3 py-2 text-xs text-zinc-200 transition-colors"
                            >
                              <Paperclip class="w-3.5 h-3.5 text-sky-400 shrink-0" />
                              <span class="truncate max-w-[220px]">{{ att.filename }}</span>
                              <span class="text-[10px] font-mono text-zinc-500">{{ formatSize(att.size_bytes) }}</span>
                            </a>
                          </template>
                        </div>
                      </template>
                    </div>
                  </article>
                </div>

                <!-- 底部评论 / 验收派发框 -->
                <div class="relative">
                  <div class="hidden sm:flex absolute -left-10 top-2 w-8 h-8 rounded-full bg-[var(--canvas-bg)] z-10">
                    <div class="w-full h-full rounded-full bg-zinc-500/12 border border-[var(--canvas-border)] text-zinc-400 flex items-center justify-center">
                      <MessageSquare class="w-3.5 h-3.5" />
                    </div>
                  </div>
                  <section class="app-subpanel rounded-2xl p-4 space-y-3">
                    <AgentMentionEditor
                      v-model="commentText"
                      :profiles="enabledProfiles"
                      :attachments="commentAttachments"
                      :uploading="uploadingCommentAtts"
                      :placeholder="t('agents.commentPlaceholder')"
                      @submit="submitComment()"
                      @upload-files="uploadFilesTo($event, commentAttachments, (v) => (uploadingCommentAtts = v))"
                      @remove-attachment="removeAttachmentFrom(commentAttachments, $event)"
                    />

                    <div class="flex items-center justify-between gap-2">
                      <div class="flex items-center gap-2 text-xs min-w-0 flex-1">
                        <select v-model="commentApprovalMode" class="ui-input ui-input-sm !py-1 !text-xs !w-auto shrink-0">
                          <option value="">沿用任务策略</option>
                          <option value="approval">{{ t('agents.modeApproval') }}</option>
                          <option value="unattended">{{ t('agents.modeUnattended') }}</option>
                        </select>
                        <span v-if="commentDetectedMention" class="text-violet-400 text-xs truncate">
                          将触发 <strong>{{ profileDisplayName(commentDetectedMention) }}</strong> 处理
                        </span>
                      </div>

                      <button
                        type="button"
                        class="btn-primary btn-sm shrink-0"
                        :disabled="!canSubmitComment"
                        @click="submitComment()"
                      >
                        <Send class="w-3.5 h-3.5" />
                        <span>
                          {{
                            commentDetectedMention
                              ? t('agents.sendAndDispatch')
                              : t('agents.sendNoteOnly')
                          }}
                        </span>
                      </button>
                    </div>
                  </section>
                </div>
              </div>

              <!-- 右侧粘性 PR 属性栏 -->
              <aside
                v-if="!prSidebarCollapsed"
                class="xl:sticky xl:top-4 app-subpanel rounded-2xl p-4 divide-y divide-[var(--canvas-border)] text-xs"
              >
                <div class="pb-3.5 space-y-2">
                  <div class="flex items-center justify-between gap-2">
                    <span class="text-[11px] font-semibold text-zinc-400">{{ t('agents.projects') }}</span>
                    <button
                      type="button"
                      class="btn-ghost btn-icon-xs"
                      title="隐藏摘要"
                      aria-label="隐藏摘要"
                      @click="prSidebarCollapsed = true"
                    >
                      <PanelRightClose class="w-3.5 h-3.5" />
                    </button>
                  </div>
                  <button
                    type="button"
                    class="w-full flex items-center gap-2 text-left text-white hover:text-sky-400 transition-colors cursor-pointer"
                    @click="openProjectFromTask(activeTaskDetail.task.project_id)"
                  >
                    <FolderGit2 class="w-4 h-4 text-amber-400 shrink-0" />
                    <span class="font-medium truncate">{{ activeTaskDetail.task.project_name }}</span>
                  </button>
                  <button
                    v-if="activeTaskDetail.task.work_dir"
                    type="button"
                    class="w-full text-[11px] font-mono text-zinc-400 hover:text-sky-400 truncate text-left transition-colors cursor-pointer"
                    :title="activeTaskDetail.task.work_dir"
                    @click="openProjectInFiles(activeTaskDetail.task.work_dir)"
                  >
                    {{ activeTaskDetail.task.work_dir }}
                  </button>
                </div>

                <div class="py-3.5 space-y-2">
                  <div class="flex items-center justify-between gap-2">
                    <span class="text-[11px] font-semibold text-zinc-400">Agent</span>
                    <button
                      v-if="canAssignFloor1 || (activeTaskDetail.entries.length > 0 && canAssignEntry(activeTaskDetail.entries[activeTaskDetail.entries.length - 1]!, activeTaskDetail.entries.length - 1))"
                      type="button"
                      class="text-[11px] ui-accent-text hover:opacity-80 cursor-pointer"
                      @click.stop="toggleAssignMenu($event)"
                    >
                      {{ t('agents.assignAgent') }}
                    </button>
                  </div>
                  <div v-if="activeTaskDetail.task.active_agent" class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-violet-500/12 text-violet-400 font-mono text-[11px]">
                    <Bot class="w-3.5 h-3.5" />
                    <span>{{ profileDisplayName(activeTaskDetail.task.active_agent) }}</span>
                  </div>
                  <div v-else class="text-zinc-500">草稿 / 未派发</div>

                  <div v-if="activeTaskDetail.sessions.length > 0" class="space-y-1 pt-1">
                    <div
                      v-for="sess in activeTaskDetail.sessions"
                      :key="sess.id"
                      class="flex items-center justify-between gap-2 text-[11px] text-zinc-400 font-mono"
                    >
                      <span class="truncate">{{ profileDisplayName(sess.agent_id) }}</span>
                      <span class="text-zinc-500 truncate max-w-[110px]">{{ sess.external_session_id.slice(0, 8) }}</span>
                    </div>
                  </div>
                </div>

                <div class="py-3.5 space-y-1.5">
                  <div class="text-[11px] font-semibold text-zinc-400">{{ t('agents.defaultApprovalMode') }}</div>
                  <div class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-zinc-500/10 text-zinc-200 text-[11px]">
                    <ShieldAlert v-if="activeTaskDetail.task.approval_mode !== 'unattended'" class="w-3.5 h-3.5 text-amber-400" />
                    <Bot v-else class="w-3.5 h-3.5 text-emerald-400" />
                    <span>{{ activeTaskDetail.task.approval_mode === 'unattended' ? t('agents.modeUnattended') : t('agents.modeApproval') }}</span>
                  </div>
                </div>

                <div class="pt-3.5 space-y-2">
                  <div class="text-[11px] font-semibold text-zinc-400">{{ t('agents.prSidebarMeta') }}</div>
                  <button
                    type="button"
                    class="btn-secondary btn-xs w-full justify-start"
                    @click="openDiffModal(activeTaskDetail.task.id)"
                  >
                    <FileDiff class="w-3.5 h-3.5 text-emerald-400" />
                    <span>{{ t('agents.viewDiff') }}</span>
                  </button>
                  <button
                    v-if="activeTaskDetail.task.work_dir"
                    type="button"
                    class="btn-secondary btn-xs w-full justify-start"
                    @click="openProjectInFiles(activeTaskDetail.task.work_dir)"
                  >
                    <FolderOpen class="w-3.5 h-3.5 text-amber-400" />
                    <span>{{ t('agents.openProjectDir') }}</span>
                  </button>
                </div>
              </aside>
            </div>
          </template>

          <!-- ================= MODE B: 概览页面 ================= -->
          <template v-else-if="activeView === 'overview'">
            <header class="px-5 sm:px-6 pt-5 pb-1 flex flex-wrap items-center justify-between gap-3">
              <div class="flex items-center gap-2.5 min-w-0">
                <button
                  type="button"
                  class="md:hidden btn-ghost btn-icon-sm shrink-0"
                  @click="mobileSidebarOpen = !mobileSidebarOpen"
                >
                  <Menu class="w-4 h-4" />
                </button>
                <div class="min-w-0">
                  <h2 class="text-base sm:text-lg font-semibold text-white truncate">
                    Agent Hub {{ t('agents.overview') }}
                  </h2>
                  <p class="text-xs text-zinc-400 mt-0.5">
                    {{ t('agents.overviewSub', { projects: summary.project_count, agents: enabledProfiles.length }) }}
                  </p>
                </div>
              </div>

              <div class="flex items-center gap-2 shrink-0">
                <button type="button" class="btn-secondary btn-sm" @click="openProjectModal()">
                  <Plus class="w-3.5 h-3.5" />
                  <span>{{ t('agents.newProject') }}</span>
                </button>
                <button
                  type="button"
                  class="btn-primary btn-sm"
                  :disabled="projects.length === 0"
                  @click="openTaskModal()"
                >
                  <Plus class="w-3.5 h-3.5" />
                  <span>{{ t('agents.newTask') }}</span>
                </button>
              </div>
            </header>

            <div class="px-5 sm:px-6 pt-4 pb-6 space-y-6">
              <!-- 上半部分：系统统计信息 -->
              <div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
                <button
                  type="button"
                  class="app-subpanel rounded-2xl p-4 text-left transition-all hover:border-amber-400/50 cursor-pointer space-y-2"
                  :class="summary.waiting_approval_count > 0 ? 'ring-1 ring-amber-400/35' : ''"
                  @click="jumpToAllWithFilter('waiting_approval')"
                >
                  <div class="flex items-center justify-between text-xs text-zinc-400">
                    <span>{{ t('widget.agentsWaiting') }}</span>
                    <ShieldAlert class="w-4 h-4 text-amber-400" />
                  </div>
                  <div class="text-2xl font-bold font-mono text-white">
                    {{ summary.waiting_approval_count }}
                  </div>
                </button>

                <button
                  type="button"
                  class="app-subpanel rounded-2xl p-4 text-left transition-all hover:border-violet-400/50 cursor-pointer space-y-2"
                  @click="jumpToAllWithFilter('open_group')"
                >
                  <div class="flex items-center justify-between text-xs text-zinc-400">
                    <span>{{ t('widget.agentsRunning') }}</span>
                    <span class="inline-flex items-center gap-1.5">
                      <span v-if="summary.running_count > 0" class="w-2 h-2 rounded-full bg-violet-400 animate-pulse" />
                      <Bot class="w-4 h-4 text-violet-400" />
                    </span>
                  </div>
                  <div class="text-2xl font-bold font-mono text-white">
                    {{ summary.running_count }}
                  </div>
                </button>

                <button
                  type="button"
                  class="app-subpanel rounded-2xl p-4 text-left transition-all hover:border-emerald-400/50 cursor-pointer space-y-2"
                  @click="jumpToAllWithFilter('in_review')"
                >
                  <div class="flex items-center justify-between text-xs text-zinc-400">
                    <span>{{ t('widget.agentsReview') }}</span>
                    <GitPullRequest class="w-4 h-4 text-emerald-400" />
                  </div>
                  <div class="text-2xl font-bold font-mono text-white">
                    {{ summary.in_review_count }}
                  </div>
                </button>

                <button
                  type="button"
                  class="app-subpanel rounded-2xl p-4 text-left transition-all hover:border-sky-400/50 cursor-pointer space-y-2"
                  @click="jumpToAllWithFilter('open_group')"
                >
                  <div class="flex items-center justify-between text-xs text-zinc-400">
                    <span>{{ t('agents.allTasks') }}</span>
                    <ListTodo class="w-4 h-4 text-sky-400" />
                  </div>
                  <div class="flex items-baseline gap-2">
                    <span class="text-2xl font-bold font-mono text-white">{{ totalActiveCount }}</span>
                    <span class="text-[11px] text-zinc-400 truncate">
                      / {{ summary.closed_count }} {{ t('agents.statusClosed') }}
                    </span>
                  </div>
                </button>
              </div>

              <!-- 下半部分 1：最新待审批事项 -->
              <section class="space-y-3">
                <div class="flex items-center justify-between gap-2">
                  <div class="flex items-center gap-2">
                    <ShieldAlert class="w-4 h-4 text-amber-400" />
                    <h3 class="text-sm font-semibold text-white">{{ t('agents.pendingApprovalsTitle') }}</h3>
                    <span
                      class="px-2 py-0.5 rounded-full text-[11px] font-mono font-semibold"
                      :class="waitingApprovalTasks.length > 0 ? 'bg-amber-500/20 text-amber-400' : 'bg-zinc-500/12 text-zinc-400'"
                    >
                      {{ waitingApprovalTasks.length }}
                    </span>
                  </div>
                </div>

                <div
                  v-if="waitingApprovalTasks.length === 0"
                  class="app-subpanel rounded-2xl p-6 flex items-center justify-center gap-2.5 text-xs text-zinc-400"
                >
                  <CheckCircle2 class="w-4 h-4 text-emerald-400 shrink-0" />
                  <span>{{ t('agents.noPendingApprovals') }}</span>
                </div>

                <div v-else class="space-y-3">
                  <div
                    v-for="task in waitingApprovalTasks"
                    :key="task.id"
                    class="app-subpanel rounded-2xl p-4 border border-amber-400/35 space-y-3"
                  >
                    <div class="flex flex-wrap items-start justify-between gap-3">
                      <div class="min-w-0 flex-1 space-y-1">
                        <div class="flex flex-wrap items-center gap-2">
                          <span class="px-2 py-0.5 rounded-md bg-zinc-500/12 text-[11px] font-mono text-zinc-300">
                            {{ task.project_name }}
                          </span>
                          <span class="font-mono text-xs text-zinc-500">#{{ task.seq_no }}</span>
                          <span class="text-sm font-semibold text-white truncate">{{ task.title }}</span>
                        </div>
                        <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] text-zinc-400">
                          <span v-if="task.active_agent" class="font-mono text-violet-400">
                            {{ profileDisplayName(task.active_agent) }}
                          </span>
                          <span>{{ formatTime(task.updated_at) }}</span>
                        </div>
                      </div>

                      <button
                        type="button"
                        class="btn-secondary btn-xs shrink-0"
                        @click="openTaskDetail(task.id)"
                      >
                        <span>{{ t('agents.openTaskDetail') }}</span>
                        <ChevronRight class="w-3.5 h-3.5" />
                      </button>
                    </div>

                    <!-- 内联待审批操作项 -->
                    <div
                      v-if="(pendingApprovalsByTask[task.id] ?? []).length > 0"
                      class="space-y-2 pt-1"
                    >
                      <div
                        v-for="appr in pendingApprovalsByTask[task.id]"
                        :key="appr.approval_id"
                        class="rounded-xl bg-amber-500/8 border border-amber-400/25 p-3 space-y-2"
                      >
                        <div class="text-xs font-medium text-amber-400">{{ appr.title }}</div>
                        <div
                          v-if="appr.command"
                          class="keep-light-text rounded-lg bg-[#0b0e16] border border-white/10 px-3 py-2 font-mono text-xs text-amber-200 overflow-x-auto"
                        >
                          {{ appr.command }}
                        </div>
                        <div v-if="appr.cwd" class="text-[11px] font-mono text-zinc-400 truncate">
                          cwd: {{ appr.cwd }}
                        </div>
                        <div class="flex flex-wrap items-center gap-2 pt-0.5">
                          <button
                            v-for="choice in approvalChoices(appr)"
                            :key="choice.decision"
                            type="button"
                            class="btn-xs"
                            :class="choice.style"
                            :disabled="submittingApprovalId === appr.approval_id"
                            @click="respondApproval(task.id, appr.approval_id, choice.decision)"
                          >
                            {{ choice.name }}
                          </button>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </section>

              <!-- 下半部分 2：执行中与待验收 -->
              <section v-if="activeWorkTasks.length > 0" class="space-y-3">
                <div class="flex items-center gap-2">
                  <GitPullRequest class="w-4 h-4 text-emerald-400" />
                  <h3 class="text-sm font-semibold text-white">{{ t('agents.activeWorkTitle') }}</h3>
                  <span class="px-2 py-0.5 rounded-full text-[11px] font-mono bg-zinc-500/12 text-zinc-400">
                    {{ activeWorkTasks.length }}
                  </span>
                </div>

                <div class="app-subpanel rounded-2xl overflow-hidden divide-y divide-[var(--canvas-border)]">
                  <div
                    v-for="task in activeWorkTasks"
                    :key="task.id"
                    class="px-4 py-3 hover:bg-[var(--canvas-row-hover)] transition-colors cursor-pointer flex flex-wrap items-center justify-between gap-3"
                    @click="openTaskDetail(task.id)"
                  >
                    <div class="min-w-0 flex-1 space-y-1">
                      <div class="flex flex-wrap items-center gap-2">
                        <span class="w-2 h-2 rounded-full shrink-0" :class="statusDotClass(task.status)" />
                        <span class="font-mono text-xs text-zinc-500">#{{ task.seq_no }}</span>
                        <span class="text-[13.5px] font-semibold text-white truncate">{{ task.title }}</span>
                        <span
                          class="px-2 py-0.5 rounded-full text-[10px] font-medium"
                          :class="statusBadgeClass(task.status)"
                        >
                          {{ statusLabel(task.status) }}
                        </span>
                      </div>
                      <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] text-zinc-400 pl-4">
                        <span class="font-mono text-zinc-300">{{ task.project_name }}</span>
                        <span v-if="task.active_agent" class="text-violet-400 font-mono">
                          {{ profileDisplayName(task.active_agent) }}
                        </span>
                        <span>{{ task.entry_count }} 条动态</span>
                        <span>{{ formatTime(task.updated_at) }}</span>
                      </div>
                    </div>
                    <ChevronRight class="w-4 h-4 text-zinc-500 shrink-0" />
                  </div>
                </div>
              </section>
            </div>
          </template>

          <!-- ================= MODE C: 项目主页 ================= -->
          <template v-else-if="activeView === 'project' && currentProject">
            <!-- 上半部分：一体化项目概览 Hero -->
            <header class="px-5 sm:px-6 pt-5 pb-2 space-y-4">
              <div class="flex flex-wrap items-start justify-between gap-3">
                <div class="flex items-start gap-3 min-w-0 flex-1">
                  <button
                    type="button"
                    class="md:hidden btn-ghost btn-icon-sm shrink-0 mt-0.5"
                    @click="mobileSidebarOpen = !mobileSidebarOpen"
                  >
                    <Menu class="w-4 h-4" />
                  </button>
                  <div class="w-10 h-10 rounded-xl bg-amber-500/12 text-amber-400 flex items-center justify-center shrink-0">
                    <FolderGit2 class="w-5 h-5" />
                  </div>
                  <div class="min-w-0 flex-1 space-y-1">
                    <div class="flex flex-wrap items-center gap-2">
                      <h2 class="text-base sm:text-lg font-semibold text-white truncate">
                        {{ currentProject.name }}
                      </h2>
                      <span
                        v-if="currentProject.archived"
                        class="px-2 py-0.5 rounded-full text-[10px] font-medium bg-amber-500/15 text-amber-400"
                      >
                        已归档
                      </span>
                      <span class="px-2 py-0.5 rounded-full text-[10px] bg-zinc-500/12 text-zinc-300">
                        {{ currentProject.default_approval_mode === 'unattended' ? t('agents.modeUnattended') : t('agents.modeApproval') }}
                      </span>
                    </div>
                    <p v-if="currentProject.description" class="text-xs text-zinc-300 leading-relaxed">
                      {{ currentProject.description }}
                    </p>
                    <button
                      type="button"
                      class="text-xs font-mono text-zinc-400 hover:text-sky-400 truncate inline-flex items-center gap-1.5 max-w-full transition-colors cursor-pointer"
                      :title="`${t('agents.openProjectDir')}: ${currentProject.work_dir}`"
                      @click="openProjectInFiles(currentProject.work_dir)"
                    >
                      <FolderOpen class="w-3.5 h-3.5 shrink-0 text-amber-400" />
                      <span class="truncate">{{ currentProject.work_dir }}</span>
                    </button>
                  </div>
                </div>

                <div class="glass-capsule h-[36px] px-1 inline-flex items-center gap-0.5 shrink-0">
                  <button
                    type="button"
                    class="btn-ghost btn-icon-sm"
                    :title="t('common.edit')"
                    :aria-label="t('common.edit')"
                    @click="openProjectModal(currentProject)"
                  >
                    <Pencil class="w-3.5 h-3.5" />
                  </button>
                  <button
                    type="button"
                    class="btn-ghost btn-icon-sm"
                    :title="`${t('agents.openProjectDir')}: ${currentProject.work_dir}`"
                    :aria-label="t('agents.openProjectDir')"
                    @click="openProjectInFiles(currentProject.work_dir)"
                  >
                    <FolderOpen class="w-3.5 h-3.5 text-amber-400" />
                  </button>
                  <button
                    type="button"
                    class="btn-ghost btn-icon-sm"
                    :title="currentProject.archived ? t('agents.unarchiveProject') : t('agents.archiveProject')"
                    :aria-label="currentProject.archived ? t('agents.unarchiveProject') : t('agents.archiveProject')"
                    @click="toggleArchiveProject(currentProject, !currentProject.archived)"
                  >
                    <ArchiveRestore v-if="currentProject.archived" class="w-3.5 h-3.5 text-emerald-400" />
                    <Archive v-else class="w-3.5 h-3.5 text-amber-400" />
                  </button>
                  <div class="h-4 w-px bg-[var(--canvas-border)] mx-0.5 shrink-0" />
                  <button
                    type="button"
                    class="btn-primary !h-[28px] !px-3"
                    @click="openTaskModal()"
                  >
                    <Plus class="w-3.5 h-3.5" />
                    <span>{{ t('agents.newTask') }}</span>
                  </button>
                </div>
              </div>

              <!-- 项目级 KPI 指标卡（点击直切下方筛选） -->
              <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
                <button
                  type="button"
                  class="app-subpanel rounded-xl px-3.5 py-2.5 text-left hover:border-amber-400/45 transition-colors cursor-pointer"
                  @click="setStatusFilter('waiting_approval')"
                >
                  <div class="text-[11px] text-zinc-400">{{ t('widget.agentsWaiting') }}</div>
                  <div class="text-lg font-bold font-mono text-amber-400 mt-0.5">{{ scopeTaskCounts.waiting_approval }}</div>
                </button>
                <button
                  type="button"
                  class="app-subpanel rounded-xl px-3.5 py-2.5 text-left hover:border-violet-400/45 transition-colors cursor-pointer"
                  @click="setStatusFilter('open_group')"
                >
                  <div class="text-[11px] text-zinc-400">{{ t('widget.agentsRunning') }}</div>
                  <div class="text-lg font-bold font-mono text-violet-400 mt-0.5">{{ scopeTaskCounts.running }}</div>
                </button>
                <button
                  type="button"
                  class="app-subpanel rounded-xl px-3.5 py-2.5 text-left hover:border-emerald-400/45 transition-colors cursor-pointer"
                  @click="setStatusFilter('in_review')"
                >
                  <div class="text-[11px] text-zinc-400">{{ t('widget.agentsReview') }}</div>
                  <div class="text-lg font-bold font-mono text-emerald-400 mt-0.5">{{ scopeTaskCounts.in_review }}</div>
                </button>
                <button
                  type="button"
                  class="app-subpanel rounded-xl px-3.5 py-2.5 text-left hover:border-sky-400/45 transition-colors cursor-pointer"
                  @click="setStatusFilter('')"
                >
                  <div class="text-[11px] text-zinc-400">{{ t('agents.statusClosed') }} / {{ t('agents.totalTasks') }}</div>
                  <div class="text-lg font-bold font-mono text-white mt-0.5">
                    {{ scopeTaskCounts.closed }} <span class="text-xs text-zinc-500">/ {{ scopeTaskCounts.total }}</span>
                  </div>
                </button>
              </div>
            </header>

            <!-- 下半部分：项目任务列表 -->
            <div class="px-5 sm:px-6 pt-3 pb-6 space-y-3">
              <div class="flex flex-wrap items-center gap-1.5">
                <button
                  v-for="tab in statusFilterTabs"
                  :key="tab.value"
                  type="button"
                  class="ui-pill ui-pill-sm"
                  :class="statusFilter === tab.value ? 'ui-pill-active' : ''"
                  @click="setStatusFilter(tab.value)"
                >
                  <span>{{ tab.label }}</span>
                  <span class="font-mono text-[10px] opacity-80">{{ tab.count }}</span>
                </button>
              </div>

              <div v-if="filteredTasks.length === 0" class="app-subpanel rounded-2xl py-12 text-center space-y-3">
                <Bot class="w-9 h-9 text-zinc-500 mx-auto" />
                <p class="text-xs text-zinc-400">{{ t('agents.emptyTasks') }}</p>
                <button type="button" class="btn-primary btn-sm" @click="openTaskModal()">
                  <Plus class="w-3.5 h-3.5" />
                  <span>{{ t('agents.newTask') }}</span>
                </button>
              </div>

              <div v-else class="app-subpanel rounded-2xl overflow-hidden divide-y divide-[var(--canvas-border)]">
                <div
                  v-for="task in filteredTasks"
                  :key="task.id"
                  class="px-4 py-3 hover:bg-[var(--canvas-row-hover)] transition-colors cursor-pointer flex flex-wrap items-center justify-between gap-3"
                  @click="openTaskDetail(task.id)"
                >
                  <div class="min-w-0 flex-1 space-y-1">
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="w-2 h-2 rounded-full shrink-0" :class="statusDotClass(task.status)" />
                      <span class="font-mono text-xs text-zinc-500">#{{ task.seq_no }}</span>
                      <span class="text-[13.5px] font-semibold text-white truncate">{{ task.title }}</span>
                      <span
                        class="px-2 py-0.5 rounded-full text-[10px] font-medium"
                        :class="statusBadgeClass(task.status)"
                      >
                        {{ statusLabel(task.status) }}
                      </span>
                    </div>
                    <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] text-zinc-400 pl-4">
                      <span v-if="task.active_agent" class="text-violet-400 font-mono">
                        {{ profileDisplayName(task.active_agent) }}
                      </span>
                      <span v-else class="text-zinc-500">草稿 / 未派发</span>
                      <span>{{ task.entry_count }} 条动态</span>
                      <span>{{ formatTime(task.updated_at) }}</span>
                    </div>
                  </div>
                  <ChevronRight class="w-4 h-4 text-zinc-500 shrink-0" />
                </div>
              </div>
            </div>
          </template>

          <!-- ================= MODE D: 全部任务列表 ================= -->
          <template v-else>
            <header class="px-5 sm:px-6 pt-5 pb-1 space-y-3">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <div class="flex items-center gap-2.5 min-w-0">
                  <button
                    type="button"
                    class="md:hidden btn-ghost btn-icon-sm shrink-0"
                    @click="mobileSidebarOpen = !mobileSidebarOpen"
                  >
                    <Menu class="w-4 h-4" />
                  </button>
                  <h2 class="text-base sm:text-lg font-semibold text-white truncate">
                    {{ t('agents.allTasks') }}
                  </h2>
                  <span class="px-2 py-0.5 rounded-full text-[11px] font-mono bg-zinc-500/12 text-zinc-400">
                    {{ scopeTaskCounts.total }}
                  </span>
                </div>

                <button
                  type="button"
                  class="btn-primary btn-sm shrink-0"
                  :disabled="projects.length === 0"
                  @click="openTaskModal()"
                >
                  <Plus class="w-3.5 h-3.5" />
                  <span>{{ t('agents.newTask') }}</span>
                </button>
              </div>

              <div class="flex flex-wrap items-center gap-1.5">
                <button
                  v-for="tab in statusFilterTabs"
                  :key="tab.value"
                  type="button"
                  class="ui-pill ui-pill-sm"
                  :class="statusFilter === tab.value ? 'ui-pill-active' : ''"
                  @click="setStatusFilter(tab.value)"
                >
                  <span>{{ tab.label }}</span>
                  <span class="font-mono text-[10px] opacity-80">{{ tab.count }}</span>
                </button>
              </div>
            </header>

            <div class="px-5 sm:px-6 pt-3 pb-6">
              <div v-if="filteredTasks.length === 0" class="app-subpanel rounded-2xl py-12 text-center space-y-3">
                <Bot class="w-9 h-9 text-zinc-500 mx-auto" />
                <p class="text-xs text-zinc-400">
                  {{ projects.length === 0 ? t('agents.emptyProjects') : t('agents.emptyTasks') }}
                </p>
                <button
                  v-if="projects.length === 0"
                  type="button"
                  class="btn-primary btn-sm"
                  @click="openProjectModal()"
                >
                  <Plus class="w-3.5 h-3.5" />
                  <span>{{ t('agents.newProject') }}</span>
                </button>
                <button
                  v-else
                  type="button"
                  class="btn-primary btn-sm"
                  @click="openTaskModal()"
                >
                  <Plus class="w-3.5 h-3.5" />
                  <span>{{ t('agents.newTask') }}</span>
                </button>
              </div>

              <div v-else class="app-subpanel rounded-2xl overflow-hidden divide-y divide-[var(--canvas-border)]">
                <div
                  v-for="task in filteredTasks"
                  :key="task.id"
                  class="px-4 py-3 hover:bg-[var(--canvas-row-hover)] transition-colors cursor-pointer flex flex-wrap items-center justify-between gap-3"
                  @click="openTaskDetail(task.id)"
                >
                  <div class="min-w-0 flex-1 space-y-1">
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="w-2 h-2 rounded-full shrink-0" :class="statusDotClass(task.status)" />
                      <span class="font-mono text-xs text-zinc-500">#{{ task.seq_no }}</span>
                      <span class="text-[13.5px] font-semibold text-white truncate">{{ task.title }}</span>
                      <span
                        class="px-2 py-0.5 rounded-full text-[10px] font-medium"
                        :class="statusBadgeClass(task.status)"
                      >
                        {{ statusLabel(task.status) }}
                      </span>
                    </div>
                    <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] text-zinc-400 pl-4">
                      <span class="font-mono text-zinc-300">{{ task.project_name }}</span>
                      <span v-if="task.active_agent" class="text-violet-400 font-mono">
                        {{ profileDisplayName(task.active_agent) }}
                      </span>
                      <span v-else class="text-zinc-500">草稿 / 未派发</span>
                      <span>{{ task.entry_count }} 条动态</span>
                      <span>{{ formatTime(task.updated_at) }}</span>
                    </div>
                  </div>
                  <ChevronRight class="w-4 h-4 text-zinc-500 shrink-0" />
                </div>
              </div>
            </div>
          </template>
        </section>
      </div>
    </div>

    <!-- ================= 弹窗：新建/编辑项目 ================= -->
    <Teleport to="body">
      <div
        v-if="projectModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="projectModalOpen = false"
      >
        <div class="fluent-popover rounded-2xl w-full max-w-lg max-h-[90dvh] overflow-y-auto p-5 space-y-4">
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">
              {{ editingProjectId ? t('agents.editProject') : t('agents.newProject') }}
            </h3>
            <button type="button" class="btn-ghost btn-icon-sm" @click="projectModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <form class="space-y-3.5" @submit.prevent="saveProject">
            <div class="space-y-1">
              <label class="text-xs text-zinc-300">{{ t('agents.projectName') }}</label>
              <input
                v-model="projectForm.name"
                type="text"
                required
                class="ui-input w-full"
                placeholder="例如：mingyue"
                @input="onProjectNameInput"
              />
            </div>

            <div class="space-y-1">
              <label class="text-xs text-zinc-300">{{ t('agents.projectWorkDir') }}</label>
              <PathInput
                :model-value="projectForm.work_dir"
                required
                placeholder="/home/user/projects/my-app"
                @update:model-value="onProjectWorkDirManualChange"
              />
              <p class="text-[11px] text-zinc-500">{{ t('agents.projectAutoCreateHint') }}</p>
            </div>

            <div class="space-y-1">
              <label class="text-xs text-zinc-300">{{ t('agents.projectDesc') }}</label>
              <input v-model="projectForm.description" type="text" class="ui-input w-full" />
            </div>

            <div class="space-y-1">
              <label class="text-xs text-zinc-300">{{ t('agents.defaultApprovalMode') }}</label>
              <select v-model="projectForm.default_approval_mode" class="ui-input w-full">
                <option value="approval">{{ t('agents.modeApproval') }}</option>
                <option value="unattended">{{ t('agents.modeUnattended') }}</option>
              </select>
            </div>

            <div class="flex justify-end gap-2 pt-2">
              <button type="button" class="btn-secondary btn-sm" @click="projectModalOpen = false">
                {{ t('common.cancel') }}
              </button>
              <button type="submit" class="btn-primary btn-sm" :disabled="savingProject">
                {{ savingProject ? t('common.saving') : t('common.save') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- ================= 弹窗：新建任务（支持内联 @Agent 与附件） ================= -->
    <Teleport to="body">
      <div
        v-if="taskModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="taskModalOpen = false"
      >
        <div class="fluent-popover rounded-2xl w-full max-w-2xl p-5 space-y-4 max-h-[90dvh] overflow-y-auto">
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">{{ t('agents.newTask') }}</h3>
            <button type="button" class="btn-ghost btn-icon-sm" @click="taskModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <form class="space-y-3.5" @submit.prevent="submitNewTask">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div class="space-y-1">
                <label class="text-xs text-zinc-300">{{ t('agents.projects') }}</label>
                <select v-model.number="taskForm.project_id" required class="ui-input w-full">
                  <option v-for="p in activeProjects" :key="p.id" :value="p.id">{{ p.name }}</option>
                  <option v-for="p in archivedProjects" :key="p.id" :value="p.id">
                    {{ p.name }} (已归档)
                  </option>
                </select>
              </div>
              <div class="space-y-1">
                <label class="text-xs text-zinc-300">{{ t('agents.dispatchTarget') }}</label>
                <select v-model="taskForm.dispatch_agent" class="ui-input w-full">
                  <option value="">{{ t('agents.dispatchNone') }}</option>
                  <option v-for="prof in enabledProfiles" :key="prof.slug" :value="prof.slug">
                    @{{ prof.slug }} · {{ prof.name }}
                  </option>
                </select>
              </div>
            </div>

            <div class="space-y-1">
              <label class="text-xs text-zinc-300">{{ t('agents.taskTitle') }}</label>
              <input v-model="taskForm.title" type="text" required class="ui-input w-full" placeholder="清晰描述本次要完成的目标" />
            </div>

            <div class="space-y-1">
              <label class="text-xs text-zinc-300">{{ t('agents.taskBody') }}</label>
              <AgentMentionEditor
                v-model="taskForm.body"
                :profiles="enabledProfiles"
                :attachments="newTaskAttachments"
                :uploading="uploadingNewTaskAtts"
                min-height-class="min-h-[120px]"
                placeholder="补充背景信息、验收标准；可粘贴截图或输入 @ 选择 Agent 立即派发..."
                @submit="submitNewTask"
                @upload-files="uploadFilesTo($event, newTaskAttachments, (v) => (uploadingNewTaskAtts = v))"
                @remove-attachment="removeAttachmentFrom(newTaskAttachments, $event)"
              />
            </div>

            <div class="space-y-1">
              <label class="text-xs text-zinc-300">{{ t('agents.defaultApprovalMode') }}</label>
              <select v-model="taskForm.approval_mode" class="ui-input w-full">
                <option value="">沿用项目默认策略</option>
                <option value="approval">{{ t('agents.modeApproval') }}</option>
                <option value="unattended">{{ t('agents.modeUnattended') }}</option>
              </select>
            </div>

            <div class="flex justify-end gap-2 pt-2">
              <button type="button" class="btn-secondary btn-sm" @click="taskModalOpen = false">
                {{ t('common.cancel') }}
              </button>
              <button type="submit" class="btn-primary btn-sm" :disabled="creatingTask || uploadingNewTaskAtts">
                <Send class="w-3.5 h-3.5" />
                <span>{{ creatingTask ? t('common.submitting') : t('common.create') }}</span>
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- ================= 弹窗：只读 Git Diff 验收 ================= -->
    <Teleport to="body">
      <div
        v-if="diffModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-6"
        @click.self="diffModalOpen = false"
      >
        <div class="fluent-popover rounded-2xl w-full max-w-4xl max-h-[85dvh] flex flex-col overflow-hidden">
          <div class="flex items-center justify-between px-5 py-3.5 border-b border-[var(--canvas-border)]">
            <div class="flex items-center gap-2 min-w-0">
              <FileDiff class="w-4 h-4 text-emerald-400 shrink-0" />
              <h3 class="text-sm sm:text-base font-semibold text-white truncate">{{ t('agents.diffTitle') }}</h3>
              <span v-if="diffData?.branch" class="px-2 py-0.5 rounded-md bg-zinc-500/12 text-[11px] font-mono text-sky-400">
                {{ diffData.branch }}
              </span>
            </div>
            <button type="button" class="btn-ghost btn-icon-sm" @click="diffModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <div class="p-4 overflow-y-auto space-y-4 flex-1">
            <div v-if="loadingDiff" class="py-10 text-center text-sm text-zinc-400">
              {{ t('common.loading') }}
            </div>
            <div v-else-if="!diffData?.is_git_repo" class="py-10 text-center text-sm text-zinc-400">
              {{ t('agents.diffNotGit') }}
            </div>
            <div v-else-if="(diffData.files?.length ?? 0) === 0 && !diffData.diff" class="py-10 text-center text-sm text-zinc-400">
              {{ t('agents.diffClean') }}
            </div>
            <template v-else>
              <div v-if="(diffData.files?.length ?? 0) > 0" class="flex flex-wrap gap-1.5">
                <span
                  v-for="f in diffData.files"
                  :key="f.path"
                  class="app-subpanel px-2 py-1 rounded-lg text-xs font-mono inline-flex items-center gap-1.5"
                >
                  <span class="text-amber-400 font-semibold">{{ f.status }}</span>
                  <span class="text-zinc-200">{{ f.path }}</span>
                </span>
              </div>

              <div class="keep-light-text rounded-xl bg-[#0a0d14] border border-white/10 p-3 font-mono text-xs overflow-x-auto leading-relaxed">
                <div
                  v-for="(line, idx) in diffLines"
                  :key="idx"
                  :class="diffLineClass(line)"
                  class="whitespace-pre"
                >
                  {{ line || ' ' }}
                </div>
              </div>
            </template>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- ================= 弹窗：楼层详细事件日志 ================= -->
    <Teleport to="body">
      <div
        v-if="logModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-6"
        @click.self="logModalOpen = false"
      >
        <div class="fluent-popover rounded-2xl w-full max-w-3xl max-h-[82dvh] flex flex-col overflow-hidden">
          <div class="flex items-center justify-between px-5 py-3.5 border-b border-[var(--canvas-border)]">
            <h3 class="text-sm sm:text-base font-semibold text-white">{{ t('agents.viewLog') }}</h3>
            <button type="button" class="btn-ghost btn-icon-sm" @click="logModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>
          <div class="p-4 overflow-y-auto space-y-2 flex-1 font-mono text-xs">
            <div v-if="loadingLog" class="py-8 text-center text-zinc-400">{{ t('common.loading') }}</div>
            <div v-else-if="entryLogEvents.length === 0" class="py-8 text-center text-zinc-500">暂无日志记录</div>
            <div
              v-for="ev in entryLogEvents"
              :key="ev.seq"
              class="app-subpanel rounded-lg px-3 py-2 space-y-1"
            >
              <div class="flex items-center justify-between text-[10px] text-zinc-500">
                <span class="text-sky-400 uppercase">{{ ev.type }}</span>
                <span>{{ formatTime(ev.timestamp) }}</span>
              </div>
              <div v-if="ev.title || ev.command" class="text-zinc-200">{{ ev.title }} {{ ev.command }}</div>
              <div v-if="ev.text" class="text-zinc-300 whitespace-pre-wrap break-all">{{ ev.text }}</div>
            </div>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- ================= 浮层：CLI 引擎状态与可用 Agent（Teleport 至 body 确保真实毛玻璃 blur） ================= -->
    <Teleport to="body">
      <div
        v-if="agentStatusPopoverOpen"
        ref="agentStatusPopoverRef"
        :style="agentStatusPopoverStyle"
        class="fluent-popover fixed w-80 max-w-[calc(100vw-1.5rem)] max-h-[75dvh] overflow-y-auto rounded-2xl border border-white/15 shadow-2xl p-3.5 space-y-3 z-[70]"
      >
        <div class="space-y-2">
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-semibold text-zinc-300">
              {{ t('agents.engineStatusTitle') }}
            </span>
            <button
              type="button"
              class="btn-ghost btn-xs shrink-0 text-zinc-400 hover:text-white"
              @click="closeAgentStatusPopover(); router.push('/system/agents')"
            >
              <Settings2 class="w-3.5 h-3.5" />
              <span>{{ t('layout.navAgents') }}</span>
            </button>
          </div>

          <div class="space-y-1.5">
            <div
              v-for="eng in engines"
              :key="eng.id"
              class="flex items-center justify-between gap-2 rounded-xl px-2.5 py-2 border transition-colors"
              :class="
                isEngineAvailable(eng)
                  ? 'border-emerald-400/20 bg-emerald-500/8'
                  : 'border-[var(--canvas-border)] bg-zinc-500/8'
              "
              :title="
                isEngineAvailable(eng)
                  ? eng.version || eng.binary_path || t('agents.available')
                  : eng.error || t('agents.unavailable')
              "
            >
              <div class="flex items-center gap-2 min-w-0">
                <span
                  class="w-1.5 h-1.5 rounded-full shrink-0"
                  :class="isEngineAvailable(eng) ? 'bg-emerald-400' : 'bg-zinc-500'"
                />
                <div class="min-w-0">
                  <div class="text-xs font-medium text-white truncate">{{ eng.name }}</div>
                  <div
                    v-if="isEngineAvailable(eng) && eng.version"
                    class="text-[10px] font-mono text-zinc-400 truncate"
                  >
                    {{ eng.version }}
                  </div>
                </div>
              </div>
              <span
                class="px-2 py-0.5 rounded-full text-[10px] font-medium shrink-0"
                :class="
                  isEngineAvailable(eng)
                    ? 'text-emerald-400 bg-emerald-500/12'
                    : 'text-zinc-500 bg-zinc-500/10'
                "
              >
                {{ isEngineAvailable(eng) ? t('agents.available') : t('agents.unavailable') }}
              </span>
            </div>
          </div>
        </div>

        <div class="border-t border-[var(--canvas-border)] pt-2.5 space-y-2">
          <div class="flex items-center gap-2">
            <span class="text-xs font-semibold text-zinc-300">
              {{ t('agents.activeAgents') }}
            </span>
            <span class="px-1.5 py-0.5 rounded-full text-[10px] font-mono bg-zinc-500/12 text-zinc-400">
              {{ enabledProfiles.length }}
            </span>
          </div>

          <div v-if="enabledProfiles.length > 0" class="flex flex-wrap gap-1.5">
            <div
              v-for="prof in enabledProfiles"
              :key="prof.slug"
              class="rounded-full px-2.5 py-1 border border-[var(--canvas-border)] bg-zinc-500/8 inline-flex items-center gap-1.5 text-[11px] max-w-full"
            >
              <Bot class="w-3 h-3 text-violet-400 shrink-0" />
              <span class="font-medium text-white truncate">{{ prof.name }}</span>
              <span class="font-mono text-[10px] text-zinc-400 shrink-0">@{{ prof.slug }}</span>
              <span class="text-[10px] font-mono text-zinc-500 truncate">
                {{ prof.cli_type }}{{ prof.model ? ` · ${prof.model}` : '' }}
              </span>
            </div>
          </div>
          <p v-else class="text-xs text-zinc-500 leading-relaxed">
            {{ t('agents.noAvailableAgents') }}
          </p>
        </div>
      </div>
    </Teleport>

    <!-- ================= 浮层：为最新未指派回复选择 Agent（Teleport 至 body 确保真实毛玻璃 blur） ================= -->
    <Teleport to="body">
      <div
        v-if="assignMenuOpen && enabledProfiles.length > 0"
        ref="assignMenuRef"
        :style="assignMenuStyle"
        class="fluent-popover fixed w-72 max-w-[calc(100vw-1.5rem)] max-h-64 overflow-y-auto rounded-xl border border-white/15 shadow-2xl py-1 z-[70]"
      >
        <div class="px-2.5 py-1.5 text-[10px] uppercase tracking-wider text-zinc-400 border-b border-white/8">
          {{ t('agents.assignAgentTitle') }}
        </div>
        <button
          v-for="prof in enabledProfiles"
          :key="prof.slug"
          type="button"
          class="w-full px-2.5 py-2 text-left flex items-start justify-between gap-2 text-zinc-200 hover:bg-violet-500/20 hover:text-white transition-colors cursor-pointer"
          :disabled="dispatchingLatest"
          @click="dispatchLatestToAgent(prof.slug)"
        >
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-1.5">
              <Bot class="w-3.5 h-3.5 text-violet-300 shrink-0" />
              <span class="text-xs font-semibold truncate">{{ prof.name }}</span>
              <span class="text-[10px] font-mono text-zinc-400">@{{ prof.slug }}</span>
            </div>
            <div class="text-[10px] text-zinc-400 truncate pl-5 mt-0.5">
              {{ prof.cli_type }} · {{ prof.model || '默认模型' }} · {{ prof.reasoning_effort || '默认强度' }}
            </div>
          </div>
        </button>
      </div>
    </Teleport>

    <!-- ================= 弹窗：工作区文件在线预览（点击 AI 回复中的本地文档链接） ================= -->
    <Teleport to="body">
      <div
        v-if="filePreviewModal.open"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-6"
        @click.self="filePreviewModal.open = false"
      >
        <div class="fluent-popover rounded-2xl w-full max-w-4xl max-h-[86dvh] flex flex-col overflow-hidden">
          <div class="flex items-center justify-between gap-3 px-5 py-3.5 border-b border-[var(--canvas-border)]">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <FileText class="w-4 h-4 text-sky-400 shrink-0" />
                <h3 class="text-sm sm:text-base font-semibold text-white truncate">
                  {{ filePreviewModal.label }}
                </h3>
              </div>
              <p class="text-[11px] font-mono text-zinc-400 truncate mt-0.5" :title="filePreviewModal.path">
                {{ filePreviewModal.path }}
              </p>
            </div>
            <div class="flex items-center gap-1.5 shrink-0">
              <button
                type="button"
                class="btn-soft btn-xs"
                @click="openFileInFiles(filePreviewModal.path)"
              >
                <FolderOpen class="w-3.5 h-3.5" />
                <span>{{ t('agents.openInFiles') }}</span>
              </button>
              <button
                v-if="filePreviewModal.content"
                type="button"
                class="btn-secondary btn-xs"
                @click="copyText(filePreviewModal.content)"
              >
                <Copy class="w-3.5 h-3.5" />
                <span>{{ t('common.copy') }}</span>
              </button>
              <a
                :href="`/api/v1/files/raw?path=${encodeURIComponent(filePreviewModal.path)}&download=1`"
                class="btn-secondary btn-xs"
              >
                <Download class="w-3.5 h-3.5" />
                <span>{{ t('common.download') }}</span>
              </a>
              <button type="button" class="btn-ghost btn-icon-sm" @click="filePreviewModal.open = false">
                <X class="w-4 h-4" />
              </button>
            </div>
          </div>

          <div class="p-5 overflow-y-auto flex-1">
            <div v-if="filePreviewModal.loading" class="py-12 text-center text-sm text-zinc-400">
              {{ t('common.loading') }}
            </div>
            <div v-else-if="filePreviewModal.error" class="py-12 text-center text-sm text-rose-300">
              {{ filePreviewModal.error }}
            </div>
            <div v-else-if="filePreviewModal.isImage" class="flex justify-center">
              <img
                :src="`/api/v1/files/raw?path=${encodeURIComponent(filePreviewModal.path)}`"
                :alt="filePreviewModal.label"
                class="max-h-[70dvh] rounded-xl border border-white/12 object-contain"
              />
            </div>
            <div v-else-if="filePreviewModal.isMarkdown" class="text-zinc-100">
              <AgentRichText
                :text="filePreviewModal.content"
                :profiles="profiles"
                :work-dir="activeTaskDetail?.task.work_dir"
                @open-file="openWorkspaceFile"
              />
            </div>
            <pre
              v-else
              class="keep-light-text rounded-xl bg-[#0a0d14] border border-white/10 p-4 font-mono text-xs text-zinc-100 overflow-x-auto leading-relaxed whitespace-pre-wrap break-words"
            >{{ filePreviewModal.content }}</pre>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- ================= 弹窗：图片灯箱预览 ================= -->
    <Teleport to="body">
      <div
        v-if="lightboxImage"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click="lightboxImage = null"
      >
        <div class="fluent-popover rounded-2xl p-3 max-w-5xl max-h-[90dvh] flex flex-col items-center gap-3" @click.stop>
          <img
            :src="lightboxImage.url"
            :alt="lightboxImage.filename"
            class="max-h-[80dvh] max-w-full rounded-xl shadow-2xl border border-white/15 object-contain"
          />
          <div class="flex items-center gap-3 text-xs text-zinc-300">
            <span class="font-mono">{{ lightboxImage.filename }}</span>
            <a :href="lightboxImage.url" target="_blank" class="text-sky-300 hover:underline">原图打开</a>
            <button type="button" class="btn-secondary btn-xs" @click="lightboxImage = null">
              {{ t('common.close') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <SidebarHoverPill :state="sidebarHover" />
  </div>
</template>

<script setup lang="ts">
import { computed, inject, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Archive,
  ArchiveRestore,
  ArrowLeft,
  Bot,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Copy,
  Download,
  FileDiff,
  FileText,
  FolderGit2,
  FolderOpen,
  GitPullRequest,
  Info,
  LayoutDashboard,
  LayoutList,
  ListTodo,
  Loader2,
  Menu,
  MessageSquare,
  PanelLeftClose,
  PanelLeftOpen,
  PanelRightClose,
  Paperclip,
  Pencil,
  Plus,
  RefreshCw,
  RotateCcw,
  Send,
  Settings2,
  ShieldAlert,
  Square,
  Trash2,
  User,
  X,
} from 'lucide-vue-next'
import { apiClient } from '@/api/client'
import type { components } from '@/api/generated/schema'
import AgentMentionEditor from '@/components/AgentMentionEditor.vue'
import AgentRichText from '@/components/AgentRichText.vue'
import AppHeaderPortal from '@/components/AppHeaderPortal.vue'
import AppLoadingState from '@/components/AppLoadingState.vue'
import PathInput from '@/components/PathInput.vue'
import SearchInput from '@/components/SearchInput.vue'
import SidebarHoverPill from '@/components/SidebarHoverPill.vue'
import { useAppHeader } from '@/composables/useAppHeader'
import { useCollapsibleSidebar } from '@/composables/useCollapsibleSidebar'
import { useI18n } from '@/i18n'
import {
  useAgentsWorkspaceStore,
  type AgentTaskStatusFilter,
  type AgentWorkspaceView,
} from '@/stores/agentsWorkspace'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'

type AgentProfile = components['schemas']['AgentProfile']
type AgentProject = components['schemas']['AgentProject']
type AgentTask = components['schemas']['AgentTask']
type AgentTaskEntry = components['schemas']['AgentTaskEntry']
type AgentTaskSession = components['schemas']['AgentTaskSession']
type AgentAttachment = components['schemas']['AgentAttachment']
type AgentSummary = components['schemas']['AgentSummary']
type ApprovalRequest = components['schemas']['ApprovalRequest']
type AgentEvent = components['schemas']['Event']
type TaskDiffResult = components['schemas']['TaskDiffResult']

interface ParsedRunSummary {
  duration_ms?: number
  session_id?: string
  profile_name?: string
  cli_type?: string
  model?: string
  reasoning_effort?: string
  steps?: { item_id: string; kind: string; title: string; command?: string; status?: string }[]
  error?: string
}

const structuredMentionRe = /@\{agent:([a-z0-9][a-z0-9_-]{0,31})\}/

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const portal = usePortalStore()
const session = useSessionStore()
const workspace = useAgentsWorkspaceStore()
const telemetry = useTelemetryStore()
const toast = useToastStore()
const inAppModal = inject<boolean>('inAppModal', false)

const statusLoaded = ref(false)
const featureEnabled = ref(false)
const enableCommand = ref('sudo mingyue feature enable agents')
const profiles = ref<AgentProfile[]>([])
const defaultProjectsDir = ref('')
const defaultApprovalMode = ref('approval')
const projects = ref<AgentProject[]>([])
const tasks = ref<AgentTask[]>([])
const summary = ref<AgentSummary>({
  project_count: 0,
  open_count: 0,
  running_count: 0,
  waiting_approval_count: 0,
  in_review_count: 0,
  closed_count: 0,
})

const activeView = ref<AgentWorkspaceView>(workspace.activeView)
const selectedProjectId = ref(workspace.selectedProjectId)
const showArchivedProjects = ref(false)
const mobileSidebarOpen = ref(false)
const {
  collapsed: sidebarCollapsed,
  hover: sidebarHover,
  showHover: showSidebarHover,
  hideHover: hideSidebarHover,
  toggleCollapsed: toggleSidebarCollapsed,
} = useCollapsibleSidebar('mingyue.sidebar.collapsed.agents', { minDesktopWidth: 768 })
const isSidebarCompact = computed(() => sidebarCollapsed.value && !mobileSidebarOpen.value)
const refreshing = ref(false)
const taskPaneRef = ref<HTMLElement | null>(null)
const prSidebarCollapsed = ref(false)
const taskPaneScrolled = ref(false)
const statusFilter = ref<AgentTaskStatusFilter>(workspace.statusFilter)
const searchQuery = ref(workspace.searchQuery)
const pendingApprovalsByTask = reactive<Record<number, ApprovalRequest[]>>({})

const activeTaskDetail = ref<{
  task: AgentTask
  entries: AgentTaskEntry[]
  attachments: AgentAttachment[]
  sessions: AgentTaskSession[]
  pending_approvals: ApprovalRequest[]
} | null>(null)

const liveState = reactive({
  entryId: 0,
  text: '',
  reasoning: '',
  steps: [] as { item_id: string; kind: string; title: string; command?: string; status?: string }[],
})

let taskStream: EventSource | null = null

// Modals & forms
const projectModalOpen = ref(false)
const editingProjectId = ref(0)
const workDirManuallyEdited = ref(false)
const savingProject = ref(false)
const projectForm = reactive({
  name: '',
  description: '',
  work_dir: '',
  default_agent: 'codex',
  default_approval_mode: 'approval',
})

const taskModalOpen = ref(false)
const creatingTask = ref(false)
const uploadingNewTaskAtts = ref(false)
const newTaskAttachments = ref<AgentAttachment[]>([])
const taskForm = reactive({
  project_id: 0,
  title: '',
  body: '',
  approval_mode: '',
  dispatch_agent: '',
})

const editingTaskBody = ref(false)
const savingTaskEdit = ref(false)
const uploadingEditAtts = ref(false)
const editTaskAttachments = ref<AgentAttachment[]>([])
const editTaskForm = reactive({
  title: '',
  body: '',
  approval_mode: 'approval',
})

const diffModalOpen = ref(false)
const loadingDiff = ref(false)
const diffData = ref<TaskDiffResult | null>(null)

const logModalOpen = ref(false)
const loadingLog = ref(false)
const entryLogEvents = ref<AgentEvent[]>([])
const lightboxImage = ref<AgentAttachment | null>(null)
const filePreviewModal = reactive({
  open: false,
  loading: false,
  path: '',
  label: '',
  content: '',
  isMarkdown: false,
  isImage: false,
  error: '',
})

const commentText = ref('')
const commentApprovalMode = ref('')
const commentAttachments = ref<AgentAttachment[]>([])
const uploadingCommentAtts = ref(false)
const pendingComments = reactive(new Set<number>())
let detailRequest = 0
let detailTarget = 0
let tasksRequest = 0
const submittingApprovalId = ref('')
const dispatchingLatest = ref(false)
const assignMenuOpen = ref(false)
const assignMenuRef = ref<HTMLElement | null>(null)
const assignMenuStyle = ref<Record<string, string>>({})
let assignAnchorEl: HTMLElement | null = null

const agentStatusPopoverOpen = ref(false)
const agentStatusPopoverRef = ref<HTMLElement | null>(null)
const agentStatusPopoverStyle = ref<Record<string, string>>({})
let agentStatusAnchorEl: HTMLElement | null = null

const engines = ref<components['schemas']['AgentInfo'][]>([])
function isEngineAvailable(engine: components['schemas']['AgentInfo']) {
  return Boolean(engine.installed && !engine.planned && !engine.error)
}

function engineIssue(profile: AgentProfile) {
  const engine = engines.value.find((item) => item.id === profile.cli_type)
  if (engine?.error) return engine.error
  return engine?.installed && !engine.planned ? '' : t('agents.notInstalled')
}
const enabledProfiles = computed(() => profiles.value.filter((p) => p.enabled && !engineIssue(p)))
const unavailableProfiles = computed(() => profiles.value.filter((p) => p.enabled && engineIssue(p)))
const activeProjects = computed(() => projects.value.filter((p) => !p.archived))
const archivedProjects = computed(() => projects.value.filter((p) => p.archived))

const canAssignFloor1 = computed(() => {
  const detail = activeTaskDetail.value
  if (!detail) return false
  return (
    detail.entries.length === 0 &&
    detail.task.status !== 'closed' &&
    !isTaskBusy(detail.task.status) &&
    enabledProfiles.value.length > 0
  )
})

function canAssignEntry(entry: AgentTaskEntry, idx: number): boolean {
  const detail = activeTaskDetail.value
  if (!detail) return false
  return (
    idx === detail.entries.length - 1 &&
    entry.kind === 'user_comment' &&
    detail.task.status !== 'closed' &&
    !isTaskBusy(detail.task.status) &&
    enabledProfiles.value.length > 0
  )
}

function closeAssignMenu() {
  assignMenuOpen.value = false
  assignAnchorEl = null
}

function toggleAssignMenu(ev: MouseEvent) {
  if (assignMenuOpen.value) {
    closeAssignMenu()
    return
  }
  const btn = ev.currentTarget as HTMLElement | null
  assignAnchorEl = btn
  if (btn) {
    const rect = btn.getBoundingClientRect()
    const menuWidth = Math.min(288, Math.max(220, window.innerWidth - 24))
    const left = Math.max(12, Math.min(rect.right - menuWidth, window.innerWidth - menuWidth - 12))
    const spaceBelow = window.innerHeight - rect.bottom
    if (spaceBelow >= 200 || spaceBelow >= rect.top) {
      assignMenuStyle.value = {
        left: `${Math.round(left)}px`,
        top: `${Math.round(rect.bottom + 6)}px`,
      }
    } else {
      assignMenuStyle.value = {
        left: `${Math.round(left)}px`,
        bottom: `${Math.round(window.innerHeight - rect.top + 6)}px`,
      }
    }
  }
  assignMenuOpen.value = true
}

function closeAgentStatusPopover() {
  agentStatusPopoverOpen.value = false
  agentStatusAnchorEl = null
}

function toggleAgentStatusPopover(ev: MouseEvent) {
  if (agentStatusPopoverOpen.value) {
    closeAgentStatusPopover()
    return
  }
  closeAssignMenu()
  const btn = ev.currentTarget as HTMLElement | null
  agentStatusAnchorEl = btn
  if (btn) {
    const rect = btn.getBoundingClientRect()
    const popoverWidth = Math.min(320, Math.max(240, window.innerWidth - 24))
    const left = Math.max(12, Math.min(rect.left, window.innerWidth - popoverWidth - 12))
    const spaceAbove = rect.top
    if (spaceAbove >= 220 || spaceAbove >= window.innerHeight - rect.bottom) {
      agentStatusPopoverStyle.value = {
        left: `${Math.round(left)}px`,
        bottom: `${Math.round(window.innerHeight - rect.top + 8)}px`,
      }
    } else {
      agentStatusPopoverStyle.value = {
        left: `${Math.round(left)}px`,
        top: `${Math.round(rect.bottom + 8)}px`,
      }
    }
  }
  agentStatusPopoverOpen.value = true
}

function handleDocumentPointerDown(ev: MouseEvent) {
  const target = ev.target as Node | null
  if (assignMenuOpen.value) {
    const insideAssign =
      target &&
      ((assignMenuRef.value && assignMenuRef.value.contains(target)) ||
        (assignAnchorEl && assignAnchorEl.contains(target)))
    if (!insideAssign) {
      closeAssignMenu()
    }
  }
  if (agentStatusPopoverOpen.value) {
    const insideStatus =
      target &&
      ((agentStatusPopoverRef.value && agentStatusPopoverRef.value.contains(target)) ||
        (agentStatusAnchorEl && agentStatusAnchorEl.contains(target)))
    if (!insideStatus) {
      closeAgentStatusPopover()
    }
  }
}

function handleDocumentKeydown(ev: KeyboardEvent) {
  if (ev.key === 'Escape') {
    if (assignMenuOpen.value) {
      closeAssignMenu()
    }
    if (agentStatusPopoverOpen.value) {
      closeAgentStatusPopover()
    }
  }
}

const commentDetectedMention = computed(() => {
  const m = commentText.value.match(structuredMentionRe)
  return m ? m[1] : ''
})

const canSubmitComment = computed(() => {
  const task = activeTaskDetail.value?.task
  return !!task && !pendingComments.has(task.id) && !uploadingCommentAtts.value &&
    (!!commentText.value.trim() || commentAttachments.value.length > 0) &&
    !(commentDetectedMention.value && isTaskBusy(task.status))
})

const inboxCount = computed(
  () =>
    (summary.value.running_count ?? 0) +
    (summary.value.waiting_approval_count ?? 0) +
    (summary.value.in_review_count ?? 0),
)

const totalActiveCount = computed(
  () =>
    (summary.value.open_count ?? 0) +
    (summary.value.running_count ?? 0) +
    (summary.value.waiting_approval_count ?? 0) +
    (summary.value.in_review_count ?? 0),
)

const currentProject = computed(() =>
  activeView.value === 'project'
    ? projects.value.find((p) => p.id === selectedProjectId.value) ?? null
    : null,
)

const scopeTaskCounts = computed(() => {
  const counts = {
    open_group: 0,
    waiting_approval: 0,
    in_review: 0,
    running: 0,
    closed: 0,
    total: tasks.value.length,
  }
  for (const tk of tasks.value) {
    if (tk.status === 'closed') {
      counts.closed++
    } else {
      counts.open_group++
    }
    if (tk.status === 'waiting_approval') counts.waiting_approval++
    if (tk.status === 'in_review') counts.in_review++
    if (tk.status === 'running') counts.running++
  }
  return counts
})

const statusFilterTabs = computed(() => {
  const list: { value: AgentTaskStatusFilter; label: string; count: number }[] = [
    { value: 'open_group', label: t('agents.filterActive'), count: scopeTaskCounts.value.open_group },
  ]
  if (scopeTaskCounts.value.waiting_approval > 0 || statusFilter.value === 'waiting_approval') {
    list.push({
      value: 'waiting_approval',
      label: t('agents.filterApproval'),
      count: scopeTaskCounts.value.waiting_approval,
    })
  }
  list.push(
    { value: 'in_review', label: t('agents.filterReview'), count: scopeTaskCounts.value.in_review },
    { value: 'closed', label: t('agents.filterClosed'), count: scopeTaskCounts.value.closed },
    { value: '', label: t('agents.filterAll'), count: scopeTaskCounts.value.total },
  )
  return list
})

const waitingApprovalTasks = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return tasks.value.filter((tk) => {
    if (tk.status !== 'waiting_approval') return false
    if (!q) return true
    return (
      tk.title.toLowerCase().includes(q) ||
      tk.body.toLowerCase().includes(q) ||
      (tk.project_name ?? '').toLowerCase().includes(q)
    )
  })
})

const activeWorkTasks = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return tasks.value.filter((tk) => {
    if (tk.status !== 'running' && tk.status !== 'in_review') return false
    if (!q) return true
    return (
      tk.title.toLowerCase().includes(q) ||
      tk.body.toLowerCase().includes(q) ||
      (tk.project_name ?? '').toLowerCase().includes(q)
    )
  })
})

const filteredTasks = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return tasks.value.filter((tk) => {
    if (statusFilter.value === 'open_group' && tk.status === 'closed') return false
    if (
      statusFilter.value &&
      statusFilter.value !== 'open_group' &&
      tk.status !== statusFilter.value
    ) {
      return false
    }
    if (!q) return true
    return (
      tk.title.toLowerCase().includes(q) ||
      tk.body.toLowerCase().includes(q) ||
      (tk.project_name ?? '').toLowerCase().includes(q)
    )
  })
})

const diffLines = computed(() => (diffData.value?.diff ?? '').split('\n'))

function onHeaderSearchKeydown(ev: KeyboardEvent) {
  if (ev.key !== 'Enter') return
  if (activeTaskDetail.value) {
    closeTaskDetail()
  }
  if (activeView.value === 'overview' && searchQuery.value.trim()) {
    selectScope('all', 0)
  }
}

function jumpToAllWithFilter(filter: AgentTaskStatusFilter) {
  closeTaskDetail()
  statusFilter.value = filter
  workspace.setStatusFilter(filter)
  activeView.value = 'all'
  selectedProjectId.value = 0
  workspace.setScope('all', 0)
  void loadTasks()
}

function openProjectFromTask(projectId: number) {
  if (!projectId) return
  selectScope('project', projectId)
}

const currentUserNickname = computed(
  () => session.user?.display_name?.trim() || session.user?.username?.trim() || '我',
)

function userCommentAuthorLabel(author?: string) {
  const trimmed = (author || '').trim()
  const name =
    trimmed && trimmed !== 'user' && trimmed !== 'owner' && trimmed !== 'admin'
      ? trimmed
      : currentUserNickname.value
  return name.startsWith('@') ? name : `@${name}`
}

function profileDisplayName(slug: string, fallbackName?: string) {
  const prof = profiles.value.find((p) => p.slug === slug)
  if (prof) return `@${prof.name}`
  if (fallbackName) return `@${fallbackName}`
  return `@${slug}`
}

function attachmentsForFloor(entryId: number) {
  return (activeTaskDetail.value?.attachments ?? []).filter((a) => a.entry_id === entryId)
}

async function uploadFilesTo(
  files: File[],
  targetList: AgentAttachment[],
  setLoading: (v: boolean) => void,
) {
  setLoading(true)
  try {
    for (const file of files) {
      const fd = new FormData()
      fd.append('file', file)
      const resp = await fetch('/api/v1/agents/attachments', {
        method: 'POST',
        body: fd,
        credentials: 'same-origin',
      })
      if (!resp.ok) {
        let msg = `上传 ${file.name} 失败`
        try {
          const j = (await resp.json()) as { detail?: string }
          if (j.detail) msg = j.detail
        } catch {
          // ignore
        }
        toast.error(msg)
        continue
      }
      const att = (await resp.json()) as AgentAttachment
      targetList.push(att)
    }
  } finally {
    setLoading(false)
  }
}

function removeAttachmentFrom(targetList: AgentAttachment[], id: number) {
  const idx = targetList.findIndex((a) => a.id === id)
  if (idx >= 0) targetList.splice(idx, 1)
}

async function loadStatus() {
  const { data } = await apiClient.GET('/api/v1/agents/status')
  if (data) {
    featureEnabled.value = Boolean(data.enabled)
    enableCommand.value = data.enable_command || 'sudo mingyue feature enable agents'
    profiles.value = data.profiles ?? []
    engines.value = data.agents ?? []
    if (data.summary) summary.value = data.summary
    if (data.settings?.default_projects_dir !== undefined) {
      defaultProjectsDir.value = data.settings.default_projects_dir ?? ''
    }
    if (data.settings?.default_approval_mode) {
      defaultApprovalMode.value = data.settings.default_approval_mode
    }
  }
  statusLoaded.value = true
}

async function loadProjects() {
  const { data } = await apiClient.GET('/api/v1/agents/projects')
  if (data) {
    projects.value = data.projects ?? []
  }
}

async function loadPendingApprovalDetails(list: AgentTask[]) {
  const waiting = list.filter((tk) => tk.status === 'waiting_approval').slice(0, 6)
  const validIds = new Set(waiting.map((tk) => tk.id))
  for (const key of Object.keys(pendingApprovalsByTask)) {
    const id = Number(key)
    if (!validIds.has(id)) {
      delete pendingApprovalsByTask[id]
    }
  }
  await Promise.all(
    waiting.map(async (tk) => {
      const { data } = await apiClient.GET('/api/v1/agents/tasks/{id}', {
        params: { path: { id: tk.id } },
      })
      if (data) {
        pendingApprovalsByTask[tk.id] = data.pending_approvals ?? []
      }
    }),
  )
}

async function loadTasks() {
  const request = ++tasksRequest
  const query: { project_id?: number; status?: string; inbox?: boolean } = {}
  if (activeView.value === 'overview') {
    query.inbox = true
  } else if (activeView.value === 'project' && selectedProjectId.value > 0) {
    query.project_id = selectedProjectId.value
  }
  const { data } = await apiClient.GET('/api/v1/agents/tasks', { params: { query } })
  if (data && request === tasksRequest) {
    tasks.value = data.tasks ?? []
    if (data.summary) summary.value = data.summary
    if (activeView.value === 'overview') {
      void loadPendingApprovalDetails(tasks.value)
    }
  }
}

async function refreshCurrentView() {
  refreshing.value = true
  try {
    await loadStatus()
    if (!featureEnabled.value) return
    await Promise.all([loadProjects(), loadTasks()])
    if (activeTaskDetail.value) {
      await openTaskDetail(activeTaskDetail.value.task.id, { keepStream: true, scrollMode: 'preserve' })
    }
  } finally {
    refreshing.value = false
  }
}

useAppHeader({
  refresh: {
    handler: () => refreshCurrentView(),
    loading: refreshing,
  },
})

function resolveRequestedTaskId(): number {
  if (!inAppModal) {
    const queryTaskId = Number(route.query.task || 0)
    if (Number.isInteger(queryTaskId) && queryTaskId > 0) {
      return queryTaskId
    }
  }
  return workspace.activeTaskId
}

async function loadAll(restoreWorkspace = false) {
  const request = detailRequest
  await loadStatus()
  if (featureEnabled.value) {
    await loadProjects()
    if (
      activeView.value === 'project' &&
      selectedProjectId.value > 0 &&
      !projects.value.some((p) => p.id === selectedProjectId.value)
    ) {
      activeView.value = 'overview'
      selectedProjectId.value = 0
      workspace.setScope('overview', 0)
    }
    await loadTasks()
    const targetTaskId = restoreWorkspace && request === detailRequest ? resolveRequestedTaskId() : 0
    if (targetTaskId > 0) {
      const fromQuery = !inAppModal && Number(route.query.task || 0) === targetTaskId
      workspace.setActiveTask(targetTaskId)
      await openTaskDetail(targetTaskId, { scrollMode: fromQuery ? 'top' : 'restore' })
    }
  }
}

watch(
  () => route.query.task,
  (val) => {
    if (inAppModal || !featureEnabled.value) return
    const nextId = Number(val || 0)
    if (Number.isInteger(nextId) && nextId > 0 && nextId !== activeTaskDetail.value?.task.id) {
      workspace.setActiveTask(nextId)
      void openTaskDetail(nextId, { scrollMode: 'top' })
    }
  },
)

watch(
  () => workspace.activeTaskId,
  (nextId) => {
    if (!inAppModal || !featureEnabled.value) return
    if (nextId > 0 && nextId !== activeTaskDetail.value?.task.id) {
      void openTaskDetail(nextId, { scrollMode: 'top' })
    }
  },
)

function selectScope(view: AgentWorkspaceView, projectId: number) {
  mobileSidebarOpen.value = false
  closeTaskDetail()
  activeView.value = view
  selectedProjectId.value = projectId
  workspace.setScope(view, projectId)
  void loadTasks()
}

function setStatusFilter(val: AgentTaskStatusFilter) {
  statusFilter.value = val
  workspace.setStatusFilter(val)
}

function saveActiveCommentDraft() {
  const currentTaskId = activeTaskDetail.value?.task.id
  if (!currentTaskId) return
  workspace.saveDraft(currentTaskId, {
    text: commentText.value,
    approvalMode: commentApprovalMode.value,
    attachments: commentAttachments.value,
  })
}

function persistCurrentWorkspaceState() {
  workspace.setScope(activeView.value, selectedProjectId.value)
  workspace.setStatusFilter(statusFilter.value)
  workspace.searchQuery = searchQuery.value
  workspace.setActiveTask(activeTaskDetail.value?.task.id ?? 0)
  if (taskPaneRef.value) {
    workspace.setScrollTop(taskPaneRef.value.scrollTop)
  }
  saveActiveCommentDraft()
}

function getParentDir(filePath: string): string {
  const trimmed = filePath.trim()
  if (!trimmed) return '/'
  if (/^[a-zA-Z]:\\/.test(trimmed)) {
    const idx = trimmed.lastIndexOf('\\')
    return idx > 2 ? trimmed.slice(0, idx) : trimmed.slice(0, 3)
  }
  const normalized = trimmed.replace(/\/+$/, '')
  const idx = normalized.lastIndexOf('/')
  if (idx <= 0) return '/'
  return normalized.slice(0, idx)
}

function buildFilesReturnContext() {
  const activeTask = activeTaskDetail.value?.task
  return {
    path: '/apps/agents',
    label: activeTask
      ? t('agents.returnToTask', { seq: activeTask.seq_no })
      : t('agents.returnToAgents'),
    inModal: inAppModal,
  }
}

function openProjectInFiles(workDir?: string) {
  const dir = workDir?.trim()
  if (!dir) return
  persistCurrentWorkspaceState()
  portal.openFilesAt(
    {
      dir,
      returnTo: buildFilesReturnContext(),
    },
    router,
  )
}

function openFileInFiles(filePath?: string) {
  const target = filePath?.trim()
  if (!target) return
  filePreviewModal.open = false
  persistCurrentWorkspaceState()
  const dir = getParentDir(target) || activeTaskDetail.value?.task.work_dir || '/'
  portal.openFilesAt(
    {
      dir,
      filePath: target,
      returnTo: buildFilesReturnContext(),
    },
    router,
  )
}

function disconnectTaskStream() {
  if (taskStream) {
    taskStream.close()
    taskStream = null
  }
}

function resetLiveState(entryId = 0) {
  liveState.entryId = entryId
  liveState.text = ''
  liveState.reasoning = ''
  liveState.steps = []
}

async function openTaskDetail(
  taskId: number,
  options?: { keepStream?: boolean; scrollMode?: 'top' | 'preserve' | 'bottom' | 'restore' },
) {
  if (options?.keepStream && detailTarget !== taskId) return
  const request = ++detailRequest
  detailTarget = taskId
  const isSameTask = activeTaskDetail.value?.task.id === taskId
  const keepStream = options?.keepStream ?? false
  const scrollMode = options?.scrollMode ?? (isSameTask ? 'preserve' : 'top')
  const savedScrollTop =
    scrollMode === 'restore'
      ? workspace.taskPaneScrollTop
      : scrollMode === 'preserve'
        ? (taskPaneRef.value?.scrollTop ?? 0)
        : 0

  closeAssignMenu()
  if (!keepStream) {
    saveActiveCommentDraft()
    disconnectTaskStream()
    resetLiveState()
    if (!isSameTask) {
      editingTaskBody.value = false
    }
    if (scrollMode === 'top') {
      if (taskPaneRef.value) {
        taskPaneRef.value.scrollTop = 0
      }
      taskPaneScrolled.value = false
    }
  }
  const { data, error } = await apiClient.GET('/api/v1/agents/tasks/{id}', {
    params: { path: { id: taskId } },
  })
  if (request !== detailRequest) return
  if (error || !data) {
    detailTarget = activeTaskDetail.value?.task.id ?? 0
    if (scrollMode === 'restore') {
      workspace.setActiveTask(0)
    } else {
      toast.error('加载任务详情失败')
    }
    return
  }
  if (!isSameTask) saveActiveCommentDraft()
  activeTaskDetail.value = {
    task: data.task,
    entries: data.entries ?? [],
    attachments: data.attachments ?? [],
    sessions: data.sessions ?? [],
    pending_approvals: data.pending_approvals ?? [],
  }
  workspace.setActiveTask(taskId)

  if (!keepStream && !isSameTask) {
    const draft = workspace.getDraft(taskId)
    commentText.value = draft?.text ?? ''
    commentApprovalMode.value = draft?.approvalMode ?? ''
    commentAttachments.value = draft ? [...draft.attachments] : []
  }

  const runningEntry = (data.entries ?? []).find(
    (e) => e.kind === 'agent_reply' && isEntryRunning(e),
  )
  if (runningEntry) {
    if (!keepStream || liveState.entryId !== runningEntry.id) {
      connectTaskStream(taskId, runningEntry.id)
    }
  } else {
    disconnectTaskStream()
  }

  if (scrollMode === 'bottom') {
    await nextTick()
    if (request !== detailRequest) return
    if (taskPaneRef.value) {
      taskPaneRef.value.scrollTo({
        top: taskPaneRef.value.scrollHeight,
        behavior: 'smooth',
      })
      handleTaskPaneScroll()
    }
  } else if (scrollMode === 'restore' || scrollMode === 'preserve') {
    await nextTick()
    if (request !== detailRequest) return
    if (taskPaneRef.value) {
      taskPaneRef.value.scrollTop = savedScrollTop
      handleTaskPaneScroll()
    }
  }
}

function closeTaskDetail() {
  ++detailRequest
  detailTarget = 0
  closeAssignMenu()
  saveActiveCommentDraft()
  disconnectTaskStream()
  resetLiveState()
  editingTaskBody.value = false
  activeTaskDetail.value = null
  workspace.setActiveTask(0)
  if (taskPaneRef.value) {
    taskPaneRef.value.scrollTop = 0
  }
  taskPaneScrolled.value = false
}

function connectTaskStream(taskId: number, entryId: number) {
  disconnectTaskStream()
  resetLiveState(entryId)
  const src = new EventSource(`/api/v1/agents/tasks/${taskId}/stream`)
  taskStream = src

  src.addEventListener('agent.event', (rawEv) => {
    if (taskStream !== src || detailTarget !== taskId) return
    try {
      const ev = JSON.parse((rawEv as MessageEvent).data) as AgentEvent
      if (ev.entry_id && liveState.entryId && ev.entry_id !== liveState.entryId) {
        return
      }
      if (ev.type === 'text_delta' && ev.text) {
        liveState.text += ev.text
      } else if (ev.type === 'reasoning_delta' && ev.text) {
        liveState.reasoning += ev.text
      } else if (ev.type === 'item_started' || ev.type === 'item_completed') {
        const key = ev.item_id || `step-${ev.seq}`
        const existing = liveState.steps.find((s) => s.item_id === key)
        if (existing) {
          if (ev.status) existing.status = ev.status
          if (ev.title) existing.title = ev.title
        } else {
          liveState.steps.push({
            item_id: key,
            kind: ev.item_kind || '',
            title: ev.title || ev.command || ev.item_kind || '',
            command: ev.command,
            status: ev.status || (ev.type === 'item_started' ? 'running' : 'completed'),
          })
        }
      } else if (ev.type === 'approval_request' && ev.approval && activeTaskDetail.value) {
        const exists = activeTaskDetail.value.pending_approvals.some(
          (a) => a.approval_id === ev.approval?.approval_id,
        )
        if (!exists) {
          activeTaskDetail.value.pending_approvals.push(ev.approval)
        }
        activeTaskDetail.value.task.status = 'waiting_approval'
      } else if (ev.type === 'approval_resolved' && ev.approval && activeTaskDetail.value) {
        activeTaskDetail.value.pending_approvals = activeTaskDetail.value.pending_approvals.filter(
          (a) => a.approval_id !== ev.approval?.approval_id,
        )
      } else if (
        ev.type === 'status' &&
        (ev.status === 'completed' || ev.status === 'failed' || ev.status === 'cancelled')
      ) {
        disconnectTaskStream()
        void openTaskDetail(taskId, { keepStream: false, scrollMode: 'preserve' })
        void loadTasks()
        void loadProjects()
      }
    } catch {
      // ignore malformed event
    }
  })
}

function sanitizeProjectDirName(raw: string): string {
  return raw
    .trim()
    .replace(/\s+/g, '-')
    .replace(/[\\/:*?"<>|~`!@#$%^&()+=[\]{};,'’“”！？，。、：；（）【】《》]+/g, '')
    .replace(/-+/g, '-')
    .replace(/^[-.]+|[-.]+$/g, '')
}

function joinDirPath(base: string, child: string): string {
  const cleanBase = base.trim().replace(/[\\/]+$/, '')
  if (!cleanBase) return child
  if (!child) return cleanBase
  const sep = cleanBase.includes('\\') && !cleanBase.includes('/') ? '\\' : '/'
  return `${cleanBase}${sep}${child}`
}

function onProjectNameInput() {
  if (editingProjectId.value || workDirManuallyEdited.value) return
  const base = defaultProjectsDir.value.trim()
  if (!base) return
  const safeName = sanitizeProjectDirName(projectForm.name)
  projectForm.work_dir = safeName ? joinDirPath(base, safeName) : base
}

function onProjectWorkDirManualChange(val: string) {
  projectForm.work_dir = val
  workDirManuallyEdited.value = true
}

function openProjectModal(proj?: AgentProject) {
  if (proj) {
    editingProjectId.value = proj.id
    workDirManuallyEdited.value = true
    projectForm.name = proj.name
    projectForm.description = proj.description
    projectForm.work_dir = proj.work_dir
    projectForm.default_agent = proj.default_agent || 'codex'
    projectForm.default_approval_mode = proj.default_approval_mode || 'approval'
  } else {
    editingProjectId.value = 0
    workDirManuallyEdited.value = false
    projectForm.name = ''
    projectForm.description = ''
    projectForm.work_dir = defaultProjectsDir.value.trim()
    projectForm.default_agent = 'codex'
    projectForm.default_approval_mode = defaultApprovalMode.value || 'approval'
  }
  projectModalOpen.value = true
}

async function saveProject() {
  savingProject.value = true
  try {
    const body = {
      name: projectForm.name,
      description: projectForm.description,
      work_dir: projectForm.work_dir,
      default_agent: projectForm.default_agent,
      default_approval_mode: projectForm.default_approval_mode,
    }
    const res = editingProjectId.value
      ? await apiClient.PUT('/api/v1/agents/projects/{id}', {
          params: { path: { id: editingProjectId.value } },
          body,
        })
      : await apiClient.POST('/api/v1/agents/projects', { body })

    if (res.error) {
      toast.error((res.error as { detail?: string })?.detail || '保存项目失败')
      return
    }
    projectModalOpen.value = false
    toast.success('项目已保存')
    await loadProjects()
    if (!editingProjectId.value && res.data?.id) {
      selectScope('project', res.data.id)
    }
  } finally {
    savingProject.value = false
  }
}

async function toggleArchiveProject(proj: AgentProject, archived: boolean) {
  const { error } = await apiClient.POST('/api/v1/agents/projects/{id}/archive', {
    params: { path: { id: proj.id } },
    body: { archived },
  })
  if (error) {
    toast.error(archived ? '归档项目失败' : '取消归档失败')
    return
  }
  toast.success(archived ? `已归档项目「${proj.name}」` : `已恢复项目「${proj.name}」`)
  if (archived && selectedProjectId.value === proj.id) {
    selectScope('overview', 0)
  }
  await loadProjects()
}

async function confirmDeleteProject(proj: AgentProject) {
  if (!window.confirm(t('agents.deleteProjectConfirm', { name: proj.name }))) return
  const { error } = await apiClient.DELETE('/api/v1/agents/projects/{id}', {
    params: { path: { id: proj.id } },
  })
  if (error) {
    toast.error('删除项目失败')
    return
  }
  if (selectedProjectId.value === proj.id) {
    selectScope('overview', 0)
  }
  await Promise.all([loadProjects(), loadTasks()])
}

function openTaskModal() {
  taskForm.project_id = currentProject.value?.id || activeProjects.value[0]?.id || projects.value[0]?.id || 0
  taskForm.title = ''
  taskForm.body = ''
  taskForm.approval_mode = ''
  taskForm.dispatch_agent = ''
  newTaskAttachments.value = []
  taskModalOpen.value = true
}

function canDispatch(slug?: string) {
  const profile = unavailableProfiles.value.find((p) => p.slug === slug)
  if (!profile) return true
  toast.error(engineIssue(profile))
  return false
}

async function submitNewTask() {
  if (!canDispatch(taskForm.dispatch_agent || taskForm.body.match(structuredMentionRe)?.[1])) return
  creatingTask.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/agents/tasks', {
      body: {
        project_id: taskForm.project_id,
        title: taskForm.title,
        body: taskForm.body,
        approval_mode: taskForm.approval_mode || undefined,
        dispatch_agent: taskForm.dispatch_agent || undefined,
        attachment_ids: newTaskAttachments.value.map((a) => a.id),
      },
    })
    if (error || !data) {
      toast.error((error as { detail?: string })?.detail || '创建任务失败')
      return
    }
    taskModalOpen.value = false
    newTaskAttachments.value = []
    if (data.dispatch_error) {
      toast.error(`任务已创建，但派发失败：${data.dispatch_error}`)
    } else if (data.entry) {
      toast.success('任务已创建并开始执行')
    } else {
      toast.success('任务草稿已创建，随时可编辑或 @Agent 开始处理')
    }
    await Promise.all([loadProjects(), loadTasks()])
    await openTaskDetail(data.task.id)
  } finally {
    creatingTask.value = false
  }
}

function startEditTaskBody() {
  if (!activeTaskDetail.value) return
  editTaskForm.title = activeTaskDetail.value.task.title
  editTaskForm.body = activeTaskDetail.value.task.body
  editTaskForm.approval_mode = activeTaskDetail.value.task.approval_mode || 'approval'
  editTaskAttachments.value = []
  editingTaskBody.value = true
}

async function saveTaskBodyEdit() {
  if (!activeTaskDetail.value) return
  const taskId = activeTaskDetail.value.task.id
  savingTaskEdit.value = true
  try {
    const { error } = await apiClient.PUT('/api/v1/agents/tasks/{id}', {
      params: { path: { id: activeTaskDetail.value.task.id } },
      body: {
        title: editTaskForm.title,
        body: editTaskForm.body,
        approval_mode: editTaskForm.approval_mode,
        attachment_ids: editTaskAttachments.value.map((a) => a.id),
      },
    })
    if (error) {
      toast.error((error as { detail?: string })?.detail || '更新任务失败')
      return
    }
    if (detailTarget !== taskId || activeTaskDetail.value?.task.id !== taskId) return
    editingTaskBody.value = false
    editTaskAttachments.value = []
    toast.success('任务内容已更新')
    await openTaskDetail(activeTaskDetail.value.task.id, { keepStream: true, scrollMode: 'preserve' })
    await loadTasks()
  } finally {
    savingTaskEdit.value = false
  }
}

async function submitComment() {
  const taskId = activeTaskDetail.value?.task.id
  if (!taskId || taskId !== detailTarget || !canSubmitComment.value || !canDispatch(commentDetectedMention.value)) return
  const text = commentText.value
  const mode = commentApprovalMode.value
  const ids = commentAttachments.value.map((a) => a.id)
  const unchanged = (draft: string, approval: string, attachments: AgentAttachment[]) =>
    draft === text && approval === mode && ids.length === attachments.length &&
    attachments.every((a, i) => a.id === ids[i])

  pendingComments.add(taskId)
  try {
    const { data, error } = await apiClient.POST('/api/v1/agents/tasks/{id}/comments', {
      params: { path: { id: taskId } },
      body: { content: text.trim(), approval_mode: mode || undefined, attachment_ids: ids },
    })
    if (error || !data) {
      toast.error((error as { detail?: string })?.detail || '提交评论失败')
      return
    }
    const stored = workspace.getDraft(taskId)
    if (stored && unchanged(stored.text, stored.approvalMode, stored.attachments)) workspace.clearDraft(taskId)
    if (data.dispatch_error) toast.error(`评论已保存，但派发失败：${data.dispatch_error}`)
    if (activeTaskDetail.value?.task.id === taskId) {
      if (unchanged(commentText.value, commentApprovalMode.value, commentAttachments.value)) {
        commentText.value = ''
        commentAttachments.value = []
      }
      if (detailTarget === taskId) await openTaskDetail(taskId, { scrollMode: 'bottom' })
    }
    await loadTasks()
  } finally {
    pendingComments.delete(taskId)
  }
}

async function dispatchLatestToAgent(agentSlug: string) {
  if (!activeTaskDetail.value || dispatchingLatest.value || !canDispatch(agentSlug)) return
  closeAssignMenu()
  const taskId = activeTaskDetail.value.task.id
  dispatchingLatest.value = true
  try {
    const { error } = await apiClient.POST('/api/v1/agents/tasks/{id}/dispatch', {
      params: { path: { id: taskId } },
      body: {
        agent_id: agentSlug,
        approval_mode: commentApprovalMode.value || undefined,
      },
    })
    if (error) {
      toast.error((error as { detail?: string })?.detail || '指派 Agent 失败')
      return
    }
    toast.success(`已指派给 ${profileDisplayName(agentSlug)} 开始处理`)
    if (detailTarget === taskId) await openTaskDetail(taskId, { keepStream: false, scrollMode: 'bottom' })
    await loadTasks()
  } finally {
    dispatchingLatest.value = false
  }
}

function approvalChoices(request: ApprovalRequest) {
  if (request.options?.length) {
    return [
      ...request.options.map((option) => ({
        decision: 'acp:' + option.optionId,
        name: option.name,
        style: option.kind.startsWith('reject') ? 'btn-danger' : option.kind === 'allow_once' ? 'btn-primary' : 'btn-soft',
      })),
      { decision: 'cancel', name: t('common.cancel'), style: 'btn-soft' },
    ]
  }
  return [
    { decision: 'accept', name: t('agents.approveOnce'), style: 'btn-primary' },
    { decision: 'acceptForSession', name: t('agents.approveSession'), style: 'btn-soft' },
    { decision: 'decline', name: t('agents.decline'), style: 'btn-danger' },
  ]
}

async function respondApproval(taskId: number, approvalId: string, decision: string) {
  submittingApprovalId.value = approvalId
  try {
    const { error } = await apiClient.POST('/api/v1/agents/tasks/{id}/approvals/{approvalId}', {
      params: { path: { id: taskId, approvalId } },
      body: { decision },
    })
    if (error) {
      toast.error((error as { detail?: string })?.detail || '提交审批决策失败')
      return
    }
    if (activeTaskDetail.value && activeTaskDetail.value.task.id === taskId) {
      activeTaskDetail.value.pending_approvals = activeTaskDetail.value.pending_approvals.filter(
        (a) => a.approval_id !== approvalId,
      )
    }
    if (pendingApprovalsByTask[taskId]) {
      pendingApprovalsByTask[taskId] = pendingApprovalsByTask[taskId].filter(
        (a) => a.approval_id !== approvalId,
      )
    }
    toast.success(decision === 'decline' ? '已拒绝该操作' : '已提交审批决策')
    await Promise.all([loadProjects(), loadTasks()])
  } finally {
    submittingApprovalId.value = ''
  }
}

async function cancelActiveRun(taskId: number) {
  const { error } = await apiClient.POST('/api/v1/agents/tasks/{id}/cancel', {
    params: { path: { id: taskId } },
  })
  if (error) {
    toast.error('停止任务失败')
    return
  }
  toast.success('已发送中止指令')
}

async function toggleCloseTask(task: AgentTask, nextStatus: 'closed' | 'open') {
  const { error } = await apiClient.POST('/api/v1/agents/tasks/{id}/status', {
    params: { path: { id: task.id } },
    body: { status: nextStatus },
  })
  if (error) {
    toast.error('更新任务状态失败')
    return
  }
  await openTaskDetail(task.id, { keepStream: true, scrollMode: 'preserve' })
  await Promise.all([loadProjects(), loadTasks()])
}

async function confirmDeleteTask(task: AgentTask) {
  if (!window.confirm(t('agents.deleteTaskConfirm', { seq: task.seq_no, title: task.title }))) return
  const { error } = await apiClient.DELETE('/api/v1/agents/tasks/{id}', {
    params: { path: { id: task.id } },
  })
  if (error) {
    toast.error('删除任务失败')
    return
  }
  if (detailTarget === task.id) closeTaskDetail()
  workspace.clearDraft(task.id)
  await Promise.all([loadProjects(), loadTasks()])
}

async function openDiffModal(taskId: number) {
  diffModalOpen.value = true
  loadingDiff.value = true
  diffData.value = null
  try {
    const { data } = await apiClient.GET('/api/v1/agents/tasks/{id}/diff', {
      params: { path: { id: taskId } },
    })
    diffData.value = data ?? null
  } finally {
    loadingDiff.value = false
  }
}

async function openWorkspaceFile(payload: { path: string; label: string }) {
  const lower = payload.path.toLowerCase()
  const isImage = /\.(png|jpe?g|gif|webp|bmp|svg)$/.test(lower)
  const isMarkdown = /\.(md|markdown|mdx)$/.test(lower)
  filePreviewModal.open = true
  filePreviewModal.path = payload.path
  filePreviewModal.label = payload.label || payload.path.split('/').pop() || payload.path
  filePreviewModal.content = ''
  filePreviewModal.error = ''
  filePreviewModal.isImage = isImage
  filePreviewModal.isMarkdown = isMarkdown

  if (isImage) {
    filePreviewModal.loading = false
    return
  }

  filePreviewModal.loading = true
  try {
    const resp = await fetch(`/api/v1/files/raw?path=${encodeURIComponent(payload.path)}`, {
      credentials: 'same-origin',
    })
    if (!resp.ok) {
      let msg = `无法读取文件 (${resp.status})`
      try {
        const j = (await resp.json()) as { detail?: string }
        if (j.detail) msg = j.detail
      } catch {
        // ignore
      }
      filePreviewModal.error = msg
      return
    }
    const text = await resp.text()
    filePreviewModal.content = text
  } catch {
    filePreviewModal.error = '读取文件内容失败'
  } finally {
    filePreviewModal.loading = false
  }
}

async function openEntryLogModal(entryId: number) {
  logModalOpen.value = true
  loadingLog.value = true
  entryLogEvents.value = []
  try {
    const { data } = await apiClient.GET('/api/v1/agents/entries/{entryId}/events', {
      params: { path: { entryId }, query: { limit: 1000 } },
    })
    entryLogEvents.value = data?.events ?? []
  } finally {
    loadingLog.value = false
  }
}

function isTaskBusy(status: string) {
  return status === 'running' || status === 'waiting_approval'
}

function isEntryRunning(entry: AgentTaskEntry) {
  return entry.run_status === 'running' || entry.run_status === 'waiting_approval'
}

function pendingApprovalsForEntry(entryId: number) {
  return (activeTaskDetail.value?.pending_approvals ?? []).filter(
    (a) => !a.entry_id || a.entry_id === entryId,
  )
}

function parseSummary(entry: AgentTaskEntry): ParsedRunSummary {
  try {
    return JSON.parse(entry.summary_json || '{}') as ParsedRunSummary
  } catch {
    return {}
  }
}

function statusLabel(status: string) {
  switch (status) {
    case 'running':
      return t('agents.statusRunning')
    case 'waiting_approval':
      return t('agents.statusWaitingApproval')
    case 'in_review':
      return t('agents.statusInReview')
    case 'closed':
      return t('agents.statusClosed')
    default:
      return t('agents.statusOpen')
  }
}

function statusBadgeClass(status: string) {
  switch (status) {
    case 'running':
      return 'bg-violet-500/15 text-violet-400 ring-1 ring-violet-400/30'
    case 'waiting_approval':
      return 'bg-amber-500/15 text-amber-400 ring-1 ring-amber-400/30'
    case 'in_review':
      return 'bg-emerald-500/15 text-emerald-400 ring-1 ring-emerald-400/30'
    case 'closed':
      return 'bg-zinc-500/15 text-zinc-400 ring-1 ring-zinc-400/20'
    default:
      return 'bg-sky-500/15 text-sky-400 ring-1 ring-sky-400/30'
  }
}

function statusDotClass(status: string) {
  switch (status) {
    case 'running':
      return 'bg-violet-400 animate-pulse'
    case 'waiting_approval':
      return 'bg-amber-400 animate-pulse'
    case 'in_review':
      return 'bg-emerald-400'
    case 'closed':
      return 'bg-zinc-500'
    default:
      return 'bg-sky-400'
  }
}

function runStatusLabel(st: string) {
  switch (st) {
    case 'running':
      return t('agents.statusRunning')
    case 'waiting_approval':
      return t('agents.statusWaitingApproval')
    case 'completed':
      return '已完成'
    case 'failed':
      return '执行失败'
    case 'cancelled':
      return '已中止'
    case 'interrupted':
      return '服务重启中断'
    default:
      return st
  }
}

function runStatusBadgeClass(st: string) {
  switch (st) {
    case 'running':
      return 'bg-violet-500/15 text-violet-400'
    case 'waiting_approval':
      return 'bg-amber-500/15 text-amber-400'
    case 'completed':
      return 'bg-emerald-500/15 text-emerald-400'
    case 'failed':
      return 'bg-rose-500/15 text-rose-400'
    default:
      return 'bg-zinc-500/12 text-zinc-400'
  }
}

function entryCardBorderClass(entry: AgentTaskEntry) {
  if (entry.run_status === 'waiting_approval') return 'border-amber-400/40'
  if (entry.run_status === 'running') return 'border-violet-400/35'
  if (entry.kind === 'agent_reply') return 'border-[var(--canvas-border)]'
  return 'border-sky-400/20'
}

function diffLineClass(line: string) {
  if (line.startsWith('+++') || line.startsWith('---')) return 'text-zinc-400 font-semibold'
  if (line.startsWith('@@')) return 'text-sky-300 bg-sky-500/10 px-1'
  if (line.startsWith('+')) return 'text-emerald-300 bg-emerald-500/10 px-1'
  if (line.startsWith('-')) return 'text-rose-300 bg-rose-500/10 px-1'
  return 'text-zinc-300'
}

function formatDuration(ms?: number) {
  if (!ms) return ''
  if (ms < 1000) return `${ms}ms`
  const sec = Math.round(ms / 1000)
  if (sec < 60) return `${sec}s`
  return `${Math.floor(sec / 60)}m ${sec % 60}s`
}

function formatSize(bytes?: number) {
  if (!bytes) return '0 B'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

function formatTime(raw?: string) {
  if (!raw) return ''
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw
  return d.toLocaleString()
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    toast.success(t('common.copied'))
  } catch {
    toast.error(t('common.copyFailedManual', { text }))
  }
}

watch(
  () => telemetry.featuresTick,
  () => {
    void loadAll()
  },
)

watch(
  () => telemetry.agentsTick,
  () => {
    if (!featureEnabled.value) return
    void loadProjects()
    void loadTasks()
    if (activeTaskDetail.value && !isTaskBusy(activeTaskDetail.value.task.status)) {
      void openTaskDetail(activeTaskDetail.value.task.id, { keepStream: true, scrollMode: 'preserve' })
    }
  },
)

function handleTaskPaneScroll() {
  const pane = taskPaneRef.value
  if (pane) {
    workspace.setScrollTop(pane.scrollTop)
    taskPaneScrolled.value = pane.scrollTop > 16
  }
}

watch(searchQuery, (val) => {
  workspace.searchQuery = val
})

onMounted(() => {
  void loadAll(true)
  document.addEventListener('mousedown', handleDocumentPointerDown)
  document.addEventListener('keydown', handleDocumentKeydown)
})

onUnmounted(() => {
  ++detailRequest
  ++tasksRequest
  detailTarget = 0
  persistCurrentWorkspaceState()
  disconnectTaskStream()
  document.removeEventListener('mousedown', handleDocumentPointerDown)
  document.removeEventListener('keydown', handleDocumentKeydown)
})
</script>
