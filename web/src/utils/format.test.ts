import { describe, expect, it } from 'vitest'
import { formatBytes, formatSpeed, formatUptime } from './format'

describe('format utilities', () => {
  it('formats byte sizes cleanly', () => {
    expect(formatBytes(0)).toBe('0 B')
    expect(formatBytes(1024)).toBe('1.0 KB')
    expect(formatBytes(1048576)).toBe('1.0 MB')
  })

  it('formats live network speeds with appropriate units', () => {
    expect(formatSpeed(512)).toEqual({ value: '512', unit: 'B/s' })
    expect(formatSpeed(2048)).toEqual({ value: '2.0', unit: 'KB/s' })
    expect(formatSpeed(5 * 1024 * 1024)).toEqual({ value: '5.00', unit: 'MB/s' })
  })

  it('formats uptime in Chinese day/hour/minute segments', () => {
    expect(formatUptime(0)).toBe('刚刚启动')
    expect(formatUptime(3661)).toBe('1小时 1分')
    expect(formatUptime(90061)).toBe('1天 1小时 1分')
  })
})
