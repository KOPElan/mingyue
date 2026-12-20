import { computed, inject, onBeforeUnmount, onMounted, reactive, ref, shallowRef, unref, type Component, type ComputedRef, type MaybeRef } from 'vue'

export type AppHeaderTarget = 'modal' | 'page'

export interface AppHeaderRefreshConfig {
  /** 刷新回调，支持返回 Promise 自动驱动转圈状态 */
  handler: () => unknown | Promise<unknown>
  /** 可选按钮文字，默认使用 i18n common.refresh */
  label?: MaybeRef<string | undefined>
  /** 可选 tooltip 提示 */
  title?: MaybeRef<string | undefined>
  /** 可选图标组件，默认使用 RefreshCw */
  icon?: Component
  /** 可选外部 loading 状态（会与内部 Promise 状态合并） */
  loading?: MaybeRef<boolean | undefined>
  /** 可选禁用状态 */
  disabled?: MaybeRef<boolean | undefined>
}

interface RefreshSlotState {
  id: symbol
  config: AppHeaderRefreshConfig
}

const slotStates = {
  modal: shallowRef<RefreshSlotState | null>(null),
  page: shallowRef<RefreshSlotState | null>(null),
}

const slotSpinning = reactive<Record<AppHeaderTarget, boolean>>({
  modal: false,
  page: false,
})

const mountedTargets = reactive<Record<AppHeaderTarget, boolean>>({
  modal: false,
  page: false,
})

export function registerAppHeaderTarget(target: AppHeaderTarget) {
  onMounted(() => {
    mountedTargets[target] = true
  })
  onBeforeUnmount(() => {
    mountedTargets[target] = false
  })
}

export function isAppHeaderTargetMounted(target: AppHeaderTarget): boolean {
  return mountedTargets[target]
}

export function getAppHeaderTargetId(target: AppHeaderTarget): string {
  return target === 'modal' ? 'app-header-extra-modal' : 'app-header-extra-page'
}

export function getAppHeaderCenterTargetId(target: AppHeaderTarget): string {
  return target === 'modal' ? 'app-header-center-modal' : 'app-header-center-page'
}

export function useAppHeaderSlot(target: AppHeaderTarget) {
  const active = computed(() => slotStates[target].value?.config ?? null)
  const label = computed(() => unref(active.value?.label))
  const title = computed(() => unref(active.value?.title))
  const icon = computed(() => active.value?.icon)
  const loading = computed(() => Boolean(slotSpinning[target] || unref(active.value?.loading)))
  const disabled = computed(() => Boolean(loading.value || unref(active.value?.disabled)))

  async function triggerRefresh() {
    const cfg = slotStates[target].value?.config
    if (!cfg || loading.value || unref(cfg.disabled)) return
    slotSpinning[target] = true
    try {
      await cfg.handler()
    } finally {
      slotSpinning[target] = false
    }
  }

  return {
    active,
    label,
    title,
    icon,
    loading,
    disabled,
    triggerRefresh,
  }
}

export interface UseAppHeaderReturn {
  target: AppHeaderTarget
  isTargetMounted: ComputedRef<boolean>
  triggerRefresh: () => Promise<void>
  refreshing: ComputedRef<boolean>
}

/**
 * 供核心应用声明公共标题栏能力（刷新按钮等）。
 * 自动识别当前是弹窗 Modal 模式还是独立全屏页模式，并在组件卸载时自动清理。
 */
export function useAppHeader(options: { refresh?: AppHeaderRefreshConfig }): UseAppHeaderReturn {
  const inModal = inject<boolean>('inAppModal', false)
  const target: AppHeaderTarget = inModal ? 'modal' : 'page'
  const ownerId = Symbol('app-header-owner')
  const localSpinning = ref(false)

  if (options.refresh) {
    slotStates[target].value = { id: ownerId, config: options.refresh }
  }

  onBeforeUnmount(() => {
    if (slotStates[target].value?.id === ownerId) {
      slotStates[target].value = null
      slotSpinning[target] = false
    }
  })

  async function triggerRefresh() {
    const cfg = options.refresh
    if (!cfg || localSpinning.value || unref(cfg.disabled)) return
    localSpinning.value = true
    slotSpinning[target] = true
    try {
      await cfg.handler()
    } finally {
      localSpinning.value = false
      slotSpinning[target] = false
    }
  }

  return {
    target,
    isTargetMounted: computed(() => mountedTargets[target]),
    triggerRefresh,
    refreshing: computed(() => Boolean(localSpinning.value || slotSpinning[target])),
  }
}
