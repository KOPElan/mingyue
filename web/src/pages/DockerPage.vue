<template>
  <div class="space-y-4 @container/toolbar">
    <!-- 顶部悬浮液态玻璃分段标签栏 -->
    <AppHeaderCenter
      v-if="enabled && helperReachable && running && !errorMessage"
    >
      <MySegmented
        variant="glass"
        responsive
        :model-value="activeTab"
        :options="[
          { value: 'containers', label: t('docker.tabContainers', { count: containers.length }) },
          { value: 'compose', label: t('docker.tabCompose', { count: composeStacks.length }) },
          { value: 'images', label: t('docker.tabImages', { count: images.length }) },
        ]"
        @update:model-value="switchTab"
      />
    </AppHeaderCenter>

    <!-- 特权未启用引导卡 (CLI 解锁后通过 SSE 自动切换为管理视图！) -->
    <AppFeatureGate v-if="!enabled && dockerFeature" :icon="Box" :feature="dockerFeature" :refresh="loadSummary" />

    <!-- 已启用但 Docker 服务异常提示 -->
    <MyCard
      v-else-if="enabled && (!helperReachable || !running || errorMessage)"
      body-class="gap-[inherit]" class="rounded-2xl p-6 gap-2 border border-amber-400/30"
    >
      <template #header>
        <div class="text-sm font-semibold text-amber-200">{{ t('docker.unavailableTitle') }}</div>
      </template>
      <p class="text-xs text-zinc-300">
        {{ errorMessage || t('docker.unavailableDefault') }}
      </p>
    </MyCard>

    <!-- 容器与镜像管理主工作区 -->
    <template v-else-if="enabled">
      <div
        v-if="running || activeTab === 'compose' || activeTab === 'images'"
        :class="activeTab === 'images' ? 'app-toolbar' : 'flex flex-wrap items-center justify-between gap-2.5'"
      >
        <MyCapsule
          v-if="running"
          class="app-toolbar-start h-9 px-3.5 gap-2 text-xs text-zinc-200 font-medium"
          :title="engineLabel"
        >
          <span class="w-1.5 h-1.5 rounded-full bg-emerald-400 shadow-[0_0_6px_rgba(52,211,153,0.65)] shrink-0" />
          <span class="truncate">
            <span :class="{ '@max-md/toolbar:hidden': activeTab === 'images' }">{{ engineVersion }} · </span>{{ runningLabel }}
          </span>
        </MyCapsule>

        <MyForm v-if="activeTab === 'images'" :busy="pullingImage" @submit="pullImage"
          class="app-toolbar-center w-md">
          <MyInputGroup class="rounded-full pl-3.5 pr-0.5 focus-within:border-[var(--my-accent-top)]">
            <template #prefix><Box class="size-4" aria-hidden="true" /></template>
            <MyInput v-model="pullImageRef" size="sm" class="self-stretch"
              autocomplete="off" autocapitalize="none" :spellcheck="false"
              :aria-label="t('docker.imageLabel')" :placeholder="t('docker.pullPlaceholder')" />
            <template #suffix>
              <MyButton type="submit" :disabled="!pullImageRef.trim()" :loading="pullingImage" variant="primary" size="sm">
                <Download v-if="!pullingImage" class="size-3.5" />
                <span>{{ pullingImage ? t('docker.pulling') : t('docker.pullBtn') }}</span>
              </MyButton>
            </template>
          </MyInputGroup>
        </MyForm>

        <MyButton
          v-if="activeTab === 'images'"
          :disabled="pruningImages"
          variant="secondary" class="app-toolbar-end h-9 px-3.5"
          @click="pruneImages"
        >
          <Trash2 class="w-3.5 h-3.5 text-amber-400" />
          <span>{{ pruningImages ? t('docker.pruning') : t('docker.pruneBtn') }}</span>
        </MyButton>

        <MyButton
          v-else-if="activeTab === 'compose'"
          variant="primary" class="h-[36px] px-4 shrink-0"
          @click="openComposeModal()"
        >
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('docker.newCompose') }}</span>
        </MyButton>
      </div>

      <!-- 容器列表 -->
      <section v-if="activeTab === 'containers'" class="space-y-3">
        <MyEmptyState v-if="containers.length === 0" title="" :description="t('docker.emptyContainers')" class="my-panel rounded-2xl" />

        <MyPanel
          v-for="c in containers"
          :key="c.id"
          class="rounded-2xl p-4 flex flex-wrap items-center justify-between gap-4"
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
            <MyButton
              v-if="(c.ports ?? []).length > 0"
              variant="soft" size="sm"
              @click="openPublishModal(c)"
            >
              <Sparkles class="w-3.5 h-3.5" />
              <span>{{ t('docker.publishToPortal') }}</span>
            </MyButton>

            <MyButton
              v-if="c.state !== 'running'"
              :disabled="busyId === c.id"
              variant="secondary" size="sm"
              @click="runAction(c, 'start')"
            >
              <Play class="w-3.5 h-3.5 text-emerald-400" />
              <span>{{ t('docker.start') }}</span>
            </MyButton>

            <MyButton
              v-if="c.state === 'running'"
              :disabled="busyId === c.id"
              variant="secondary" size="sm"
              @click="runAction(c, 'stop')"
            >
              <Square class="w-3.5 h-3.5 text-amber-400" />
              <span>{{ t('docker.stop') }}</span>
            </MyButton>

            <MyButton
              :disabled="busyId === c.id"
              variant="secondary" size="sm"
              @click="runAction(c, 'restart')"
            >
              <RotateCw class="w-3.5 h-3.5" />
              <span>{{ t('docker.restart') }}</span>
            </MyButton>

            <MyButton
              variant="secondary" size="sm"
              @click="openLogs(c)"
            >
              <Terminal class="w-3.5 h-3.5" />
              <span>{{ t('docker.logs') }}</span>
            </MyButton>

            <MyButton
              :disabled="busyId === c.id"
              :title="t('docker.deleteContainer')" :aria-label="t('docker.deleteContainer')"
              variant="ghost" size="icon-sm" class="hover:!bg-rose-500/18 hover:!text-rose-400"
              @click="runAction(c, 'remove')"
            >
              <Trash2 class="w-3.5 h-3.5" />
            </MyButton>
          </div>
        </MyPanel>
      </section>

      <!-- Compose 栈列表 -->
      <section v-else-if="activeTab === 'compose'" class="space-y-3">
        <AppLoadingState v-if="loadingCompose && composeStacks.length === 0" />
        <MyEmptyState v-else-if="composeStacks.length === 0" title="" :description="t('docker.emptyCompose')" class="my-panel rounded-2xl">
          <template #actions>
            <MyButton variant="primary" size="sm" @click="openComposeModal()">
              <Plus class="w-3.5 h-3.5" />
              <span>{{ t('docker.newCompose') }}</span>
            </MyButton>
          </template>
        </MyEmptyState>

        <MyPanel
          v-for="st in composeStacks"
          :key="st.name"
          class="rounded-2xl overflow-hidden"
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
              <MyButton
                v-if="st.managed"
                variant="secondary" size="xs"
                @click="openComposeModal(st.name)"
              >
                <Pencil class="w-3 h-3" />
                <span>{{ t('common.edit') }}</span>
              </MyButton>
              <MyButton
                :disabled="!!busyCompose"
                variant="soft" size="xs"
                @click="runComposeAction(st.name, 'up')"
              >
                <Loader2 v-if="busyCompose === st.name && busyComposeAction === 'up'" class="w-3 h-3 animate-spin" />
                <Play v-else class="w-3 h-3" />
                <span>{{ t('docker.composeUp') }}</span>
              </MyButton>
              <MyButton
                :disabled="!!busyCompose"
                variant="secondary" size="xs"
                @click="runComposeAction(st.name, 'pull')"
              >
                <Loader2 v-if="busyCompose === st.name && busyComposeAction === 'pull'" class="w-3 h-3 animate-spin" />
                <Download v-else class="w-3 h-3" />
                <span>{{ t('docker.composePull') }}</span>
              </MyButton>
              <MyButton
                :disabled="!!busyCompose"
                variant="secondary" size="xs"
                @click="runComposeAction(st.name, 'restart')"
              >
                <Loader2 v-if="busyCompose === st.name && busyComposeAction === 'restart'" class="w-3 h-3 animate-spin" />
                <RotateCw v-else class="w-3 h-3" />
                <span>{{ t('docker.composeRestart') }}</span>
              </MyButton>
              <MyButton :disabled="!!busyCompose" variant="secondary" size="xs" @click="runComposeAction(st.name, 'stop')">
                <Loader2 v-if="busyCompose === st.name && busyComposeAction === 'stop'" class="w-3 h-3 animate-spin" />
                <Square v-else class="w-3 h-3" />
                <span>{{ t('docker.stop') }}</span>
              </MyButton>
              <MyButton :disabled="!!busyCompose" variant="secondary" size="xs" @click="runComposeAction(st.name, 'down')">
                <Loader2 v-if="busyCompose === st.name && busyComposeAction === 'down'" class="w-3 h-3 animate-spin" />
                <span>{{ t('docker.composeDown') }}</span>
              </MyButton>
              <MyButton
                v-if="st.managed && st.managed_dir"
                :disabled="!!busyCompose"
                variant="danger" size="xs"
                @click="openPurge(st)"
              >
                <Trash2 class="w-3.5 h-3.5" />
                {{ t('docker.purge') }}
              </MyButton>
            </div>
          </div>

          <!-- 展开的已部署容器列表 -->
          <div
            v-if="expandedStacks.has(st.name)"
            class="border-t border-[var(--my-canvas-border)] bg-[var(--my-canvas-sub)] px-4 py-3 space-y-2"
          >
            <div v-if="stackContainers(st.name).length === 0" class="text-xs text-zinc-500 py-2 text-center">
              {{ t('docker.composeNoContainers') }}
            </div>
            <MyPanel
              v-for="c in stackContainers(st.name)"
              :key="c.id"
              class="flex flex-wrap items-center justify-between gap-3 rounded-xl hover:bg-[var(--my-canvas-row-hover)] px-3 py-2 text-xs transition-colors"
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
                <MyButton
                  v-if="c.state !== 'running'"
                  :disabled="busyId === c.id"
                  variant="ghost" size="icon-sm" class="hover:!text-emerald-300"
                  :title="t('docker.start')"
                  @click="runAction(c, 'start')"
                >
                  <Play class="w-3.5 h-3.5" />
                </MyButton>
                <MyButton
                  v-else
                  :disabled="busyId === c.id"
                  variant="ghost" size="icon-sm" class="hover:!text-amber-300"
                  :title="t('docker.stop')"
                  @click="runAction(c, 'stop')"
                >
                  <Square class="w-3.5 h-3.5" />
                </MyButton>
                <MyButton
                  :disabled="busyId === c.id"
                  variant="ghost" size="icon-sm"
                  :title="t('docker.restart')"
                  @click="runAction(c, 'restart')"
                >
                  <RotateCw class="w-3.5 h-3.5" />
                </MyButton>
                <MyButton
                  variant="ghost" size="icon-sm"
                  :title="t('docker.logs')"
                  @click="openLogs(c)"
                >
                  <Terminal class="w-3.5 h-3.5" />
                </MyButton>
                <MyButton
                  v-if="(c.ports ?? []).length > 0"
                  variant="ghost" size="icon-sm" class="hover:!text-sky-300"
                  :title="t('docker.publishToPortal')"
                  @click="openPublishModal(c)"
                >
                  <Sparkles class="w-3.5 h-3.5" />
                </MyButton>
              </div>
            </MyPanel>
          </div>
        </MyPanel>
      </section>

      <!-- 镜像列表 -->
      <MyPanel as="section" v-else class="rounded-2xl overflow-hidden">
        <MyEmptyState v-if="images.length === 0" title="" :description="t('docker.emptyImages')" />
        <MyDataTable
          responsive
          :label="t('docker.tabImages', { count: images.length })"
          v-else
          :columns="imageColumns"
          :rows="images"
          :row-key="image => [image.repository, image.tag, image.id].join('/')"
          class="text-xs"
        >
          <template #cell-repository="{ row: img }">
            <span class="font-medium text-white">{{ img.repository }}</span>
          </template>
          <template #cell-tag="{ row: img }">
            <span class="font-mono text-cyan-300">{{ img.tag }}</span>
          </template>
          <template #cell-id="{ row: img }">
            <span class="font-mono text-zinc-400">{{ img.id }}</span>
          </template>
          <template #cell-size="{ row: img }">
            <span class="text-zinc-300">{{ img.size }}</span>
          </template>
          <template #cell-created="{ row: img }">
            <span class="text-zinc-400">{{ img.created }}</span>
          </template>
          <template #cell-actions="{ row: img }">
            <MyButton
              variant="danger" size="sm"
              @click="removeImage(img as DockerImage)"
            >
              {{ t('common.delete') }}
            </MyButton>
          </template>
        </MyDataTable>
      </MyPanel>
    </template>

    <!-- 容器日志弹窗 -->
    <MyModal
      v-if="logContainer"
      :open="true"
      @update:open="logContainer = null"
      :title="t('docker.logsTitle') + ' · ' + logContainer.name"
      :close-label="t('common.close')"
      width="56rem"
      :z-index="50"
    >
      <template #header>
        <div class="min-w-0 flex-1 flex flex-wrap items-center justify-between gap-2">
          <div class="text-sm font-semibold text-white">
            {{ t('docker.logsTitle') }} · <code class="text-sky-300">{{ logContainer.name }}</code>
          </div>
          <div class="flex items-center gap-2">
            <MyButton
              variant="secondary" size="sm"
              @click="fetchLogs(logContainer.id)"
            >
              {{ t('docker.refreshLogs') }}
            </MyButton>
          </div>
        </div>
      </template>

      <pre
        class="flex-1 overflow-auto p-4 keep-light-text app-code-surface font-mono text-xs text-zinc-200 leading-relaxed whitespace-pre-wrap"
      >{{ logsLoading ? t('docker.loadingLogs') : logsText || t('docker.emptyLogs') }}</pre>
    </MyModal>

    <MyModal
      v-if="purgeTarget"
      :open="true" :title="t('docker.purge')" :close-label="t('common.close')"
      width="30rem" :close-disabled="!!busyCompose" @update:open="purgeTarget = null"
    >
      <MyForm :id="purgeFormId" class="gap-4" @submit="deleteComposeStack">
        <p class="text-sm">{{ t('docker.composeConfirmDelete', { name: purgeTarget.name }) }}</p>
        <MyPanel sub class="font-mono text-sm break-all p-3">{{ purgeTarget.dir }}</MyPanel>
        <MyFormField :for-id="purgeFormId + '-name'" :label="t('docker.confirmName', { name: purgeTarget.name })" required v-slot="{ control }">
          <MyInput v-bind="control" v-model="purgeName" data-my-autofocus autocomplete="off" autocapitalize="none" :disabled="!!busyCompose" />
        </MyFormField>
        <p v-if="purgeError" role="alert" class="text-danger text-sm wrap-anywhere">{{ purgeError }}</p>
      </MyForm>
      <template #footer>
        <MyButton variant="secondary" size="sm" :disabled="!!busyCompose" @click="purgeTarget = null">{{ t('common.cancel') }}</MyButton>
        <MyButton type="submit" :form="purgeFormId" variant="danger-solid" size="sm" :loading="!!busyCompose"
          :disabled="!!busyCompose || purgeName !== purgeTarget.name">{{ t('docker.purge') }}</MyButton>
      </template>
    </MyModal>

    <!-- Compose 编辑与部署弹窗 -->
    <MyModal
      v-model:open="composeModalOpen"
      :title="editingCompose ? t('docker.editCompose') : t('docker.newCompose')"
      :close-label="t('common.close')"
      width="48rem"
      :z-index="50"
      :close-disabled="savingCompose"
    >
      <MyForm native-validation :id="composeFormId" class="gap-4" @submit="submitCompose(true)">
        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('docker.composeName') }}</label>
          <MyInput
            v-model="composeForm.name"
            required
            :readonly="editingCompose"
            placeholder="my-app"
            class="font-mono"
          />
        </div>

        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('docker.composeYaml') }}</label>
          <MyTextarea
            v-model="composeForm.content"
            required
            :rows="14"
            spellcheck="false"
            class="font-mono text-xs leading-relaxed"
          />
        </div>

        <MyCheckbox v-model="composeForm.pull" class="text-xs text-zinc-300 select-none">{{ t('docker.composePullLatest') }}</MyCheckbox>
      </MyForm>

      <template #footer>
        <MyButton :disabled="savingCompose" variant="secondary" size="sm" @click="composeModalOpen = false">
          {{ t('common.cancel') }}
        </MyButton>
        <MyButton :disabled="savingCompose" variant="secondary" size="sm" @click="submitCompose(false)">
          {{ t('docker.composeSaveOnly') }}
        </MyButton>
        <MyButton type="submit" :form="composeFormId" :disabled="savingCompose" variant="primary" size="sm">
          {{ savingCompose ? t('docker.composeDeploying') : t('docker.composeDeployBtn') }}
        </MyButton>
      </template>
    </MyModal>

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
import AppHeaderCenter from '@/components/AppHeaderCenter.vue'
import { onAppLaunch } from '@/composables/useAppLaunch'
import { confirmAction } from '@/composables/useAppDialog'
import { useAppHeader, MyButton, MyForm, MyFormField, MyInputGroup, MyCapsule, MyCard, MyCheckbox, MyDataTable, MyEmptyState, MyInput, MyModal, MyPanel, MySegmented, MyTextarea, type MyTableColumn } from '@mingyue-ui/vue'
import { useId, computed, reactive, ref, watch } from 'vue'
import {
  Box,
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
import AppLoadingState from '@/components/AppLoadingState.vue'
import AppFeatureGate from '@/components/AppFeatureGate.vue'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'

const { t } = useI18n()
const composeFormId = useId()
const purgeFormId = useId()
const purgeTarget = ref<{ name: string; dir: string } | null>(null)
const purgeName = ref('')
const purgeError = ref('')

const imageColumns = computed<MyTableColumn[]>(() => [
  { key: 'repository', label: t('docker.colRepo') },
  { key: 'tag', label: t('docker.colTag') },
  { key: 'id', label: t('docker.colId') },
  { key: 'size', label: t('docker.colSize') },
  { key: 'created', label: t('docker.colCreated') },
  { key: 'actions', label: t('files.colActions'), align: 'right' },
])

const telemetry = useTelemetryStore()
const portal = usePortalStore()
const toast = useToastStore()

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
const runningLabel = computed(() => t('docker.runningSummary', { running: runningCount.value, total: containers.value.length }))
const engineVersion = computed(() => serverVersion.value ? `Engine v${serverVersion.value}` : 'Engine')
const engineLabel = computed(() => `${engineVersion.value} · ${runningLabel.value}`)

async function loadSummary() {
  loading.value = true
  try {
    const [, { data, error }] = await Promise.all([telemetry.fetchFeatures(), apiClient.GET('/api/v1/docker/summary')])
    if (error || !data) {
      toast.error(extractApiError(error, t('docker.loadFailed')))
      return false
    }
    enabled.value = data.enabled
    if (!enabled.value && !dockerFeature.value) return false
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

function switchTab(tab: string) {
  if (tab !== 'containers' && tab !== 'compose' && tab !== 'images') return
  activeTab.value = tab
  if (tab === 'compose') void loadComposeStacks()
}

async function pullImage() {
  const refName = pullImageRef.value.trim()
  if (pullingImage.value || !refName) return
  pullingImage.value = true
  try {
    const { error } = await apiClient.POST('/api/v1/docker/images/pull', {
      body: { image: refName },
    })
    if (error) {
      toast.error(extractApiError(error, t('docker.actionFailed')))
      return
    }
    toast.success(t('docker.pullSuccess', { image: refName }))
    if (pullImageRef.value.trim() === refName) pullImageRef.value = ''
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
      toast.error(extractApiError(error, t('docker.actionFailed')))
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
      toast.error(extractApiError(error, t('docker.actionFailed')))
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
      toast.error(extractApiError(error, t('docker.actionFailed')))
      return
    }
    toast.success(t('docker.composeActionDone', { name: composeForm.name, action: deploy ? 'up -d' : 'save' }))
    composeModalOpen.value = false
    await loadSummary()
  } finally {
    savingCompose.value = false
  }
}

async function runComposeAction(name: string, action: 'up' | 'stop' | 'down' | 'restart' | 'pull') {
  if (action === 'down' && !(await confirmAction(t('docker.confirmDown', { name })))) return
  if (busyCompose.value) return
  busyCompose.value = name
  busyComposeAction.value = action
  try {
    const { data, error } = await apiClient.POST('/api/v1/docker/compose/{name}/{action}', {
      params: { path: { name, action } },
    })
    if (error || !data?.ok) {
      toast.error(extractApiError(error, t('docker.actionFailed')))
      return
    }
    toast.success(t('docker.composeActionDone', { name, action }))
    await loadSummary()
    void portal.fetchHome()
  } catch {
    toast.error(t('docker.actionFailed'))
  } finally {
    busyCompose.value = ''
    busyComposeAction.value = ''
  }
}

function openPurge(stack: DockerComposeStack) {
  if (!stack.managed || !stack.managed_dir || busyCompose.value) return
  purgeName.value = ''
  purgeError.value = ''
  purgeTarget.value = { name: stack.name, dir: stack.managed_dir }
}

async function deleteComposeStack() {
  if (!purgeTarget.value || busyCompose.value || purgeName.value !== purgeTarget.value.name) return
  const { name, dir } = purgeTarget.value
  purgeError.value = ''
  busyCompose.value = name
  busyComposeAction.value = 'delete'
  try {
    const { data, error } = await apiClient.DELETE('/api/v1/docker/compose/{name}', {
      params: { path: { name }, query: { expected_dir: dir } },
    })
    if (error || !data?.ok) {
      purgeError.value = t('docker.purgeFailed') + ' ' + extractApiError(error, '')
      return
    }
    purgeTarget.value = null
    composeStacks.value = composeStacks.value.filter((st) => st.name !== name)
    if (expandedStacks.value.has(name)) {
      const next = new Set(expandedStacks.value)
      next.delete(name)
      expandedStacks.value = next
    }
    toast.success(t('docker.purged', { name }))
    void loadSummary()
    void portal.fetchHome()
  } catch {
    purgeError.value = t('docker.purgeFailed')
  } finally {
    busyCompose.value = ''
    busyComposeAction.value = ''
  }
}

async function runAction(c: DockerContainer, action: 'start' | 'stop' | 'restart' | 'remove') {
  if (action === 'remove' && !(await confirmAction(t('docker.confirmContainer', { name: c.name })))) {
    return
  }
  busyId.value = c.id
  try {
    const { error } = await apiClient.POST('/api/v1/docker/containers/{id}/{action}', {
      params: { path: { id: c.id, action } },
    })
    if (error) {
      toast.error(extractApiError(error, t('docker.actionFailed')))
      return
    }
    toast.success(t('docker.containerDone', { name: c.name, action }))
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
      logsText.value = extractApiError(error, t('docker.logsFailed'))
      return
    }
    logsText.value = data.logs
  } finally {
    logsLoading.value = false
  }
}

async function removeImage(img: DockerImage) {
  const label = `${img.repository}:${img.tag}`
  if (!(await confirmAction(t('docker.confirmImage', { image: label })))) return
  const { error } = await apiClient.DELETE('/api/v1/docker/images/{id}', {
    params: { path: { id: img.id }, query: { force: false } },
  })
  if (error) {
    toast.error(extractApiError(error, t('docker.imageFailed')))
    return
  }
  toast.success(t('docker.removedImage', { image: label }))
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
    toast.success(t('docker.published', { title: payload.title }))
    publishModalOpen.value = false
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('docker.publishFailed'))
  }
}

watch(
  () => telemetry.featuresTick,
  () => {
    loadSummary()
  },
)

onAppLaunch(loadSummary)
</script>
