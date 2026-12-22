<template>
  <div class="space-y-4">
    <!-- 未解锁门禁提示 -->
    <section
      v-if="statusLoaded && !featureEnabled"
      class="fluent-acrylic rounded-2xl p-6 sm:p-8 max-w-2xl mx-auto text-center space-y-4 border border-violet-400/20"
    >
      <div class="w-14 h-14 rounded-2xl bg-violet-500/15 text-violet-300 ring-1 ring-violet-400/30 mx-auto flex items-center justify-center">
        <Bot class="w-7 h-7" />
      </div>
      <div class="space-y-1.5">
        <h2 class="text-lg font-semibold text-white">{{ t('agents.lockedTitle') }}</h2>
        <p class="text-sm text-zinc-300 leading-relaxed">{{ t('agents.lockedDesc') }}</p>
      </div>
      <div class="flex items-center justify-between gap-2 rounded-xl bg-[#0b0d14] border border-white/10 px-4 py-2.5 text-left">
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
      </div>
    </section>

    <!-- 已解锁主工作台 -->
    <div v-else class="grid grid-cols-1 lg:grid-cols-12 gap-4 items-start">
      <!-- 左侧导航栏：收件箱 + 项目列表 + CLI 环境 -->
      <aside class="lg:col-span-3 space-y-3">
        <!-- 导航与收件箱 -->
        <section class="fluent-acrylic rounded-2xl p-3 space-y-1.5">
          <button
            type="button"
            class="w-full flex items-center justify-between gap-2 px-3 py-2 rounded-xl text-sm transition-colors cursor-pointer"
            :class="activeView === 'inbox' ? 'bg-violet-500/20 text-white ring-1 ring-violet-400/30' : 'text-zinc-300 hover:bg-white/8'"
            @click="selectScope('inbox', 0)"
          >
            <span class="inline-flex items-center gap-2 font-medium">
              <Inbox class="w-4 h-4 text-violet-300" />
              <span>{{ t('agents.inbox') }}</span>
            </span>
            <span
              v-if="inboxCount > 0"
              class="px-2 py-0.5 rounded-full text-[11px] font-mono font-semibold"
              :class="summary.waiting_approval_count > 0 ? 'bg-amber-500/25 text-amber-200' : 'bg-violet-500/25 text-violet-200'"
            >
              {{ inboxCount }}
            </span>
          </button>

          <button
            type="button"
            class="w-full flex items-center justify-between gap-2 px-3 py-2 rounded-xl text-sm transition-colors cursor-pointer"
            :class="activeView === 'all' ? 'bg-white/12 text-white ring-1 ring-white/15' : 'text-zinc-300 hover:bg-white/8'"
            @click="selectScope('all', 0)"
          >
            <span class="inline-flex items-center gap-2 font-medium">
              <ListTodo class="w-4 h-4 text-sky-300" />
              <span>{{ t('agents.allTasks') }}</span>
            </span>
            <span class="text-xs font-mono text-zinc-400">{{ totalActiveCount }}</span>
          </button>
        </section>

        <!-- 项目工作区 -->
        <section class="fluent-acrylic rounded-2xl p-3 space-y-2">
          <div class="flex items-center justify-between px-1">
            <span class="text-xs font-semibold uppercase tracking-wider text-zinc-400">
              {{ t('agents.projects') }}
            </span>
            <button
              type="button"
              class="btn-soft btn-xs"
              @click="openProjectModal()"
            >
              <Plus class="w-3.5 h-3.5" />
              <span>{{ t('agents.newProject') }}</span>
            </button>
          </div>

          <div v-if="projects.length === 0" class="rounded-xl bg-black/25 border border-white/6 p-3 text-xs text-zinc-400 leading-relaxed">
            {{ t('agents.emptyProjects') }}
          </div>

          <div v-else class="space-y-1">
            <div
              v-for="proj in projects"
              :key="proj.id"
              class="group flex items-center justify-between gap-1.5 px-2.5 py-2 rounded-xl text-sm transition-colors cursor-pointer"
              :class="activeView === 'project' && selectedProjectId === proj.id ? 'bg-white/14 text-white ring-1 ring-white/15' : 'text-zinc-300 hover:bg-white/8'"
              @click="selectScope('project', proj.id)"
            >
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-1.5">
                  <FolderGit2 class="w-3.5 h-3.5 text-amber-300 shrink-0" />
                  <span class="font-medium truncate">{{ proj.name }}</span>
                </div>
                <div class="text-[11px] font-mono text-zinc-500 truncate pl-5" :title="proj.work_dir">
                  {{ proj.work_dir }}
                </div>
              </div>

              <div class="flex items-center gap-1 shrink-0">
                <span
                  v-if="proj.running_task_count > 0"
                  class="w-2 h-2 rounded-full bg-violet-400 animate-pulse"
                  :title="t('agents.statusRunning')"
                />
                <span class="text-[11px] font-mono text-zinc-400 px-1">{{ proj.open_task_count }}</span>
                <button
                  type="button"
                  class="opacity-0 group-hover:opacity-100 p-1 rounded-lg hover:bg-white/12 text-zinc-400 hover:text-white transition-all"
                  :title="t('common.edit')"
                  @click.stop="openProjectModal(proj)"
                >
                  <Pencil class="w-3 h-3" />
                </button>
                <button
                  type="button"
                  class="opacity-0 group-hover:opacity-100 p-1 rounded-lg hover:bg-rose-500/20 text-zinc-400 hover:text-rose-300 transition-all"
                  :title="t('common.delete')"
                  @click.stop="confirmDeleteProject(proj)"
                >
                  <Trash2 class="w-3 h-3" />
                </button>
              </div>
            </div>
          </div>
        </section>

        <!-- 宿主机 CLI 环境状态卡 -->
        <section class="fluent-acrylic rounded-2xl p-3 space-y-2.5">
          <div class="flex items-center justify-between px-1">
            <span class="text-xs font-semibold uppercase tracking-wider text-zinc-400">
              {{ t('agents.envTitle') }}
            </span>
            <button type="button" class="btn-secondary btn-xs" @click="openSettingsModal()">
              <Settings2 class="w-3 h-3" />
              <span>{{ t('agents.settings') }}</span>
            </button>
          </div>

          <div class="space-y-1.5">
            <div
              v-for="ag in detectedAgents"
              :key="ag.id"
              class="rounded-xl bg-black/25 border border-white/6 px-2.5 py-2 space-y-1"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="text-xs font-medium text-white truncate">{{ ag.name }}</span>
                <span
                  v-if="ag.planned"
                  class="px-1.5 py-0.5 rounded-md text-[10px] bg-white/8 text-zinc-400 shrink-0"
                >
                  {{ t('agents.plannedBadge') }}
                </span>
                <span
                  v-else-if="ag.installed"
                  class="px-1.5 py-0.5 rounded-md text-[10px] bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/25 shrink-0"
                >
                  {{ t('agents.installed') }}
                </span>
                <span
                  v-else
                  class="px-1.5 py-0.5 rounded-md text-[10px] bg-amber-500/15 text-amber-300 ring-1 ring-amber-400/25 shrink-0"
                >
                  {{ t('agents.notInstalled') }}
                </span>
              </div>
              <div v-if="ag.version" class="text-[10px] font-mono text-zinc-400 truncate" :title="ag.binary_path">
                {{ ag.version }}
              </div>
              <div v-else-if="ag.error && !ag.planned" class="text-[10px] text-amber-300/80 leading-snug">
                {{ ag.error }}
              </div>
            </div>
          </div>

          <button
            type="button"
            class="w-full btn-secondary btn-xs justify-center"
            @click="router.push('/apps/terminal')"
          >
            <Terminal class="w-3.5 h-3.5" />
            <span>{{ t('agents.loginTerminal') }} (codex login)</span>
          </button>
        </section>
      </aside>

      <!-- 右侧主内容区：任务列表 OR 任务详情（GitHub Issue 风格） -->
      <section class="lg:col-span-9 space-y-4 min-w-0">
        <!-- ================= 任务详情视图 ================= -->
        <template v-if="activeTaskDetail">
          <!-- 顶部操作栏 -->
          <div class="fluent-acrylic rounded-2xl p-4 space-y-3">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div class="min-w-0 flex-1 space-y-1.5">
                <div class="flex flex-wrap items-center gap-2">
                  <button
                    type="button"
                    class="btn-secondary btn-xs"
                    @click="closeTaskDetail()"
                  >
                    <ArrowLeft class="w-3.5 h-3.5" />
                    <span>{{ t('common.back') }}</span>
                  </button>
                  <span class="font-mono text-xs text-zinc-400">#{{ activeTaskDetail.task.seq_no }}</span>
                  <span
                    class="px-2.5 py-0.5 rounded-full text-[11px] font-medium inline-flex items-center gap-1.5"
                    :class="statusBadgeClass(activeTaskDetail.task.status)"
                  >
                    <span class="w-1.5 h-1.5 rounded-full" :class="statusDotClass(activeTaskDetail.task.status)" />
                    {{ statusLabel(activeTaskDetail.task.status) }}
                  </span>
                  <span class="px-2 py-0.5 rounded-md text-[11px] bg-white/8 text-zinc-300 font-mono">
                    {{ activeTaskDetail.task.project_name }}
                  </span>
                  <span class="px-2 py-0.5 rounded-md text-[11px] bg-violet-500/15 text-violet-200">
                    {{ activeTaskDetail.task.approval_mode === 'unattended' ? t('agents.modeUnattended') : t('agents.modeApproval') }}
                  </span>
                </div>
                <h2 class="text-base sm:text-lg font-semibold text-white leading-snug">
                  {{ activeTaskDetail.task.title }}
                </h2>
                <div class="text-xs font-mono text-zinc-400 truncate">
                  {{ activeTaskDetail.task.work_dir }}
                </div>
              </div>

              <div class="flex flex-wrap items-center gap-2 shrink-0">
                <button
                  type="button"
                  class="btn-secondary btn-sm"
                  @click="openDiffModal(activeTaskDetail.task.id)"
                >
                  <FileDiff class="w-3.5 h-3.5" />
                  <span>{{ t('agents.viewDiff') }}</span>
                </button>
                <button
                  v-if="isTaskBusy(activeTaskDetail.task.status)"
                  type="button"
                  class="btn-danger btn-sm"
                  @click="cancelActiveRun(activeTaskDetail.task.id)"
                >
                  <Square class="w-3.5 h-3.5" />
                  <span>{{ t('agents.stopRun') }}</span>
                </button>
                <button
                  v-if="activeTaskDetail.task.status !== 'closed'"
                  type="button"
                  class="btn-soft btn-sm"
                  @click="toggleCloseTask(activeTaskDetail.task, 'closed')"
                >
                  <CheckCircle2 class="w-3.5 h-3.5" />
                  <span>{{ t('agents.closeTask') }}</span>
                </button>
                <button
                  v-else
                  type="button"
                  class="btn-secondary btn-sm"
                  @click="toggleCloseTask(activeTaskDetail.task, 'open')"
                >
                  <RotateCcw class="w-3.5 h-3.5" />
                  <span>{{ t('agents.reopenTask') }}</span>
                </button>
                <button
                  type="button"
                  class="btn-secondary btn-icon-sm text-zinc-400 hover:text-rose-300"
                  :title="t('common.delete')"
                  @click="confirmDeleteTask(activeTaskDetail.task)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>

          <!-- 1 楼：原始需求卡片 -->
          <article class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-2.5 border border-white/10">
            <div class="flex items-center justify-between text-xs text-zinc-400">
              <span class="font-medium text-zinc-200 inline-flex items-center gap-1.5">
                <User class="w-3.5 h-3.5 text-sky-300" />
                <span>#1 · 原始需求</span>
              </span>
              <span>{{ formatTime(activeTaskDetail.task.created_at) }}</span>
            </div>
            <div class="text-sm text-zinc-100 whitespace-pre-wrap leading-relaxed">
              {{ activeTaskDetail.task.body || activeTaskDetail.task.title }}
            </div>
          </article>

          <!-- 楼层时间线 -->
          <div class="space-y-3">
            <article
              v-for="(entry, idx) in activeTaskDetail.entries"
              :key="entry.id"
              class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-3 border"
              :class="entryCardBorderClass(entry)"
            >
              <!-- 楼层头 -->
              <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
                <div class="flex items-center gap-2">
                  <span
                    class="inline-flex items-center gap-1.5 font-semibold"
                    :class="entry.kind === 'agent_reply' ? 'text-violet-200' : 'text-sky-200'"
                  >
                    <Bot v-if="entry.kind === 'agent_reply'" class="w-3.5 h-3.5 text-violet-300" />
                    <MessageSquare v-else class="w-3.5 h-3.5 text-sky-300" />
                    <span>#{{ idx + 2 }} · {{ entry.kind === 'agent_reply' ? '@' + entry.author : '评论' }}</span>
                  </span>
                  <span
                    v-if="entry.kind === 'user_comment' && entry.mentioned_agent"
                    class="px-2 py-0.5 rounded-full bg-violet-500/20 text-violet-200 text-[10px] font-mono"
                  >
                    @{{ entry.mentioned_agent }}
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

                <div class="flex items-center gap-2 text-zinc-500">
                  <button
                    v-if="entry.kind === 'agent_reply' && entry.log_path"
                    type="button"
                    class="text-[11px] text-zinc-400 hover:text-white underline-offset-2 hover:underline cursor-pointer"
                    @click="openEntryLogModal(entry.id)"
                  >
                    {{ t('agents.viewLog') }}
                  </button>
                  <span>{{ formatTime(entry.created_at) }}</span>
                </div>
              </div>

              <!-- 实时运行中的流式内容与审批卡片 -->
              <template v-if="entry.kind === 'agent_reply' && isEntryRunning(entry)">
                <!-- 挂起中的权限审批卡片 -->
                <div
                  v-for="appr in pendingApprovalsForEntry(entry.id)"
                  :key="appr.approval_id"
                  class="rounded-xl bg-amber-500/12 border border-amber-400/40 p-3.5 space-y-2.5"
                >
                  <div class="flex items-center gap-2 text-xs font-semibold text-amber-200">
                    <ShieldAlert class="w-4 h-4 text-amber-300 shrink-0" />
                    <span>{{ t('agents.approvalRequired') }} · {{ appr.title }}</span>
                  </div>
                  <div
                    v-if="appr.command"
                    class="rounded-lg bg-black/50 border border-white/10 px-3 py-2 font-mono text-xs text-amber-100 overflow-x-auto"
                  >
                    {{ appr.command }}
                  </div>
                  <div v-if="appr.cwd" class="text-[11px] font-mono text-zinc-400">
                    cwd: {{ appr.cwd }}
                  </div>
                  <pre
                    v-if="appr.diff"
                    class="rounded-lg bg-black/50 border border-white/10 p-2.5 text-[11px] font-mono text-zinc-200 max-h-40 overflow-auto"
                  >{{ appr.diff }}</pre>
                  <div class="flex flex-wrap items-center gap-2 pt-1">
                    <button
                      type="button"
                      class="btn-primary btn-xs"
                      :disabled="submittingApprovalId === appr.approval_id"
                      @click="respondApproval(activeTaskDetail.task.id, appr.approval_id, 'accept')"
                    >
                      <Check class="w-3.5 h-3.5" />
                      <span>{{ t('agents.approveOnce') }}</span>
                    </button>
                    <button
                      type="button"
                      class="btn-soft btn-xs"
                      :disabled="submittingApprovalId === appr.approval_id"
                      @click="respondApproval(activeTaskDetail.task.id, appr.approval_id, 'acceptForSession')"
                    >
                      <span>{{ t('agents.approveSession') }}</span>
                    </button>
                    <button
                      type="button"
                      class="btn-danger btn-xs"
                      :disabled="submittingApprovalId === appr.approval_id"
                      @click="respondApproval(activeTaskDetail.task.id, appr.approval_id, 'decline')"
                    >
                      <X class="w-3.5 h-3.5" />
                      <span>{{ t('agents.decline') }}</span>
                    </button>
                  </div>
                </div>

                <!-- 实时步骤列表 -->
                <div v-if="liveState.steps.length > 0" class="space-y-1.5">
                  <div
                    v-for="step in liveState.steps"
                    :key="step.item_id"
                    class="rounded-xl bg-black/30 border border-white/8 px-3 py-2 text-xs flex items-center justify-between gap-2"
                  >
                    <span class="inline-flex items-center gap-2 min-w-0 text-zinc-200">
                      <Loader2 v-if="step.status === 'running'" class="w-3.5 h-3.5 text-violet-300 animate-spin shrink-0" />
                      <CheckCircle2 v-else class="w-3.5 h-3.5 text-emerald-400 shrink-0" />
                      <span class="font-mono truncate">{{ step.title || step.command || step.kind }}</span>
                    </span>
                    <span class="text-[10px] text-zinc-500 uppercase shrink-0">{{ step.status || 'done' }}</span>
                  </div>
                </div>

                <!-- 实时思考折叠区 -->
                <details v-if="liveState.reasoning" class="rounded-xl bg-black/25 border border-white/6 px-3 py-2 text-xs">
                  <summary class="cursor-pointer text-zinc-400 hover:text-zinc-200 select-none">
                    思考过程（实时）
                  </summary>
                  <div class="mt-2 text-zinc-300 whitespace-pre-wrap leading-relaxed max-h-48 overflow-y-auto font-mono text-[11px]">
                    {{ liveState.reasoning }}
                  </div>
                </details>

                <!-- 实时输出文本 -->
                <div
                  v-if="liveState.text"
                  class="text-sm text-zinc-100 whitespace-pre-wrap leading-relaxed"
                >
                  {{ liveState.text }}
                </div>
                <div v-else class="flex items-center gap-2 text-xs text-violet-300 py-1">
                  <Loader2 class="w-4 h-4 animate-spin" />
                  <span>@{{ entry.author }} 正在后台处理中，你可以随时关闭页面，完成后会收到门户通知...</span>
                </div>
              </template>

              <!-- 已完成楼层：可折叠步骤摘要 + 回复正文 -->
              <template v-else>
                <details
                  v-if="entry.kind === 'agent_reply' && (parseSummary(entry).steps?.length ?? 0) > 0"
                  class="rounded-xl bg-black/25 border border-white/6 px-3 py-2 text-xs"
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

                <div class="text-sm text-zinc-100 whitespace-pre-wrap leading-relaxed">
                  {{ entry.content }}
                </div>
              </template>
            </article>
          </div>

          <!-- 底部验收意见 / 评论派发框 -->
          <section class="fluent-acrylic rounded-2xl p-4 space-y-3 border border-white/10">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-1.5 text-xs">
                <button
                  type="button"
                  class="px-2.5 py-1 rounded-full bg-violet-500/20 hover:bg-violet-500/30 text-violet-200 ring-1 ring-violet-400/30 font-mono transition-colors cursor-pointer"
                  @click="insertMention('codex')"
                >
                  @codex
                </button>
                <span
                  class="px-2.5 py-1 rounded-full bg-white/5 text-zinc-500 font-mono cursor-not-allowed"
                  :title="t('agents.plannedBadge')"
                >
                  @antigravity · {{ t('agents.plannedBadge') }}
                </span>
                <span
                  class="px-2.5 py-1 rounded-full bg-white/5 text-zinc-500 font-mono cursor-not-allowed"
                  :title="t('agents.plannedBadge')"
                >
                  @copilot · {{ t('agents.plannedBadge') }}
                </span>
              </div>

              <div class="flex items-center gap-2 text-xs">
                <select v-model="commentApprovalMode" class="ui-input ui-input-sm !py-1 !text-xs !w-auto">
                  <option value="">沿用任务策略</option>
                  <option value="approval">{{ t('agents.modeApproval') }}</option>
                  <option value="unattended">{{ t('agents.modeUnattended') }}</option>
                </select>
              </div>
            </div>

            <textarea
              v-model="commentText"
              rows="3"
              class="ui-input w-full text-sm resize-y"
              :placeholder="t('agents.commentPlaceholder')"
              @keydown.ctrl.enter.prevent="submitComment(true)"
              @keydown.meta.enter.prevent="submitComment(true)"
            />

            <div class="flex flex-wrap items-center justify-between gap-2">
              <label class="inline-flex items-center gap-2 text-xs text-zinc-300 select-none cursor-pointer">
                <input v-model="commentAutoDispatchCodex" type="checkbox" class="rounded" />
                <span>提交后自动派发给 @codex（不勾选则仅在包含 @mention 时触发）</span>
              </label>

              <div class="flex items-center gap-2">
                <button
                  type="button"
                  class="btn-secondary btn-sm"
                  :disabled="submittingComment || !commentText.trim()"
                  @click="submitComment(false)"
                >
                  {{ t('agents.sendNoteOnly') }}
                </button>
                <button
                  type="button"
                  class="btn-primary btn-sm"
                  :disabled="submittingComment || !commentText.trim() || isTaskBusy(activeTaskDetail.task.status)"
                  @click="submitComment(true)"
                >
                  <Send class="w-3.5 h-3.5" />
                  <span>{{ t('agents.sendAndDispatch') }}</span>
                </button>
              </div>
            </div>
          </section>
        </template>

        <!-- ================= 任务列表视图 ================= -->
        <template v-else>
          <!-- 顶部筛选与操作栏 -->
          <section class="fluent-acrylic rounded-2xl p-3.5 sm:p-4 space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div class="min-w-0">
                <h2 class="text-base font-semibold text-white truncate">{{ currentScopeTitle }}</h2>
                <p v-if="currentProject" class="text-xs font-mono text-zinc-400 truncate">
                  {{ currentProject.work_dir }}
                </p>
              </div>

              <div class="flex items-center gap-2">
                <button type="button" class="btn-secondary btn-sm" @click="loadTasks()">
                  <RefreshCw class="w-3.5 h-3.5" />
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
            </div>

            <div class="flex flex-wrap items-center justify-between gap-2">
              <div v-if="activeView !== 'inbox'" class="flex flex-wrap items-center gap-1.5">
                <button
                  v-for="tab in statusFilterTabs"
                  :key="tab.value"
                  type="button"
                  class="px-3 py-1 rounded-full text-xs font-medium transition-colors cursor-pointer"
                  :class="statusFilter === tab.value ? 'bg-white/18 text-white' : 'bg-white/6 text-zinc-400 hover:text-zinc-200'"
                  @click="setStatusFilter(tab.value)"
                >
                  {{ tab.label }}
                </button>
              </div>
              <div v-else class="text-xs text-zinc-400">
                汇总所有项目的「等待审批 / 执行中 / 待验收」任务
              </div>

              <div class="relative flex-1 sm:flex-initial sm:w-64 min-w-[180px]">
                <Search class="w-3.5 h-3.5 text-zinc-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
                <input
                  v-model="searchQuery"
                  type="text"
                  :placeholder="t('agents.searchTasks')"
                  class="ui-input ui-input-sm !pl-8"
                />
              </div>
            </div>
          </section>

          <!-- 任务列表卡片 -->
          <section class="fluent-acrylic rounded-2xl p-3.5 sm:p-4">
            <div v-if="filteredTasks.length === 0" class="py-12 text-center space-y-3">
              <Bot class="w-10 h-10 text-zinc-500 mx-auto" />
              <p class="text-sm text-zinc-400">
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

            <div v-else class="divide-y divide-white/8">
              <div
                v-for="task in filteredTasks"
                :key="task.id"
                class="py-3 px-2 rounded-xl hover:bg-white/6 transition-colors cursor-pointer flex flex-wrap items-center justify-between gap-3"
                @click="openTaskDetail(task.id)"
              >
                <div class="min-w-0 flex-1 space-y-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <span
                      class="w-2 h-2 rounded-full shrink-0"
                      :class="statusDotClass(task.status)"
                    />
                    <span class="font-mono text-xs text-zinc-500">#{{ task.seq_no }}</span>
                    <span class="text-sm font-semibold text-white truncate">{{ task.title }}</span>
                    <span
                      class="px-2 py-0.5 rounded-full text-[10px] font-medium"
                      :class="statusBadgeClass(task.status)"
                    >
                      {{ statusLabel(task.status) }}
                    </span>
                  </div>
                  <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] text-zinc-400 pl-4">
                    <span class="font-mono text-zinc-300">{{ task.project_name }}</span>
                    <span v-if="task.active_agent" class="text-violet-300 font-mono">@{{ task.active_agent }}</span>
                    <span>{{ task.entry_count }} 条动态</span>
                    <span>{{ formatTime(task.updated_at) }}</span>
                  </div>
                </div>

                <ChevronRight class="w-4 h-4 text-zinc-500 shrink-0" />
              </div>
            </div>
          </section>
        </template>
      </section>
    </div>

    <!-- ================= 弹窗：新建/编辑项目 ================= -->
    <div v-if="projectModalOpen" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="fluent-acrylic rounded-2xl w-full max-w-lg p-5 space-y-4 border border-white/15 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="text-base font-semibold text-white">
            {{ editingProjectId ? t('agents.editProject') : t('agents.newProject') }}
          </h3>
          <button type="button" class="btn-secondary btn-icon-sm" @click="projectModalOpen = false">
            <X class="w-4 h-4" />
          </button>
        </div>

        <form class="space-y-3.5" @submit.prevent="saveProject">
          <div class="space-y-1">
            <label class="text-xs text-zinc-300">{{ t('agents.projectName') }}</label>
            <input v-model="projectForm.name" type="text" required class="ui-input w-full" placeholder="例如：mingyue" />
          </div>

          <div class="space-y-1">
            <label class="text-xs text-zinc-300">{{ t('agents.projectWorkDir') }}</label>
            <PathInput v-model="projectForm.work_dir" required placeholder="/home/user/projects/my-app" />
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

    <!-- ================= 弹窗：新建任务 ================= -->
    <div v-if="taskModalOpen" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="fluent-acrylic rounded-2xl w-full max-w-xl p-5 space-y-4 border border-white/15 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="text-base font-semibold text-white">{{ t('agents.newTask') }}</h3>
          <button type="button" class="btn-secondary btn-icon-sm" @click="taskModalOpen = false">
            <X class="w-4 h-4" />
          </button>
        </div>

        <form class="space-y-3.5" @submit.prevent="submitNewTask">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-xs text-zinc-300">{{ t('agents.projects') }}</label>
              <select v-model.number="taskForm.project_id" required class="ui-input w-full">
                <option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }}</option>
              </select>
            </div>
            <div class="space-y-1">
              <label class="text-xs text-zinc-300">{{ t('agents.dispatchTarget') }}</label>
              <select v-model="taskForm.dispatch_agent" class="ui-input w-full">
                <option value="codex">@codex (Codex CLI)</option>
                <option value="">{{ t('agents.dispatchNone') }}</option>
              </select>
            </div>
          </div>

          <div class="space-y-1">
            <label class="text-xs text-zinc-300">{{ t('agents.taskTitle') }}</label>
            <input v-model="taskForm.title" type="text" required class="ui-input w-full" placeholder="清晰描述本次要完成的目标" />
          </div>

          <div class="space-y-1">
            <label class="text-xs text-zinc-300">{{ t('agents.taskBody') }}</label>
            <textarea
              v-model="taskForm.body"
              rows="5"
              class="ui-input w-full resize-y"
              placeholder="补充背景信息、约束条件与验收标准..."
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
            <button type="submit" class="btn-primary btn-sm" :disabled="creatingTask">
              <Send class="w-3.5 h-3.5" />
              <span>{{ creatingTask ? t('common.submitting') : t('common.create') }}</span>
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- ================= 弹窗：CLI 环境设置 ================= -->
    <div v-if="settingsModalOpen" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="fluent-acrylic rounded-2xl w-full max-w-lg p-5 space-y-4 border border-white/15 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="text-base font-semibold text-white">{{ t('agents.settings') }}</h3>
          <button type="button" class="btn-secondary btn-icon-sm" @click="settingsModalOpen = false">
            <X class="w-4 h-4" />
          </button>
        </div>

        <form class="space-y-3.5" @submit.prevent="saveSettings">
          <div class="space-y-1">
            <label class="text-xs text-zinc-300">{{ t('agents.codexBin') }}</label>
            <input v-model="settingsForm.codex_bin" type="text" class="ui-input font-mono w-full" placeholder="/usr/local/bin/codex" />
          </div>

          <div class="space-y-1">
            <label class="text-xs text-zinc-300">{{ t('agents.extraPaths') }}</label>
            <textarea
              v-model="settingsForm.extra_paths_text"
              rows="3"
              class="ui-input font-mono text-xs w-full"
              :placeholder="t('agents.extraPathsHint')"
            />
          </div>

          <div class="space-y-1">
            <label class="text-xs text-zinc-300">{{ t('agents.defaultApprovalMode') }}</label>
            <select v-model="settingsForm.default_approval_mode" class="ui-input w-full">
              <option value="approval">{{ t('agents.modeApproval') }}</option>
              <option value="unattended">{{ t('agents.modeUnattended') }}</option>
            </select>
          </div>

          <div class="flex justify-end gap-2 pt-2">
            <button type="button" class="btn-secondary btn-sm" @click="settingsModalOpen = false">
              {{ t('common.cancel') }}
            </button>
            <button type="submit" class="btn-primary btn-sm" :disabled="savingSettings">
              {{ savingSettings ? t('common.saving') : t('common.save') }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- ================= 弹窗：只读 Git Diff 验收 ================= -->
    <div v-if="diffModalOpen" class="fixed inset-0 z-50 bg-black/70 backdrop-blur-sm flex items-center justify-center p-3 sm:p-6">
      <div class="fluent-acrylic rounded-2xl w-full max-w-4xl max-h-[85vh] flex flex-col border border-white/15 shadow-2xl overflow-hidden">
        <div class="flex items-center justify-between px-5 py-3.5 border-b border-white/10">
          <div class="flex items-center gap-2 min-w-0">
            <FileDiff class="w-4 h-4 text-emerald-300 shrink-0" />
            <h3 class="text-sm sm:text-base font-semibold text-white truncate">{{ t('agents.diffTitle') }}</h3>
            <span v-if="diffData?.branch" class="px-2 py-0.5 rounded-md bg-white/8 text-[11px] font-mono text-sky-300">
              {{ diffData.branch }}
            </span>
          </div>
          <button type="button" class="btn-secondary btn-icon-sm" @click="diffModalOpen = false">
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
                class="px-2 py-1 rounded-lg bg-black/35 border border-white/8 text-xs font-mono inline-flex items-center gap-1.5"
              >
                <span class="text-amber-300 font-semibold">{{ f.status }}</span>
                <span class="text-zinc-200">{{ f.path }}</span>
              </span>
            </div>

            <div class="rounded-xl bg-[#0a0d14] border border-white/10 p-3 font-mono text-xs overflow-x-auto leading-relaxed">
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

    <!-- ================= 弹窗：楼层详细事件日志 ================= -->
    <div v-if="logModalOpen" class="fixed inset-0 z-50 bg-black/70 backdrop-blur-sm flex items-center justify-center p-3 sm:p-6">
      <div class="fluent-acrylic rounded-2xl w-full max-w-3xl max-h-[82vh] flex flex-col border border-white/15 shadow-2xl overflow-hidden">
        <div class="flex items-center justify-between px-5 py-3.5 border-b border-white/10">
          <h3 class="text-sm sm:text-base font-semibold text-white">{{ t('agents.viewLog') }}</h3>
          <button type="button" class="btn-secondary btn-icon-sm" @click="logModalOpen = false">
            <X class="w-4 h-4" />
          </button>
        </div>
        <div class="p-4 overflow-y-auto space-y-2 flex-1 font-mono text-xs">
          <div v-if="loadingLog" class="py-8 text-center text-zinc-400">{{ t('common.loading') }}</div>
          <div v-else-if="entryLogEvents.length === 0" class="py-8 text-center text-zinc-500">暂无日志记录</div>
          <div
            v-for="ev in entryLogEvents"
            :key="ev.seq"
            class="rounded-lg bg-black/35 border border-white/6 px-3 py-2 space-y-1"
          >
            <div class="flex items-center justify-between text-[10px] text-zinc-500">
              <span class="text-sky-300 uppercase">{{ ev.type }}</span>
              <span>{{ formatTime(ev.timestamp) }}</span>
            </div>
            <div v-if="ev.title || ev.command" class="text-zinc-200">{{ ev.title }} {{ ev.command }}</div>
            <div v-if="ev.text" class="text-zinc-300 whitespace-pre-wrap break-all">{{ ev.text }}</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  ArrowLeft,
  Bot,
  Check,
  CheckCircle2,
  ChevronRight,
  Copy,
  FileDiff,
  FolderGit2,
  Inbox,
  ListTodo,
  Loader2,
  MessageSquare,
  Pencil,
  Plus,
  RefreshCw,
  RotateCcw,
  Search,
  Send,
  Settings2,
  ShieldAlert,
  Square,
  Terminal,
  Trash2,
  User,
  X,
} from 'lucide-vue-next'
import { apiClient } from '@/api/client'
import type { components } from '@/api/generated/schema'
import PathInput from '@/components/PathInput.vue'
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'

