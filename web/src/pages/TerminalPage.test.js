import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { apiClient } from '@/api/client'
import { currentLocale, t } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { useTerminalSessions } from '@/stores/terminalSessions'
import { useWidgetStore } from '@/stores/widgets'
import { useTelemetryStore } from '@/stores/telemetry'
import * as dialog from '@/composables/useAppDialog'
import TerminalWidget from '@/components/widgets/TerminalWidget.vue'
import TerminalPage from './TerminalPage.vue'
import { gate, setup } from './pageTestHarness'

const mountTerminal = () => setup(TerminalPage, { TerminalViewport: false })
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
    onData(callback) { inputs.push(callback) }
    onResize() {}
  },
}))
vi.mock('@xterm/addon-fit', () => ({ FitAddon: class { fit() {} } }))
vi.mock('@xterm/addon-web-links', () => ({ WebLinksAddon: class {} }))

const sockets = []
const inputs = []
const locale = currentLocale.value
let post
beforeEach(() => {
  localStorage.clear()
  const session = useSessionStore()
  session.authenticated = true
  session.user = { id: 1, created_at: 'test' }
  sockets.length = 0
  inputs.length = 0
  open.mockClear()
  write.mockClear()
  vi.stubGlobal('ResizeObserver', class { observe() {}; disconnect() {} })
  vi.stubGlobal('WebSocket', class {
    static OPEN = 1
    readyState = 1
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
  const { w, s } = await mountTerminal()
  expect(open).toHaveBeenCalledOnce()
  const viewport = w.get('.terminal-viewport')
  expect(viewport.element).toBe(open.mock.calls[0][0].parentElement)
  expect(viewport.element.parentElement.nextElementSibling).toBe(w.get('.terminal-status').element)
  expect(w.get('.terminal-status').classes()).toContain('shrink-0')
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
  const { w, s } = await mountTerminal()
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
  const { s } = await mountTerminal()
  s.closeTab(1)
  pending.resolve({ data: { ticket: 'late' } })
  await flushPromises()
  expect(sockets).toHaveLength(0)
})

it('uses only the newest ticket when a reconnect overtakes the initial request', async () => {
  const pending = gate()
  post.mockReturnValueOnce(pending.promise)
  const { s } = await mountTerminal()
  await s.reconnectActiveTab()
  pending.resolve({ data: { ticket: 'stale' } })
  await flushPromises()
  expect(sockets).toHaveLength(1)
  expect(sockets[0].url).toContain('ticket=demo')
})

async function mountWidget(page) {
  const widget = mount(TerminalWidget, {
    props: { widget: useWidgetStore().get('terminal') },
    global: { plugins: [page.vm.$router], stubs: { teleport: true } },
  })
  await flushPromises()
  return widget
}

it('moves one terminal into a widget and back without affecting other tabs or requesting another ticket', async () => {
  const { s, w } = await mountTerminal()
  await s.createTab()
  sockets[1].onopen()
  const host = open.mock.calls[1][0]
  s.detachActiveTab()
  const widget = await mountWidget(w)
  expect(s.activeTabId).toBe(1)
  expect(widget.get('.terminal-viewport').element).toBe(host.parentElement)
  s.detachActiveTab() // an existing detached session must never be overwritten
  expect(s.tabs.map(tab => tab.id)).toEqual([1])
  await widget.get(`[aria-label="${t('widget.fold')}"]`).trigger('click')
  sockets[1].onmessage({ data: new Uint8Array([65]).buffer })
  expect(write).toHaveBeenCalledWith(new Uint8Array([65]))
  await widget.get(`[aria-label="${t('widget.expand')}"]`).trigger('click')
  inputs[1]('x')
  expect(sockets[1].send).toHaveBeenCalledWith(new TextEncoder().encode('x'))
  expect(sockets[0].send).not.toHaveBeenCalled()
  await widget.get(`[aria-label="${t('widget.terminalReturn')}"]`).trigger('click')
  await flushPromises()
  expect(s.tabs.map(tab => tab.id)).toEqual([1, 2])
  expect(s.activeTabId).toBe(2)
  expect(w.findAll('.terminal-viewport').map(el => el.element)).toContain(host.parentElement)
  expect(useWidgetStore().get('terminal')).toBeUndefined()
  expect(post).toHaveBeenCalledTimes(2)
  expect(open).toHaveBeenCalledTimes(2)
  expect(sockets[1].close).not.toHaveBeenCalled()
})

it('keeps the detached terminal alive after leaving and returns it to a newly mounted page', async () => {
  const { s, w } = await mountTerminal()
  s.detachActiveTab()
  const widget = await mountWidget(w)
  w.unmount()
  sockets[0].onopen()
  expect(sockets[0].close).not.toHaveBeenCalled()
  await widget.get(`[aria-label="${t('widget.terminalReturn')}"]`).trigger('click')
  const other = await mountTerminal()
  expect(other.w.element.contains(open.mock.calls[0][0])).toBe(true)
  expect(other.s.activeTab.state).toBe('connected')
  expect(post).toHaveBeenCalledOnce()
  expect(open).toHaveBeenCalledOnce()
})

it('restores only the layout and checks terminal permissions before a manual reconnect', async () => {
  localStorage.setItem('mingyue.widgets.terminal.1.test', JSON.stringify({ id: '' }))
  const { w, get } = await mountTerminal()
  const widget = await mountWidget(w)
  expect(widget.text()).toContain(t('widget.terminalRestore'))
  expect(open).not.toHaveBeenCalled()
  expect(post).not.toHaveBeenCalled()
  const reconnect = () => widget.findAll('button').find(button => button.text() === t('term.reconnect'))
  get.mockResolvedValueOnce({ data: { enabled: false } })
  await reconnect().trigger('click')
  await flushPromises()
  expect(post).not.toHaveBeenCalled()
  get.mockResolvedValueOnce({ data: { enabled: true, supported: true, active_sessions: 0, max_sessions: 4 } })
  await reconnect().trigger('click')
  await flushPromises()
  expect(post).toHaveBeenCalledOnce()
  expect(sockets).toHaveLength(1)
  useTelemetryStore().features = [{ id: 'terminal', enabled: false }]
  expect(sockets[0].close).toHaveBeenCalledOnce()
  expect(useTerminalSessions().floating).toBeNull()
})

it('asks before disconnecting and honors cancel', async () => {
  const confirm = vi.spyOn(dialog, 'confirmAction').mockResolvedValueOnce(false).mockResolvedValueOnce(true)
  const { w, s } = await mountTerminal()
  s.detachActiveTab()
  const widget = await mountWidget(w)
  const close = widget.get(`[aria-label="${t('widget.close')}"]`)
  await close.trigger('click')
  expect(confirm).toHaveBeenCalledWith(t('widget.terminalClose'))
  expect(sockets[0].close).not.toHaveBeenCalled()
  await close.trigger('click')
  expect(sockets[0].close).toHaveBeenCalledOnce()
  expect(useWidgetStore().get('terminal')).toBeUndefined()
})

it('discards an outstanding ticket on account change, even after detaching', async () => {
  const pending = gate()
  post.mockReturnValueOnce(pending.promise)
  const { s } = await mountTerminal()
  s.detachActiveTab()
  expect(useTerminalSessions().floating).not.toBeNull()
  useSessionStore().user = { id: 2, created_at: 'new' }
  pending.resolve({ data: { ticket: 'late' } })
  await flushPromises()
  expect(sockets).toHaveLength(0)
  expect(useTerminalSessions().floating).toBeNull()
})

it('returns a restored layout as a disconnected tab until reconnect is requested', async () => {
  localStorage.setItem('mingyue.widgets.terminal.1.test', JSON.stringify({ id: '', collapsed: true }))
  const { s, w } = await mountTerminal()
  const widget = await mountWidget(w)
  await widget.get(`[aria-label="${t('widget.terminalReturn')}"]`).trigger('click')
  await flushPromises()
  expect(s.activeTab.state).toBe('closed')
  expect(post).not.toHaveBeenCalled()
  await s.reconnectActiveTab()
  expect(post).toHaveBeenCalledOnce()
})

it('does not start a terminal after dismissing a pending reconnect', async () => {
  localStorage.setItem('mingyue.widgets.terminal.1.test', JSON.stringify({ id: '' }))
  const { w, get } = await mountTerminal()
  const widget = await mountWidget(w)
  const pending = gate()
  get.mockReturnValueOnce(pending.promise)
  await widget.findAll('button').find(button => button.text() === t('term.reconnect')).trigger('click')
  await widget.get(`[aria-label="${t('widget.close')}"]`).trigger('click')
  pending.resolve({ data: { enabled: true, supported: true } })
  await flushPromises()
  expect(post).not.toHaveBeenCalled()
  expect(useTerminalSessions().floating).toBeNull()
})

it('disconnects both page and detached sockets immediately on logout', async () => {
  const { s } = await mountTerminal()
  await s.createTab()
  s.detachActiveTab()
  useSessionStore().authenticated = false
  for (const socket of sockets) expect(socket.close).toHaveBeenCalledOnce()
  expect(useTerminalSessions().floating).toBeNull()
  expect(s.activeTab).toBeNull()
})
