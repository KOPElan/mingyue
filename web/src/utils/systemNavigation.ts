import { Bot, DatabaseBackup, Image, LayoutGrid, ShieldCheck, ShoppingBag, SlidersHorizontal, UserCog, type LucideIcon } from 'lucide-vue-next'
import type { MessageKey } from '@/i18n'

interface SystemSection {
  to: string
  labelKey: MessageKey
  icon: LucideIcon
  description?: MessageKey
}

export const systemNavigation: SystemSection[] = [
  { to: '/system/features', labelKey: 'layout.navFeatures', icon: ShieldCheck, description: 'palette.featuresSub' },
  { to: '/system/portal', labelKey: 'layout.navPortal', icon: LayoutGrid, description: 'palette.portalSettingsSub' },
  { to: '/system/account', labelKey: 'layout.navAccount', icon: UserCog, description: 'palette.accountSub' },
  { to: '/system/apps', labelKey: 'layout.navApps', icon: SlidersHorizontal, description: 'palette.appsSub' },
  { to: '/system/agents', labelKey: 'layout.navAgents', icon: Bot },
  { to: '/system/icons', labelKey: 'layout.navIcons', icon: Image },
  { to: '/system/store', labelKey: 'layout.navStore', icon: ShoppingBag },
  { to: '/system/maintenance', labelKey: 'layout.navMaintenance', icon: DatabaseBackup },
]
