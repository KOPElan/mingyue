import { defineAsyncComponent } from 'vue'
import {
  Activity, Bot, Box, Clock, CloudSun, Cpu, Gauge, HardDrive, ListTree, MemoryStick, ServerCog, Thermometer,
} from 'lucide-vue-next'
import { defineWidget } from './defineWidget'
import { widgetCatalog, type PortalCardType } from './portalCards'

const PortalWidgetCard = defineAsyncComponent(() => import('@/components/PortalWidgetCard.vue'))

// Each catalog entry reuses the existing card and its data subscription.
const icons = {
  cpu_load: Cpu, cpu_chart: Cpu, cpu_mini: Cpu, cpu_chart_mini: Cpu,
  mem_storage: MemoryStick, mem_chart: MemoryStick, mem_mini: MemoryStick, mem_chart_mini: MemoryStick,
  network_io: Activity, net_chart: Activity, net_mini: Activity, net_chart_mini: Activity,
  disk_mini: HardDrive, disk_io_mini: HardDrive, docker_mini: Box, agents_mini: Bot,
  temp_mini: Thermometer, load_mini: Gauge, uptime_mini: Clock, top_procs: ListTree,
  services_mini: ServerCog, weather_mini: CloudSun, weather_card: CloudSun,
} satisfies Record<PortalCardType, typeof Cpu>

function destination(type: PortalCardType) {
  switch (type) {
    case 'weather_card': case 'weather_mini': return undefined
    case 'docker_mini': return '/apps/docker'
    case 'agents_mini': return '/apps/agents'
    case 'disk_io_mini': case 'disk_mini': return '/apps/disks'
    default: return '/apps/ops'
  }
}

export const portalWidgets = widgetCatalog.map(({ type, titleKey, span }) => defineWidget({
  id: type, title: titleKey, icon: icons[type],
  component: PortalWidgetCard, props: { type, embedded: true },
  defaultSize: { width: span === 2 ? 360 : 288 },
  openApp: destination(type),
}))