type AgentInfo = components['schemas']['AgentInfo']
type AgentProject = components['schemas']['AgentProject']
type AgentTask = components['schemas']['AgentTask']
type AgentTaskEntry = components['schemas']['AgentTaskEntry']
type AgentTaskSession = components['schemas']['AgentTaskSession']
type AgentSummary = components['schemas']['AgentSummary']
type ApprovalRequest = components['schemas']['ApprovalRequest']
type AgentEvent = components['schemas']['Event']
type TaskDiffResult = components['schemas']['TaskDiffResult']

interface ParsedRunSummary {
  duration_ms?: number
  session_id?: string
  steps?: { item_id: string; kind: string; title: string; command?: string; status?: string }[]
  error?: string
}

const router = useRouter()
const { t } = useI18n()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const statusLoaded = ref(false)
const featureEnabled = ref(false)
const enableCommand = ref('sudo mingyue feature enable agents')
const detectedAgents = ref<AgentInfo[]>([])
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

const activeView = ref<'inbox' | 'all' | 'project'>('inbox')
const selectedProjectId = ref(0)
const statusFilter = ref<'open_group' | 'in_review' | 'closed' | ''>('open_group')
const searchQuery = ref('')

const activeTaskDetail = ref<{
  task: AgentTask
  entries: AgentTaskEntry[]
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

// Modals state
const projectModalOpen = ref(false)
const editingProjectId = ref(0)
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
const taskForm = reactive({
  project_id: 0,
  title: '',
  body: '',
  approval_mode: '',
  dispatch_agent: 'codex',
})

const settingsModalOpen = ref(false)
const savingSettings = ref(false)
const settingsForm = reactive({
  codex_bin: '',
  extra_paths_text: '',
  default_approval_mode: 'approval',
})

const diffModalOpen = ref(false)
const loadingDiff = ref(false)
const diffData = ref<TaskDiffResult | null>(null)

const logModalOpen = ref(false)
const loadingLog = ref(false)
const entryLogEvents = ref<AgentEvent[]>([])

const commentText = ref('')
const commentApprovalMode = ref('')
const commentAutoDispatchCodex = ref(true)
const submittingComment = ref(false)
const submittingApprovalId = ref('')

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

const currentScopeTitle = computed(() => {
  if (activeView.value === 'inbox') return t('agents.inbox')
  if (activeView.value === 'project' && currentProject.value) return currentProject.value.name
  return t('agents.allTasks')
})

const statusFilterTabs = computed(() => [
  { value: 'open_group' as const, label: t('agents.filterActive') },
  { value: 'in_review' as const, label: t('agents.filterReview') },
  { value: 'closed' as const, label: t('agents.filterClosed') },
  { value: '' as const, label: t('agents.filterAll') },
])

const filteredTasks = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return tasks.value
  return tasks.value.filter(
    (tk) =>
      tk.title.toLowerCase().includes(q) ||
      tk.body.toLowerCase().includes(q) ||
      (tk.project_name ?? '').toLowerCase().includes(q),
  )
})

