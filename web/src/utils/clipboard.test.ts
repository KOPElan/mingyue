import { describe, expect, it, vi } from 'vitest'
import { copyToClipboard } from './clipboard'

describe('copyToClipboard', () => {
  it('returns false on empty text', async () => {
    expect(await copyToClipboard('')).toBe(false)
  })

  it('falls back to document.execCommand when not in a secure context', async () => {
    const originalIsSecure = window.isSecureContext
    Object.defineProperty(window, 'isSecureContext', { value: false, configurable: true })

    const execMock = vi.fn().mockReturnValue(true)
    const originalExec = document.execCommand
    document.execCommand = execMock

    try {
      const ok = await copyToClipboard('sudo mingyue feature enable disk')
      expect(ok).toBe(true)
      expect(execMock).toHaveBeenCalledWith('copy')
    } finally {
      document.execCommand = originalExec
      Object.defineProperty(window, 'isSecureContext', { value: originalIsSecure, configurable: true })
    }
  })
})
