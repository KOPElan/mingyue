<template>
  <Teleport to="body">
    <div
      v-if="pending"
      class="ui-modal-backdrop fixed inset-0 z-[70] flex items-center justify-center p-4"
      @click.self="close"
    >
      <div class="fluent-popover w-full max-w-md rounded-2xl p-5 sm:p-6 space-y-4">
        <div class="flex items-start justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <AppIcon :icon="pending.app.icon" :accent="pending.app.accent" size="md" class="shrink-0" />
            <div class="min-w-0">
              <h3 class="text-base font-semibold text-white truncate">{{ pending.app.title }}</h3>
              <p class="text-xs mt-0.5" :class="pending.state === 'stopped' ? 'text-amber-300' : 'text-rose-300'">
                {{ pending.state === 'stopped' ? '关联容器未启动' : '关联容器不存在（可能未恢复或已删除）' }}
              </p>
            </div>
          </div>
          <button type="button" class="btn-ghost btn-icon-sm" aria-label="关闭" @click="close">
            <X class="w-4 h-4" />
          </button>
        </div>

        <div class="app-subpanel rounded-xl p-3 text-xs text-zinc-300 space-y-1">
          <div v-if="pending.app.compose_stack" class="font-mono text-zinc-200">
            Compose 栈：{{ pending.app.compose_stack }}
          </div>
          <p class="text-zinc-400 leading-relaxed">
            {{
              pending.state === 'stopped'
                ? '你可以直接一键启动该 Compose 栈，或前往 Docker 页面查看详情日志。'
                : '如果这是迁移后的门户布局，请先将备份的应用数据目录拷回后到 Docker 页面恢复；否则可直接前往应用商店重新安装。'
            }}
          </p>
        </div>

        <div class="flex flex-wrap items-center justify-end gap-2 pt-2 border-t border-[var(--canvas-border)]">
          <button type="button" class="btn-ghost btn-sm" @click="openRawUrl">仍要打开</button>
          <button type="button" class="btn-secondary btn-sm" @click="goDocker">前往 Docker</button>

          <button
            v-if="pending.state === 'stopped'"
            type="button"
            :disabled="starting"
            class="btn-primary btn-sm"
            @click="startStack"
          >
            {{ starting ? '启动中…' : '启动应用' }}
          </button>

          <button
            v-else-if="pending.app.store_app_id"
            type="button"
            class="btn-primary btn-sm"
            @click="goReinstall"
          >
            前往重装
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { X } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import { apiClient, extractApiError } from '@/api/client'
import AppIcon from '@/components/AppIcon.vue'
import { usePortalStore } from '@/stores/portal'
import { useToastStore } from '@/stores/toast'

const portal = usePortalStore()
const router = useRouter()
const toast = useToastStore()

const starting = ref(false)
const pending = computed(() => portal.pendingStoreApp)

function close() {
  portal.clearPendingStoreApp()
}

function openRawUrl() {
  const url = pending.value?.app.url
  close()
  if (url) {
    window.open(url, '_blank', 'noopener,noreferrer')
  }
}

function goDocker() {
  close()
  portal.closeModalApp()
  void router.push('/apps/docker')
}

function goReinstall() {
  const storeAppId = pending.value?.app.store_app_id
  close()
  portal.closeModalApp()
  if (storeAppId) {
    void router.push({ path: '/apps/store', query: { reinstall: storeAppId } })
  } else {
    void router.push('/apps/store')
  }
}

async function startStack() {
  const stackName = pending.value?.app.compose_stack
  if (!stackName) return
  starting.value = true
  try {
    const { error } = await apiClient.POST('/api/v1/docker/compose/{name}/{action}', {
      params: { path: { name: stackName, action: 'up' } },
    })
    if (error) {
      toast.error(extractApiError(error, '启动容器失败'))
      return
    }
    toast.success(`「${stackName}」已启动`)
    await portal.fetchAppStackStatuses()
    close()
  } finally {
    starting.value = false
  }
}
</script>
