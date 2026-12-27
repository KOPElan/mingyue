<template>
  <div class="space-y-4">
    <!-- 顶部悬浮液态玻璃分段标签栏 -->
    <AppHeaderPortal
      v-if="enabled && helperReachable && running && !errorMessage"
      position="center"
    >
      <div
        v-liquid-glass
        class="liquid-glass liquid-pill h-[44px] p-1 inline-flex items-center gap-0.5 max-w-full overflow-x-auto no-scrollbar"
      >
        <button
          type="button"
          class="liquid-pill-tab"
          :class="activeTab === 'containers' ? 'liquid-pill-tab-active' : ''"
          @click="activeTab = 'containers'"
        >
          {{ t('docker.tabContainers', { count: containers.length }) }}
        </button>
        <button
          type="button"
          class="liquid-pill-tab"
          :class="activeTab === 'compose' ? 'liquid-pill-tab-active' : ''"
          @click="switchToCompose"
        >
          {{ t('docker.tabCompose', { count: composeStacks.length }) }}
        </button>
        <button
          type="button"
          class="liquid-pill-tab"
          :class="activeTab === 'images' ? 'liquid-pill-tab-active' : ''"
          @click="activeTab = 'images'"
        >
          {{ t('docker.tabImages', { count: images.length }) }}
        </button>
      </div>
    </AppHeaderPortal>

    <!-- 初始加载态 -->
    <AppLoadingState v-if="!initialized" />

    <!-- 特权未启用引导卡 (CLI 解锁后通过 SSE 自动切换为管理视图！) -->
    <section v-else-if="!enabled && dockerFeature" class="max-w-2xl">
      <FeatureGateCard :feature="dockerFeature" @probed="loadSummary" />
    </section>

    <!-- 已启用但 Docker 服务异常提示 -->
    <section
      v-else-if="enabled && (!helperReachable || !running || errorMessage)"
      class="app-panel rounded-2xl p-6 space-y-2 border border-amber-400/30"
    >
      <div class="text-sm font-semibold text-amber-200">{{ t('docker.unavailableTitle') }}</div>
      <p class="text-xs text-zinc-300">
        {{ errorMessage || t('docker.unavailableDefault') }}
      </p>
    </section>

    <!-- 容器与镜像管理主工作区 -->
    <template v-else-if="enabled">
      <div
        v-if="running || activeTab === 'compose' || activeTab === 'images'"
        :class="
          activeTab === 'images'
            ? 'flex flex-wrap items-center justify-between gap-2.5 lg:grid lg:grid-cols-[1fr_auto_1fr] lg:items-center'
            : 'flex flex-wrap items-center justify-between gap-2.5'
        "
      >
        <div
          v-if="running"
          class="glass-capsule h-[36px] px-3.5 inline-flex items-center gap-2 text-xs text-zinc-200 font-medium lg:justify-self-start"
        >
          <span class="w-1.5 h-1.5 rounded-full bg-emerald-400 shadow-[0_0_6px_rgba(52,211,153,0.65)] shrink-0" />
          <span>Engine v{{ serverVersion || 'active' }} · {{ t('docker.runningSummary', { running: runningCount, total: containers.length }) }}</span>
        </div>
        <span v-else class="lg:justify-self-start" />

        <form
          v-if="activeTab === 'images'"
          class="glass-capsule h-[36px] pl-3.5 pr-1 flex items-center gap-1.5 w-full sm:w-[340px] lg:w-[380px] max-w-full lg:justify-self-center focus-within:ring-2 focus-within:ring-[var(--accent-ring)]"
          @submit.prevent="pullImage"
        >
          <input
            v-model="pullImageRef"
            type="text"
            :placeholder="t('docker.pullPlaceholder')"
            class="flex-1 min-w-0 bg-transparent text-xs font-mono text-white placeholder-zinc-400 focus:outline-none"
          />
          <button
            type="submit"
            :disabled="pullingImage || !pullImageRef.trim()"
            class="btn-primary h-[28px] px-3 text-xs shrink-0"
          >
            <Download class="w-3.5 h-3.5" />
            <span>{{ pullingImage ? t('docker.pulling') : t('docker.pullBtn') }}</span>
          </button>
        </form>

        <button
          v-if="activeTab === 'images'"
          type="button"
          :disabled="pruningImages"
          class="btn-secondary h-[36px] px-3.5 shrink-0 lg:justify-self-end"
          @click="pruneImages"
        >
          <Trash2 class="w-3.5 h-3.5 text-amber-400" />
          <span>{{ pruningImages ? t('docker.pruning') : t('docker.pruneBtn') }}</span>
        </button>

        <button
          v-else-if="activeTab === 'compose'"
          type="button"
          class="btn-primary h-[36px] px-4 shrink-0"
          @click="openComposeModal()"
        >
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('docker.newCompose') }}</span>
        </button>
      </div>

      <!-- 容器列表 -->
      <section v-if="activeTab === 'containers'" class="space-y-3">
        <div v-if="containers.length === 0" class="app-panel rounded-2xl p-10 text-center text-sm text-zinc-400">
          {{ t('docker.emptyContainers') }}
        </div>

        <div
          v-for="c in containers"
          :key="c.id"
          class="app-panel rounded-2xl p-4 flex flex-wrap items-center justify-between gap-4"
        >
          <div class="space-y-1 min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <span
                class="w-2 h-2 rounded-full shrink-0"
                :class="c.state === 'running' ? 'bg-emerald-400 shadow-[0_0_8px_#34d399]' : 'bg-zinc-500'"
              />
              <span class="text-sm font-semibold text-white">{{ c.name }}</span>
              <span class="text-[11px] font-mono text-zinc-400">{{ c.id }}</span>
              <span
                v-if="c.compose_project"
                class="text-[10px] px-2 py-0.5 rounded-full bg-cyan-500/15 text-cyan-300"
              >
                compose: {{ c.compose_project }}
              </span>
            </div>

            <div class="text-xs text-zinc-400 truncate">
              {{ t('docker.imageLabel') }} <code class="text-zinc-300">{{ c.image }}</code> · {{ c.status }}
            </div>

            <div
              v-if="statsById[c.id] || statsById[c.name]"
              class="flex flex-wrap items-center gap-1.5 pt-0.5 text-[11px] font-mono"
            >
              <span class="px-2 py-0.5 rounded bg-sky-500/12 text-sky-300 border border-sky-400/20">
                CPU {{ (statsById[c.id] ?? statsById[c.name])?.cpu_perc }}
              </span>
              <span class="px-2 py-0.5 rounded bg-violet-500/12 text-violet-300 border border-violet-400/20">
                MEM {{ (statsById[c.id] ?? statsById[c.name])?.mem_usage }} ({{ (statsById[c.id] ?? statsById[c.name])?.mem_perc }})
              </span>
              <span class="px-2 py-0.5 rounded bg-white/6 text-zinc-300 hidden sm:inline">
                NET {{ (statsById[c.id] ?? statsById[c.name])?.net_io }}
              </span>
            </div>

            <div v-if="(c.ports ?? []).length > 0" class="flex flex-wrap items-center gap-1.5 pt-1">
              <span
                v-for="p in c.ports ?? []"
                :key="`${p.host_port}-${p.protocol}`"
                class="text-[11px] font-mono px-2 py-0.5 rounded-md bg-white/6 text-sky-300 border border-white/8"
              >
                :{{ p.host_port }} → {{ p.container_port }}/{{ p.protocol }}
              </span>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <!-- 一键上墙到门户桌面 -->
            <button
              v-if="(c.ports ?? []).length > 0"
              type="button"
              class="btn-soft btn-sm"
              @click="openPublishModal(c)"
            >
              <Sparkles class="w-3.5 h-3.5" />
              <span>{{ t('docker.publishToPortal') }}</span>
            </button>

            <button
              v-if="c.state !== 'running'"
              type="button"
              :disabled="busyId === c.id"
              class="btn-secondary btn-sm"
              @click="runAction(c, 'start')"
            >
              <Play class="w-3.5 h-3.5 text-emerald-400" />
              <span>{{ t('docker.start') }}</span>
            </button>

            <button
              v-if="c.state === 'running'"
              type="button"
              :disabled="busyId === c.id"
              class="btn-secondary btn-sm"
              @click="runAction(c, 'stop')"
            >
              <Square class="w-3.5 h-3.5 text-amber-400" />
              <span>{{ t('docker.stop') }}</span>
            </button>

            <button
              type="button"
              :disabled="busyId === c.id"
              class="btn-secondary btn-sm"
              @click="runAction(c, 'restart')"
            >
              <RotateCw class="w-3.5 h-3.5" />
              <span>{{ t('docker.restart') }}</span>
            </button>

            <button
              type="button"
              class="btn-secondary btn-sm"
              @click="openLogs(c)"
            >
              <Terminal class="w-3.5 h-3.5" />
              <span>{{ t('docker.logs') }}</span>
            </button>

            <button
              type="button"
              :disabled="busyId === c.id"
              title="删除容器"
              class="btn-ghost btn-icon-sm hover:!bg-rose-500/18 hover:!text-rose-400"
              @click="runAction(c, 'remove')"
            >
              <Trash2 class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </section>

      <!-- Compose 栈列表 -->
      <section v-else-if="activeTab === 'compose'" class="space-y-3">
        <AppLoadingState v-if="loadingCompose && composeStacks.length === 0" />
        <div v-else-if="composeStacks.length === 0" class="app-panel rounded-2xl p-10 text-center space-y-3">
          <p class="text-sm text-zinc-400">{{ t('docker.emptyCompose') }}</p>
          <button type="button" class="btn-primary btn-sm" @click="openComposeModal()">
            <Plus class="w-3.5 h-3.5" />
            <span>{{ t('docker.newCompose') }}</span>
          </button>
        </div>

        <div
          v-for="st in composeStacks"
          :key="st.name"
          class="app-panel rounded-2xl overflow-hidden"
        >
          <div class="p-4 flex flex-wrap items-center justify-between gap-4">
            <button
              type="button"
              class="flex items-start gap-2.5 min-w-0 flex-1 text-left group cursor-pointer"
              @click="toggleComposeExpand(st.name)"
            >
              <ChevronDown
                v-if="expandedStacks.has(st.name)"
                class="w-4 h-4 text-zinc-400 group-hover:text-white mt-0.5 shrink-0 transition-transform"
              />
              <ChevronRight
                v-else
                class="w-4 h-4 text-zinc-400 group-hover:text-white mt-0.5 shrink-0 transition-transform"
              />
              <div class="space-y-1 min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-semibold text-white font-mono">{{ st.name }}</span>
                  <span
                    class="text-[11px] px-2 py-0.5 rounded-full font-medium"
                    :class="
                      st.status.toLowerCase().includes('running')
                        ? 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/25'
                        : 'bg-white/8 text-zinc-400'
                    "
                  >
                    {{ st.status || 'stopped' }}
                  </span>
                  <span
                    class="text-[10px] px-2 py-0.5 rounded-full"
                    :class="st.managed ? 'bg-cyan-500/15 text-cyan-300' : 'bg-white/8 text-zinc-400'"
                  >
                    {{ st.managed ? t('docker.composeManaged') : t('docker.composeExternal') }}
                  </span>
                  <span class="text-[10px] px-2 py-0.5 rounded-full bg-white/6 text-zinc-300 font-mono">
                    {{ t('docker.composeContainers', { count: stackContainers(st.name).length }) }}
                  </span>
                </div>
                <div v-if="st.config_files" class="text-[11px] font-mono text-zinc-400 truncate">
                  {{ st.config_files }}
                </div>
              </div>
            </button>

            <div class="flex flex-wrap items-center gap-1.5">
              <button
                v-if="st.managed"
                type="button"
                class="btn-secondary btn-xs"
                @click="openComposeModal(st.name)"
              >
                <Pencil class="w-3 h-3" />
                <span>{{ t('common.edit') }}</span>
              </button>
              <button
                type="button"
                :disabled="busyCompose === st.name"
                class="btn-soft btn-xs"
                @click="runComposeAction(st.name, 'up')"
              >
                <Loader2 v-if="busyCompose === st.name && busyComposeAction === 'up'" class="w-3 h-3 animate-spin" />
                <Play v-else class="w-3 h-3" />
                <span>{{ t('docker.composeUp') }}</span>
              </button>
              <button
                type="button"
                :disabled="busyCompose === st.name"
                class="btn-secondary btn-xs"
                @click="runComposeAction(st.name, 'pull')"
              >
                <Loader2 v-if="busyCompose === st.name && busyComposeAction === 'pull'" class="w-3 h-3 animate-spin" />
                <Download v-else class="w-3 h-3" />
                <span>{{ t('docker.composePull') }}</span>
              </button>
              <button
                type="button"
                :disabled="busyCompose === st.name"
                class="btn-secondary btn-xs"
                @click="runComposeAction(st.name, 'restart')"
              >
                <Loader2 v-if="busyCompose === st.name && busyComposeAction === 'restart'" class="w-3 h-3 animate-spin" />
                <RotateCw v-else class="w-3 h-3" />
                <span>{{ t('docker.composeRestart') }}</span>
              </button>
              <button
                type="button"
                :disabled="busyCompose === st.name"
                class="btn-danger btn-xs"
                @click="runComposeAction(st.name, 'down')"
              >
                <Loader2 v-if="busyCompose === st.name && busyComposeAction === 'down'" class="w-3 h-3 animate-spin" />
                <Square v-else class="w-3 h-3" />
                <span>{{ t('docker.composeDown') }}</span>
              </button>
              <button
                v-if="st.managed"
                type="button"
                :disabled="busyCompose === st.name"
                class="btn-ghost btn-icon-sm hover:!bg-rose-500/18 hover:!text-rose-400"
                :title="t('common.delete')"
                @click="deleteComposeStack(st.name)"
              >
                <Loader2 v-if="busyCompose === st.name && busyComposeAction === 'delete'" class="w-3.5 h-3.5 animate-spin" />
                <Trash2 v-else class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>

          <!-- 展开的已部署容器列表 -->
          <div
            v-if="expandedStacks.has(st.name)"
            class="border-t border-[var(--canvas-border)] bg-[var(--canvas-sub)] px-4 py-3 space-y-2"
          >
            <div v-if="stackContainers(st.name).length === 0" class="text-xs text-zinc-500 py-2 text-center">
              {{ t('docker.composeNoContainers') }}
            </div>
            <div
              v-for="c in stackContainers(st.name)"
              :key="c.id"
              class="app-panel flex flex-wrap items-center justify-between gap-3 rounded-xl hover:bg-[var(--canvas-row-hover)] px-3 py-2 text-xs transition-colors"
            >
              <div class="flex items-center gap-2.5 min-w-0 flex-1">
                <span
                  class="w-2 h-2 rounded-full shrink-0"
                  :class="c.state === 'running' ? 'bg-emerald-400 shadow-[0_0_8px_rgba(52,211,153,0.5)]' : 'bg-zinc-500'"
                />
                <div class="min-w-0 flex-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="font-medium text-white truncate">{{ c.name }}</span>
                    <span class="text-[11px] font-mono text-zinc-400 truncate">{{ c.image }}</span>
                  </div>
                  <div class="flex flex-wrap items-center gap-2 text-[11px] text-zinc-400 mt-0.5">
                    <span>{{ c.status }}</span>
                    <span v-if="statsById[c.id] || statsById[c.name]" class="font-mono text-sky-300/90">
                      CPU {{ (statsById[c.id] || statsById[c.name])?.cpu_perc }} · MEM {{ (statsById[c.id] || statsById[c.name])?.mem_usage }}
                    </span>
                    <span v-if="c.ports_raw" class="font-mono text-zinc-500 truncate max-w-xs">{{ c.ports_raw }}</span>
                  </div>
                </div>
              </div>

              <div class="flex items-center gap-1 shrink-0">
                <button
                  v-if="c.state !== 'running'"
                  type="button"
                  :disabled="busyId === c.id"
                  class="btn-ghost btn-icon-sm hover:!text-emerald-300"
                  :title="t('docker.start')"
                  @click="runAction(c, 'start')"
                >
                  <Play class="w-3.5 h-3.5" />
                </button>
                <button
                  v-else
                  type="button"
                  :disabled="busyId === c.id"
                  class="btn-ghost btn-icon-sm hover:!text-amber-300"
                  :title="t('docker.stop')"
                  @click="runAction(c, 'stop')"
                >
                  <Square class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  :disabled="busyId === c.id"
                  class="btn-ghost btn-icon-sm"
                  :title="t('docker.restart')"
                  @click="runAction(c, 'restart')"
                >
                  <RotateCw class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  class="btn-ghost btn-icon-sm"
                  :title="t('docker.logs')"
                  @click="openLogs(c)"
                >
                  <Terminal class="w-3.5 h-3.5" />
                </button>
                <button
                  v-if="(c.ports ?? []).length > 0"
                  type="button"
                  class="btn-ghost btn-icon-sm hover:!text-sky-300"
                  :title="t('docker.publishToPortal')"
                  @click="openPublishModal(c)"
                >
                  <Sparkles class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- 镜像列表 -->
      <section v-else class="app-panel rounded-2xl overflow-hidden">
        <div v-if="images.length === 0" class="p-10 text-center text-sm text-zinc-400">
          {{ t('docker.emptyImages') }}
        </div>
        <div v-else class="overflow-x-auto">
          <table class="w-full text-left text-xs">
            <thead class="text-zinc-400 bg-[var(--canvas-sub)] border-b border-[var(--canvas-border)]">
              <tr>
                <th class="py-3 pl-4 pr-3 font-medium">{{ t('docker.colRepo') }}</th>
                <th class="py-3 px-3 font-medium">{{ t('docker.colTag') }}</th>
                <th class="py-3 px-3 font-medium">{{ t('docker.colId') }}</th>
                <th class="py-3 px-3 font-medium">{{ t('docker.colSize') }}</th>
                <th class="py-3 px-3 font-medium">{{ t('docker.colCreated') }}</th>
                <th class="py-3 pl-3 pr-4 font-medium text-right">{{ t('files.colActions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[var(--canvas-border)]">
              <tr v-for="img in images" :key="img.id + img.tag" class="hover:bg-[var(--canvas-row-hover)]">
                <td class="py-2.5 pl-4 pr-3 font-medium text-white">{{ img.repository }}</td>
                <td class="py-2.5 px-3 font-mono text-cyan-300">{{ img.tag }}</td>
                <td class="py-2.5 px-3 font-mono text-zinc-400">{{ img.id }}</td>
                <td class="py-2.5 px-3 text-zinc-300">{{ img.size }}</td>
                <td class="py-2.5 px-3 text-zinc-400">{{ img.created }}</td>
                <td class="py-2.5 pl-3 pr-4 text-right">
                  <button
                    type="button"
                    class="btn-danger btn-sm"
                    @click="removeImage(img)"
                  >
                    {{ t('common.delete') }}
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>

    <!-- 容器日志弹窗 -->
    <Teleport to="body">
      <div
        v-if="logContainer"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="logContainer = null"
      >
        <div class="fluent-popover w-full max-w-4xl max-h-[85vh] rounded-2xl flex flex-col overflow-hidden">
          <div class="flex items-center justify-between px-5 py-3.5 border-b border-[var(--canvas-border)]">
            <div class="text-sm font-semibold text-white">
              {{ t('docker.logsTitle') }} · <code class="text-sky-300">{{ logContainer.name }}</code>
            </div>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="btn-secondary btn-sm"
                @click="fetchLogs(logContainer.id)"
              >
                {{ t('docker.refreshLogs') }}
              </button>
              <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="logContainer = null">
                <X class="w-4 h-4" />
              </button>
            </div>
          </div>
          <pre
            class="flex-1 overflow-auto p-4 bg-[#07090f] font-mono text-xs text-zinc-200 leading-relaxed whitespace-pre-wrap"
          >{{ logsLoading ? t('docker.loadingLogs') : logsText || t('docker.emptyLogs') }}</pre>
        </div>
      </div>
    </Teleport>

    <!-- Compose 编辑与部署弹窗 -->
    <Teleport to="body">
      <div
        v-if="composeModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-5"
        @click.self="composeModalOpen = false"
      >
        <form
          class="fluent-popover w-full max-w-3xl max-h-[90dvh] flex flex-col rounded-2xl overflow-hidden"
          @submit.prevent="submitCompose(true)"
        >
          <div class="px-5 py-3.5 border-b border-[var(--canvas-border)] flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">
              {{ editingCompose ? t('docker.editCompose') : t('docker.newCompose') }}
            </h3>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="composeModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <div class="p-5 space-y-4 overflow-y-auto flex-1">
            <div>
              <label class="block text-xs text-zinc-400 mb-1">{{ t('docker.composeName') }}</label>
              <input
                v-model="composeForm.name"
                required
                :readonly="editingCompose"
                placeholder="my-app"
                class="ui-input ui-input-md font-mono"
              />
            </div>

            <div>
              <label class="block text-xs text-zinc-400 mb-1">{{ t('docker.composeYaml') }}</label>
              <textarea
                v-model="composeForm.content"
                required
                rows="14"
                spellcheck="false"
                class="ui-input ui-input-md font-mono text-xs leading-relaxed"
              />
            </div>

            <label class="inline-flex items-center gap-2 text-xs text-zinc-300 cursor-pointer select-none">
              <input v-model="composeForm.pull" type="checkbox" class="ui-checkbox" />
              <span>{{ t('docker.composePullLatest') }}</span>
            </label>
          </div>

          <div class="px-5 py-3.5 border-t border-[var(--canvas-border)] flex flex-wrap items-center justify-end gap-2">
            <button type="button" class="btn-secondary btn-sm" @click="composeModalOpen = false">
              {{ t('common.cancel') }}
            </button>
            <button type="button" :disabled="savingCompose" class="btn-secondary btn-sm" @click="submitCompose(false)">
              {{ t('docker.composeSaveOnly') }}
            </button>
            <button type="submit" :disabled="savingCompose" class="btn-primary btn-sm">
              {{ savingCompose ? t('docker.composeDeploying') : t('docker.composeDeployBtn') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- 一键上墙到门户桌面弹窗 -->
    <AppFormModal
      :open="publishModalOpen"
      :editing-app="publishDraft"
      @close="publishModalOpen = false"
      @save="confirmPublishToPortal"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import {
  ChevronDown,
  ChevronRight,
  Download,
  Loader2,
  Pencil,
  Play,
  Plus,
  RotateCw,
  Sparkles,
  Square,
  Terminal,
  Trash2,
  X,
} from 'lucide-vue-next'
import {
  apiClient,
  extractApiError,
  type DockerComposeStack,
  type DockerContainer,
  type DockerContainerStats,
  type DockerImage,
  type PortalApp,
  type PortalAppInput,
} from '@/api/client'
import AppFormModal from '@/components/AppFormModal.vue'
import AppHeaderPortal from '@/components/AppHeaderPortal.vue'
import AppLoadingState from '@/components/AppLoadingState.vue'
import FeatureGateCard from '@/components/FeatureGateCard.vue'
import { useAppHeader } from '@/composables/useAppHeader'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'

const { t } = useI18n()
const telemetry = useTelemetryStore()
const portal = usePortalStore()
const toast = useToastStore()

const initialized = ref(false)
const loading = ref(false)
const loadingCompose = ref(false)
useAppHeader({ refresh: { handler: () => loadSummary(), loading } })
const enabled = ref(false)
const helperReachable = ref(false)
const running = ref(false)
const serverVersion = ref('')
const errorMessage = ref('')
const containers = ref<DockerContainer[]>([])
const images = ref<DockerImage[]>([])
const composeStacks = ref<DockerComposeStack[]>([])
const statsById = ref<Record<string, DockerContainerStats>>({})
const activeTab = ref<'containers' | 'compose' | 'images'>('containers')
const busyId = ref('')
const busyCompose = ref('')
const busyComposeAction = ref('')
const expandedStacks = ref<Set<string>>(new Set())

function toggleComposeExpand(name: string) {
  const next = new Set(expandedStacks.value)
  if (next.has(name)) next.delete(name)
  else next.add(name)
  expandedStacks.value = next
}

function stackContainers(name: string): DockerContainer[] {
  return containers.value.filter((c) => c.compose_project === name)
}

const pullImageRef = ref('')
const pullingImage = ref(false)
const pruningImages = ref(false)

const composeModalOpen = ref(false)
const editingCompose = ref(false)
const savingCompose = ref(false)
const composeForm = reactive({
  name: '',
  content: '',
  pull: false,
})

const defaultComposeTemplate = `services:
  app:
    image: nginx:alpine
    restart: unless-stopped
    ports:
      - "8088:80"
`

const logContainer = ref<DockerContainer | null>(null)
const logsText = ref('')
const logsLoading = ref(false)

const publishModalOpen = ref(false)
const publishDraft = ref<PortalApp | null>(null)

const dockerFeature = computed(() => telemetry.features.find((f) => f.id === 'docker') ?? null)
const runningCount = computed(() => containers.value.filter((c) => c.state === 'running').length)

async function loadSummary() {
  loading.value = true
  try {
    await telemetry.fetchFeatures()
    const { data, error } = await apiClient.GET('/api/v1/docker/summary')
    if (error || !data) {
      toast.error(extractApiError(error, '读取 Docker 状态失败'))
      return
    }
    enabled.value = data.enabled
    helperReachable.value = data.helper_reachable
    running.value = data.running
    serverVersion.value = data.server_version ?? ''
    errorMessage.value = data.error_message ?? ''
    containers.value = data.containers ?? []
    images.value = data.images ?? []
    if (data.enabled && data.running) {
      await Promise.all([loadStats(), loadComposeStacks()])
    }
  } finally {
    initialized.value = true
    loading.value = false
  }
}

async function loadStats() {
  const { data } = await apiClient.GET('/api/v1/docker/stats')
  if (!data?.stats) return
  const map: Record<string, DockerContainerStats> = {}
  for (const st of data.stats) {
    if (st.id) map[st.id] = st
    if (st.name) map[st.name] = st
  }
  statsById.value = map
}

async function loadComposeStacks() {
  loadingCompose.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/docker/compose')
    if (!error) {
      composeStacks.value = data?.stacks ?? []
    }
  } finally {
    loadingCompose.value = false
  }
}

function switchToCompose() {
  activeTab.value = 'compose'
  void loadComposeStacks()
}

async function pullImage() {
  const refName = pullImageRef.value.trim()
  if (!refName) return
  pullingImage.value = true
  try {
    const { error } = await apiClient.POST('/api/v1/docker/images/pull', {
      body: { image: refName },
    })
    if (error) {
      toast.error(extractApiError(error))
      return
    }
    toast.success(t('docker.pullSuccess', { image: refName }))
    pullImageRef.value = ''
    await loadSummary()
  } finally {
    pullingImage.value = false
  }
}

async function pruneImages() {
  pruningImages.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/docker/images/prune')
    if (error) {
      toast.error(extractApiError(error))
      return
    }
    toast.success(data?.output || t('docker.pruneSuccess'))
    await loadSummary()
  } finally {
    pruningImages.value = false
  }
}

async function openComposeModal(name?: string) {
  if (name) {
    editingCompose.value = true
    composeForm.name = name
    composeForm.content = ''
    composeForm.pull = false
    const { data, error } = await apiClient.GET('/api/v1/docker/compose/{name}', {
      params: { path: { name } },
    })
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    composeForm.content = data.content ?? ''
  } else {
    editingCompose.value = false
    composeForm.name = ''
    composeForm.content = defaultComposeTemplate
    composeForm.pull = false
  }
  composeModalOpen.value = true
}

async function submitCompose(deploy: boolean) {
  savingCompose.value = true
  try {
    const { error } = await apiClient.POST('/api/v1/docker/compose', {
      body: {
        name: composeForm.name,
        content: composeForm.content,
        deploy,
        pull: composeForm.pull,
      },
    })
    if (error) {
      toast.error(extractApiError(error))
      return
    }
    toast.success(t('docker.composeActionDone', { name: composeForm.name, action: deploy ? 'up -d' : 'save' }))
    composeModalOpen.value = false
    await loadSummary()
  } finally {
    savingCompose.value = false
  }
}

async function runComposeAction(name: string, action: 'up' | 'down' | 'restart' | 'pull') {
  busyCompose.value = name
  busyComposeAction.value = action
  try {
    const { error } = await apiClient.POST('/api/v1/docker/compose/{name}/{action}', {
      params: { path: { name, action } },
    })
    if (error) {
      toast.error(extractApiError(error))
      return
    }
    toast.success(t('docker.composeActionDone', { name, action }))
    await loadSummary()
    void portal.fetchHome()
  } finally {
    busyCompose.value = ''
    busyComposeAction.value = ''
  }
}

async function deleteComposeStack(name: string) {
  if (!window.confirm(t('docker.composeConfirmDelete', { name }))) return
  busyCompose.value = name
  busyComposeAction.value = 'delete'
  try {
    const { error } = await apiClient.DELETE('/api/v1/docker/compose/{name}', {
      params: { path: { name } },
    })
    if (error) {
      toast.error(extractApiError(error))
      return
    }
    composeStacks.value = composeStacks.value.filter((st) => st.name !== name)
    if (expandedStacks.value.has(name)) {
      const next = new Set(expandedStacks.value)
      next.delete(name)
      expandedStacks.value = next
    }
    toast.success(t('docker.composeActionDone', { name, action: 'delete' }))
    await loadSummary()
    void portal.fetchHome()
  } finally {
    busyCompose.value = ''
    busyComposeAction.value = ''
  }
}

async function runAction(c: DockerContainer, action: 'start' | 'stop' | 'restart' | 'remove') {
  if (action === 'remove' && !window.confirm(`确认强制删除容器「${c.name}」吗？此操作不可撤销。`)) {
    return
  }
  busyId.value = c.id
  try {
    const { error } = await apiClient.POST('/api/v1/docker/containers/{id}/{action}', {
      params: { path: { id: c.id, action } },
    })
    if (error) {
      toast.error(extractApiError(error, '执行容器操作失败'))
      return
    }
    toast.success(`容器 ${c.name} 已执行 ${action}`)
    await loadSummary()
  } finally {
    busyId.value = ''
  }
}

async function openLogs(c: DockerContainer) {
  logContainer.value = c
  await fetchLogs(c.id)
}

async function fetchLogs(containerId: string) {
  logsLoading.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/docker/containers/{id}/logs', {
      params: { path: { id: containerId }, query: { tail: 200 } },
    })
    if (error || !data) {
      logsText.value = extractApiError(error, '读取日志失败')
      return
    }
    logsText.value = data.logs
  } finally {
    logsLoading.value = false
  }
}

