<template>
  <Teleport to="body">
    <div
      v-if="pending"
      class="ui-modal-backdrop my-modal-backdrop z-[70] p-4"
      @click.self="close"
    >
      <div class="fluent-popover my-popover w-full max-w-md rounded-2xl p-5 sm:p-6 space-y-4">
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
          <MyButton variant="ghost" size="icon-sm" aria-label="关闭" @click="close">
            <X class="w-4 h-4" />
          </MyButton>
        </div>

        <div class="my-subpanel rounded-xl p-3 text-xs text-zinc-300 space-y-1">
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

        <div class="flex flex-wrap items-center justify-end gap-2 pt-2 border-t border-[var(--my-canvas-border)]">
          <MyButton variant="ghost" size="sm" @click="openRawUrl">仍要打开</MyButton>
          <MyButton variant="secondary" size="sm" @click="goDocker">前往 Docker</MyButton>

          <MyButton
            v-if="pending.state === 'stopped'"
            :disabled="starting"
            variant="primary" size="sm"
            @click="startStack"
          >
            {{ starting ? '启动中…' : '启动应用' }}
          </MyButton>

          <MyButton
            v-else-if="pending.app.store_app_id"
            variant="primary" size="sm"
            @click="goReinstall"
          >
            前往重装
          </MyButton>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { MyButton } from '@mingyue-ui/vue'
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
