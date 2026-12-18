export function formatBytes(bytes: number | undefined | null, decimals = 1): string {
  if (!bytes || bytes <= 0) return '0 B'
  const k = 1024
  const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(k)), units.length - 1)
  const val = bytes / Math.pow(k, i)
  return `${val.toFixed(i === 0 ? 0 : decimals)} ${units[i]}`
}

export function formatSpeed(bytesPerSec: number | undefined | null): { value: string; unit: string } {
  if (!bytesPerSec || bytesPerSec < 1024) {
    return { value: `${Math.max(0, Math.round(bytesPerSec || 0))}`, unit: 'B/s' }
  }
  const kb = bytesPerSec / 1024
  if (kb < 1024) {
    return { value: kb.toFixed(1), unit: 'KB/s' }
  }
  const mb = kb / 1024
  if (mb < 1024) {
    return { value: mb.toFixed(2), unit: 'MB/s' }
  }
  return { value: (mb / 1024).toFixed(2), unit: 'GB/s' }
}

export function formatUptime(seconds: number | undefined | null): string {
  if (!seconds || seconds <= 0) return '刚刚启动'
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const mins = Math.floor((seconds % 3600) / 60)

  const parts: string[] = []
  if (days > 0) parts.push(`${days}天`)
  if (hours > 0) parts.push(`${hours}小时`)
  if (mins > 0 || parts.length === 0) parts.push(`${mins}分`)
  return parts.join(' ')
}
