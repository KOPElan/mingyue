import { computed, unref } from 'vue'
import { useAppHeader as useHeader, type AppHeaderRefreshConfig } from '@mingyue-ui/vue'
import { useI18n } from '@/i18n'

export {
  getAppHeaderCenterTargetId,
  getAppHeaderTargetId,
  isAppHeaderTargetMounted,
  registerAppHeaderTarget,
  useAppHeaderSlot,
  type AppHeaderRefreshConfig,
  type AppHeaderTarget,
  type UseAppHeaderReturn,
} from '@mingyue-ui/vue'

// MyAppShell 内置刷新按钮默认使用英文，页面和窗口共享同一个本地化标题。
export function useAppHeader({ refresh }: { refresh?: AppHeaderRefreshConfig }) {
  const { t } = useI18n()
  return useHeader({
    refresh: refresh && {
      ...refresh,
      title: computed(() => unref(refresh.title) || unref(refresh.label) || t('common.refresh')),
    },
  })
}
