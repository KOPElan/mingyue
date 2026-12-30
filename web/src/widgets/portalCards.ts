import type { MessageKey } from '@/i18n'

export const widgetCatalog = [
  { type: 'cpu_load', span: 2, titleKey: 'widget.cpu_load.title', descKey: 'widget.cpu_load.desc' },
  { type: 'mem_storage', span: 2, titleKey: 'widget.mem_storage.title', descKey: 'widget.mem_storage.desc' },
  { type: 'network_io', span: 2, titleKey: 'widget.network_io.title', descKey: 'widget.network_io.desc' },
  { type: 'cpu_chart', span: 2, titleKey: 'widget.cpu_chart.title', descKey: 'widget.cpu_chart.desc' },
  { type: 'mem_chart', span: 2, titleKey: 'widget.mem_chart.title', descKey: 'widget.mem_chart.desc' },
  { type: 'net_chart', span: 2, titleKey: 'widget.net_chart.title', descKey: 'widget.net_chart.desc' },
  { type: 'cpu_mini', span: 1, titleKey: 'widget.cpu_mini.title', descKey: 'widget.cpu_mini.desc' },
  { type: 'mem_mini', span: 1, titleKey: 'widget.mem_mini.title', descKey: 'widget.mem_mini.desc' },
  { type: 'disk_mini', span: 1, titleKey: 'widget.disk_mini.title', descKey: 'widget.disk_mini.desc' },
  { type: 'net_mini', span: 1, titleKey: 'widget.net_mini.title', descKey: 'widget.net_mini.desc' },
  { type: 'uptime_mini', span: 1, titleKey: 'widget.uptime_mini.title', descKey: 'widget.uptime_mini.desc' },
  { type: 'load_mini', span: 1, titleKey: 'widget.load_mini.title', descKey: 'widget.load_mini.desc' },
  { type: 'docker_mini', span: 1, titleKey: 'widget.docker_mini.title', descKey: 'widget.docker_mini.desc' },
  { type: 'agents_mini', span: 1, titleKey: 'widget.agents_mini.title', descKey: 'widget.agents_mini.desc' },
  { type: 'cpu_chart_mini', span: 1, titleKey: 'widget.cpu_chart_mini.title', descKey: 'widget.cpu_chart_mini.desc' },
  { type: 'mem_chart_mini', span: 1, titleKey: 'widget.mem_chart_mini.title', descKey: 'widget.mem_chart_mini.desc' },
  { type: 'net_chart_mini', span: 1, titleKey: 'widget.net_chart_mini.title', descKey: 'widget.net_chart_mini.desc' },
  { type: 'top_procs', span: 2, titleKey: 'widget.top_procs.title', descKey: 'widget.top_procs.desc' },
  { type: 'temp_mini', span: 1, titleKey: 'widget.temp_mini.title', descKey: 'widget.temp_mini.desc' },
  { type: 'disk_io_mini', span: 1, titleKey: 'widget.disk_io_mini.title', descKey: 'widget.disk_io_mini.desc' },
  { type: 'services_mini', span: 1, titleKey: 'widget.services_mini.title', descKey: 'widget.services_mini.desc' },
  { type: 'weather_card', span: 2, titleKey: 'widget.weather_card.title', descKey: 'widget.weather_card.desc' },
  { type: 'weather_mini', span: 1, titleKey: 'widget.weather_mini.title', descKey: 'widget.weather_mini.desc' },
] as const satisfies readonly { type: string; span: 1 | 2; titleKey: MessageKey; descKey: MessageKey }[]

export type PortalCardType = typeof widgetCatalog[number]['type']

export function isPortalCardType(type: string): type is PortalCardType {
  return widgetCatalog.some(card => card.type === type)
}