async function removeImage(img: DockerImage) {
  const label = `${img.repository}:${img.tag}`
  if (!window.confirm(`确认删除本地镜像「${label}」吗？`)) return
  const { error } = await apiClient.DELETE('/api/v1/docker/images/{id}', {
    params: { path: { id: img.id }, query: { force: false } },
  })
  if (error) {
    toast.error(extractApiError(error, '删除镜像失败（可能正被容器占用）'))
    return
  }
  toast.success(`已删除镜像 ${label}`)
  await loadSummary()
}

function openPublishModal(c: DockerContainer) {
  const firstPort = (c.ports ?? [])[0]?.host_port ?? 80
  const host = window.location.hostname || '127.0.0.1'
  publishDraft.value = {
    id: 0,
    title: c.name,
    subtitle: `${c.image} (:${firstPort})`,
    url: `http://${host}:${firstPort}`,
    icon: 'box',
    accent: 'cyan',
    category: 'Docker 应用',
    open_mode: 'new_tab',
    is_home: true,
    is_dock: false,
    is_system: false,
    sort_order: 80,
    dock_order: 80,
    created_at: '',
    updated_at: '',
  }
  publishModalOpen.value = true
}

async function confirmPublishToPortal(payload: PortalAppInput) {
  try {
    await portal.createApp(payload)
    toast.success(`已将「${payload.title}」发布到个人门户桌面！`)
    publishModalOpen.value = false
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '发布失败')
  }
}

watch(
  () => telemetry.featuresTick,
  () => {
    loadSummary()
  },
)

onMounted(() => {
  loadSummary()
})
</script>
