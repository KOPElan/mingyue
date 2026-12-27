import {
  computed,
  onBeforeUnmount,
  shallowRef,
  unref,
  type Component,
  type MaybeRef,
} from 'vue'
import {
  getAppHeaderCenterTargetId,
  getAppHeaderTargetId,
  isAppHeaderTargetMounted,
  registerAppHeaderTarget,
  useAppHeader as useMyAppHeader,
  useAppHeaderSlot as useMyAppHeaderSlot,
  type AppHeaderRefreshConfig as MyAppHeaderRefreshConfig,
  type AppHeaderTarget,
  type UseAppHeaderReturn,
} from '@mingyue-ui/vue'

export type { AppHeaderTarget, UseAppHeaderReturn }
export {
  getAppHeaderCenterTargetId,
  getAppHeaderTargetId,
  isAppHeaderTargetMounted,
  registerAppHeaderTarget,
}

export interface AppHeaderRefreshConfig extends MyAppHeaderRefreshConfig {
  /** 可选按钮文字，默认使用 i18n common.refresh */
  label?: MaybeRef<string | undefined>
  /** 可选图标组件，默认使用 RefreshCw */
  icon?: Component
}

interface RefreshMetaState {
  id: symbol
  label?: MaybeRef<string | undefined>
  icon?: Component
}

const metaStates = {
  modal: shallowRef<RefreshMetaState | null>(null),
  page: shallowRef<RefreshMetaState | null>(null),
}

export function useAppHeaderSlot(target: AppHeaderTarget) {
  const slot = useMyAppHeaderSlot(target)
  const meta = computed(() => metaStates[target].value)
  const label = computed(() => unref(meta.value?.label))
  const icon = computed(() => meta.value?.icon)

  return {
    ...slot,
    label,
    icon,
  }
}

/**
 * 供核心应用声明公共标题栏能力（刷新按钮等）。
 * 基于 @mingyue-ui/vue 的 useAppHeader，并保留可选 label/icon 扩展元数据。
 */
export function useAppHeader(options: { refresh?: AppHeaderRefreshConfig }): UseAppHeaderReturn {
  const refreshConfig = options.refresh
  const ownerId = Symbol('app-header-meta-owner')

  const ret = useMyAppHeader({
    refresh: refreshConfig
      ? {
          handler: refreshConfig.handler,
          title: computed(() => unref(refreshConfig.title) ?? unref(refreshConfig.label)),
          loading: refreshConfig.loading,
          disabled: refreshConfig.disabled,
        }
      : undefined,
  })

  if (refreshConfig) {
    metaStates[ret.target].value = {
      id: ownerId,
      label: refreshConfig.label,
      icon: refreshConfig.icon,
    }
  }

  onBeforeUnmount(() => {
    if (metaStates[ret.target].value?.id === ownerId) {
      metaStates[ret.target].value = null
    }
  })

  return ret
}