const diffLines = computed(() => (diffData.value?.diff ?? '').split('\n'))

async function loadStatus() {
  const { data } = await apiClient.GET('/api/v1/agents/status')
  if (data) {
    featureEnabled.value = Boolean(data.enabled)
    enableCommand.value = data.enable_command || 'sudo mingyue feature enable agents'
    detectedAgents.value = data.agents ?? []
    if (data.summary) summary.value = data.summary
    if (data.settings) {
      settingsForm.codex_bin = data.settings.codex_bin ?? ''
      settingsForm.extra_paths_text = (data.settings.extra_paths ?? []).join('\n')
      settingsForm.default_approval_mode = data.settings.default_approval_mode ?? 'approval'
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

async function loadTasks() {
  const query: { project_id?: number; status?: string; inbox?: boolean } = {}
  if (activeView.value === 'inbox') {
    query.inbox = true
  } else {
    if (activeView.value === 'project' && selectedProjectId.value > 0) {
      query.project_id = selectedProjectId.value
    }
    if (statusFilter.value) {
      query.status = statusFilter.value
    }
  }
  const { data } = await apiClient.GET('/api/v1/agents/tasks', { params: { query } })
  if (data) {
    tasks.value = data.tasks ?? []
    if (data.summary) summary.value = data.summary
  }
}

async function loadAll() {
  await loadStatus()
  if (featureEnabled.value) {
    await Promise.all([loadProjects(), loadTasks()])
  }
}

function selectScope(view: 'inbox' | 'all' | 'project', projectId: number) {
  closeTaskDetail()
  activeView.value = view
  selectedProjectId.value = projectId
  void loadTasks()
}

function setStatusFilter(val: 'open_group' | 'in_review' | 'closed' | '') {
  statusFilter.value = val
  void loadTasks()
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

async function openTaskDetail(taskId: number, keepStream = false) {
  if (!keepStream) {
    disconnectTaskStream()
    resetLiveState()
  }
  const { data, error } = await apiClient.GET('/api/v1/agents/tasks/{id}', {
    params: { path: { id: taskId } },
  })
  if (error || !data) {
    toast.error('加载任务详情失败')
    return
  }
  activeTaskDetail.value = {
    task: data.task,
    entries: data.entries ?? [],
    sessions: data.sessions ?? [],
    pending_approvals: data.pending_approvals ?? [],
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
}

function closeTaskDetail() {
  disconnectTaskStream()
  resetLiveState()
  activeTaskDetail.value = null
}

function connectTaskStream(taskId: number, entryId: number) {
  disconnectTaskStream()
  resetLiveState(entryId)
  const src = new EventSource(`/api/v1/agents/tasks/${taskId}/stream`)
  taskStream = src

  src.addEventListener('agent.event', (rawEv) => {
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
        void openTaskDetail(taskId, false)
        void loadTasks()
        void loadProjects()
      }
    } catch {
      // ignore malformed event
    }
  })
}

function openProjectModal(proj?: AgentProject) {
  if (proj) {
    editingProjectId.value = proj.id
    projectForm.name = proj.name
    projectForm.description = proj.description
    projectForm.work_dir = proj.work_dir
    projectForm.default_agent = proj.default_agent || 'codex'
    projectForm.default_approval_mode = proj.default_approval_mode || 'approval'
  } else {
    editingProjectId.value = 0
    projectForm.name = ''
    projectForm.description = ''
    projectForm.work_dir = ''
    projectForm.default_agent = 'codex'
    projectForm.default_approval_mode = settingsForm.default_approval_mode || 'approval'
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
    selectScope('inbox', 0)
  }
  await Promise.all([loadProjects(), loadTasks()])
}

function openTaskModal() {
  taskForm.project_id = currentProject.value?.id || projects.value[0]?.id || 0
  taskForm.title = ''
  taskForm.body = ''
  taskForm.approval_mode = ''
  taskForm.dispatch_agent = 'codex'
  taskModalOpen.value = true
}

async function submitNewTask() {
  creatingTask.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/agents/tasks', {
      body: {
        project_id: taskForm.project_id,
        title: taskForm.title,
        body: taskForm.body,
        approval_mode: taskForm.approval_mode || undefined,
        dispatch_agent: taskForm.dispatch_agent || undefined,
      },
    })
    if (error || !data) {
      toast.error((error as { detail?: string })?.detail || '创建任务失败')
      return
    }
    taskModalOpen.value = false
    if (data.dispatch_error) {
      toast.error(`任务已创建，但派发失败：${data.dispatch_error}`)
    } else {
      toast.success('任务已创建并开始执行')
    }
    await Promise.all([loadProjects(), loadTasks()])
    await openTaskDetail(data.task.id)
  } finally {
    creatingTask.value = false
  }
}

