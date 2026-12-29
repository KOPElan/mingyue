import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { nextTick } from 'vue'
import { apiClient } from '@/api/client'
import { currentLocale } from '@/i18n'
import TerminalPage from './TerminalPage.vue'
import { gate, setup } from './pageTestHarness'

const { open, write } = vi.hoisted(() => ({ open: vi.fn(), write: vi.fn() }))
vi.mock('@xterm/xterm', () => ({
  Terminal: class {
    cols = 92
    rows = 31
    parser = { registerOscHandler: vi.fn() }
    open = open
    write = write
    writeln() {}
    focus() {}
    dispose() {}
    loadAddon() {}
    attachCustomKeyEventHandler() {}
    onData() {}
    onResize() {}
  },
}))
vi.mock('@xterm/addon-fit', () => ({ FitAddon: class { fit() {} } }))
vi.mock('@xterm/addon-web-links', () => ({ WebLinksAddon: class {} }))

const sockets = []
const locale = currentLocale.value
let post
beforeEach(() => {
  sockets.length = 0
  open.mockClear()
  write.mockClear()
  vi.stubGlobal('WebSocket', class {
    constructor(url) {
      this.url = url
      sockets.push(this)
    }
    close = vi.fn()
    send = vi.fn()
  })
  post = vi.spyOn(apiClient, 'POST').mockResolvedValue({ data: { ticket: 'demo' } })
})
afterEach(() => {
  vi.unstubAllGlobals()
  currentLocale.value = locale
})

it('mounts the first terminal before requesting a ticket and displays its first frame', async () => {
  const { w, s } = await setup(TerminalPage)
  expect(open).toHaveBeenCalledOnce()
  expect(w.element.contains(open.mock.calls[0][0])).toBe(true)
  expect(open.mock.invocationCallOrder[0]).toBeLessThan(post.mock.invocationCallOrder[0])
  expect(sockets[0].url).toContain('cols=92&rows=31')
  sockets[0].onopen()
  sockets[0].onmessage({ data: new Uint8Array([36, 32]).buffer })
  expect(write).toHaveBeenCalledWith(new Uint8Array([36, 32]))
  await s.reconnectActiveTab()
  expect(sockets[0].close).toHaveBeenCalledOnce()
  expect(sockets).toHaveLength(2)
  expect(open).toHaveBeenCalledOnce()
})

it('translates open tab labels without recreating sessions', async () => {
  const { w, s } = await setup(TerminalPage)
  await s.createTab()
  for (const [lang, label] of [['en-US', 'Terminal'], ['zh-TW', '終端機'], ['zh-CN', '终端']]) {
    currentLocale.value = lang
    await nextTick()
    expect(w.text()).toContain(label + ' 1')
    expect(w.text()).toContain(label + ' 2')
  }
  expect(sockets).toHaveLength(2)
})

it('ignores a ticket that arrives after the tab closes', async () => {
  const pending = gate()
  post.mockReturnValueOnce(pending.promise)
  const { s } = await setup(TerminalPage)
  s.closeTab(1)
  pending.resolve({ data: { ticket: 'late' } })
  await flushPromises()
  expect(sockets).toHaveLength(0)
})

it('uses only the newest ticket when a reconnect overtakes the initial request', async () => {
  const pending = gate()
  post.mockReturnValueOnce(pending.promise)
  const { s } = await setup(TerminalPage)
  await s.reconnectActiveTab()
  pending.resolve({ data: { ticket: 'stale' } })
  await flushPromises()
  expect(sockets).toHaveLength(1)
  expect(sockets[0].url).toContain('ticket=demo')
})