function insertMention(agentId: string) {
  const token = `@${agentId} `
  if (!commentText.value.includes(`@${agentId}`)) {
    commentText.value = token + commentText.value
  }
}

async function submitComment(withDispatch: boolean) {
  if (!activeTaskDetail.value || !commentText.value.trim()) return
  submittingComment.value = true
  try {
    const mentioned = withDispatch && commentAutoDispatchCodex.value ? 'codex' : undefined
    const { data, error } = await apiClient.POST('/api/v1/agents/tasks/{id}/comments', {
      params: { path: { id: activeTaskDetail.value.task.id } },
      body: {
        content: commentText.value.trim(),
        mentioned_agent: mentioned,
        approval_mode: commentApprovalMode.value || undefined,
      },
    })
    if (error || !data) {
      toast.error((error as { detail?: string })?.detail || '提交评论失败')
      return
    }
    commentText.value = ''
    if (data.dispatch_error) {
      toast.error(`评论已保存，但派发失败：${data.dispatch_error}`)
    }
    await openTaskDetail(activeTaskDetail.value.task.id)
    await loadTasks()
  } finally {
    submittingComment.value = false
  }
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
    if (activeTaskDetail.value) {
      activeTaskDetail.value.pending_approvals = activeTaskDetail.value.pending_approvals.filter(
        (a) => a.approval_id !== approvalId,
      )
    }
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
  await openTaskDetail(task.id)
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
  closeTaskDetail()
  await Promise.all([loadProjects(), loadTasks()])
}

function openSettingsModal() {
  settingsModalOpen.value = true
}

async function saveSettings() {
  savingSettings.value = true
  try {
    const extraPaths = settingsForm.extra_paths_text
      .split(/\r?\n/)
      .map((s) => s.trim())
      .filter(Boolean)
    const { data, error } = await apiClient.PUT('/api/v1/agents/settings', {
      body: {
        codex_bin: settingsForm.codex_bin.trim(),
        extra_paths: extraPaths,
        default_approval_mode: settingsForm.default_approval_mode,
      },
    })
    if (error || !data) {
      toast.error((error as { detail?: string })?.detail || '保存环境设置失败')
      return
    }
    detectedAgents.value = data.agents ?? []
    settingsModalOpen.value = false
    toast.success('环境设置已保存并重新探测 CLI')
  } finally {
    savingSettings.value = false
  }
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
      return 'bg-violet-500/20 text-violet-200 ring-1 ring-violet-400/35'
    case 'waiting_approval':
      return 'bg-amber-500/20 text-amber-200 ring-1 ring-amber-400/35'
    case 'in_review':
      return 'bg-emerald-500/20 text-emerald-200 ring-1 ring-emerald-400/35'
    case 'closed':
      return 'bg-zinc-700/60 text-zinc-300 ring-1 ring-white/10'
    default:
      return 'bg-sky-500/20 text-sky-200 ring-1 ring-sky-400/35'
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
      return 'bg-violet-500/20 text-violet-200'
    case 'waiting_approval':
      return 'bg-amber-500/20 text-amber-200'
    case 'completed':
      return 'bg-emerald-500/15 text-emerald-300'
    case 'failed':
      return 'bg-rose-500/20 text-rose-200'
    default:
      return 'bg-white/10 text-zinc-300'
  }
}

function entryCardBorderClass(entry: AgentTaskEntry) {
  if (entry.run_status === 'waiting_approval') return 'border-amber-400/40'
  if (entry.run_status === 'running') return 'border-violet-400/35'
  if (entry.kind === 'agent_reply') return 'border-white/10'
  return 'border-sky-400/15'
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
      void openTaskDetail(activeTaskDetail.value.task.id, true)
    }
  },
)

onMounted(() => {
  void loadAll()
})

onUnmounted(() => {
  disconnectTaskStream()
})
</script>
