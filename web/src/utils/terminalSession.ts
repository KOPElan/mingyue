import { shallowReactive } from 'vue'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { WebLinksAddon } from '@xterm/addon-web-links'
import '@xterm/xterm/css/xterm.css'
import { apiClient, extractApiError } from '@/api/client'
import { t } from '@/i18n'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from './clipboard'

type State = 'connecting' | 'connected' | 'closed' | 'error'
export type TerminalSession = ReturnType<typeof createTerminalSession>

// The xterm DOM, parser, buffer and socket have a single owner. Moving the host
// between containers must never call open() again or request another ticket.
export function createTerminalSession(id: number, fontSize: number, target?: string) {
  const toast = useToastStore()
  const host = document.createElement('div')
  host.className = 'h-full w-full'
  const encoder = new TextEncoder()
  let socket: WebSocket | null = null
  let pingTimer: ReturnType<typeof setInterval> | undefined
  let attempt = 0
  let opened = false
  let disposed = false
  let observer: ResizeObserver | undefined

  const term = new Terminal({
    cursorBlink: true,
    cursorStyle: 'bar',
    fontSize,
    lineHeight: 1.25,
    fontFamily: "'JetBrains Mono', 'Cascadia Code', 'Fira Code', Consolas, Menlo, monospace",
    scrollback: 5000,
    allowProposedApi: false,
    theme: {
      background: '#090c14',
      foreground: '#e4e9f5',
      cursor: '#38bdf8',
      cursorAccent: '#090c14',
      selectionBackground: 'rgba(56, 189, 248, 0.28)',
      black: '#181c28',
      red: '#f87171',
      green: '#34d399',
      yellow: '#fbbf24',
      blue: '#60a5fa',
      magenta: '#c084fc',
      cyan: '#22d3ee',
      white: '#e4e9f5',
      brightBlack: '#525a70',
      brightRed: '#fca5a5',
      brightGreen: '#6ee7b7',
      brightYellow: '#fde047',
      brightBlue: '#93c5fd',
      brightMagenta: '#d8b4fe',
      brightCyan: '#67e8f9',
      brightWhite: '#ffffff',
    },
  })

  const fitAddon = new FitAddon()
  term.loadAddon(fitAddon)
  term.loadAddon(new WebLinksAddon())

  // Ctrl+Shift+C 复制选中内容（保留 Ctrl+C 发送 SIGINT）
  term.attachCustomKeyEventHandler((ev) => {
    if (ev.type === 'keydown' && ev.ctrlKey && ev.shiftKey && ev.code === 'KeyC') {
      const sel = term.getSelection()
      if (sel) {
        void copyToClipboard(sel).then((ok) => {
          if (ok) toast.success(t('term.copied'))
        })
      }
      return false
    }
    return true
  })

  const session = shallowReactive({
    // Independent of both the display number (reused after reload) and the WebSocket ticket.
    widgetTarget: target || 'term-' + Array.from(crypto.getRandomValues(new Uint8Array(16)), n => n.toString(16).padStart(2, '0')).join(''),
    id, fontSize, state: 'closed' as State, closeReason: '',
    attach, fit, connect, dispose,
    clear() { term.clear(); term.focus() },
    setFontSize(value: number) { session.fontSize = value; term.options.fontSize = value; fit() },
  })

  function attach(container: HTMLElement) {
    if (disposed || host.parentElement === container) return
    container.appendChild(host)
    if (!opened) {
      term.open(host)
      opened = true
      if (typeof ResizeObserver !== 'undefined') {
        observer = new ResizeObserver(() => fit())
        observer.observe(host)
      }
      window.addEventListener('resize', onResize)
    }
    fit()
  }

  function fit(focus = false) {
    // Hidden tabs and folded widgets must not resize a running TUI to 2x1.
    if (disposed || !opened || !host.clientWidth || !host.clientHeight) return
    fitAddon.fit()
    if (focus) term.focus()
  }

  function onResize() {
    fit()
  }

  function send(data: string) {
    if (socket?.readyState === WebSocket.OPEN) socket.send(encoder.encode(data))
  }

  function sendSize({ cols, rows }: { cols: number; rows: number }) {
    if (socket?.readyState === WebSocket.OPEN && cols > 0 && rows > 0) {
      socket.send(JSON.stringify({ type: 'resize', cols, rows }))
    }
  }

  term.onData(send)
  term.onResize(sendSize)
  // Respond to color queries from TUIs such as Neovim without a timeout.
  for (const [code, color] of [[10, 'e4e4/e9e9/f5f5'], [11, '0909/0c0c/1414']] as const) {
    term.parser.registerOscHandler(code, (query) => {
      if (query !== '?') return false
      send(`\x1b]${code};rgb:${color}\x1b\\`)
      return true
    })
  }

  function stopSocket() {
    clearInterval(pingTimer)
    if (!socket) return
    socket.onopen = socket.onclose = socket.onerror = socket.onmessage = null
    socket.close()
    socket = null
  }

  async function connect(reconnect = false) {
    if (disposed || !opened) return
    const request = ++attempt
    stopSocket()
    if (reconnect) term.writeln(`\r\n\x1b[36m[MingYue] ${t('term.reconnecting')}\x1b[0m`)
    session.state = 'connecting'
    session.closeReason = ''
    fit(true)
    try {
      const { data, error } = await apiClient.POST('/api/v1/terminal/tickets')
      if (disposed || request !== attempt) return
      if (error || !data?.ticket) throw error
      const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
      const params = new URLSearchParams({ ticket: data.ticket, cols: String(term.cols), rows: String(term.rows) })
      socket = new WebSocket(`${proto}//${location.host}/api/v1/terminal/ws?${params}`)
    } catch (error) {
      if (disposed || request !== attempt) return
      session.state = 'error'
      session.closeReason = extractApiError(error, t('term.ticketError'))
      term.writeln(`\r\n\x1b[31m[MingYue] ${session.closeReason}\x1b[0m`)
      return
    }

    const ws = socket
    ws.binaryType = 'arraybuffer'
    ws.onopen = () => {
      session.state = 'connected'
      fit(document.activeElement === document.body && !host.closest('[data-widget], [inert]'))
      sendSize(term)
      pingTimer = setInterval(() => {
        if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ type: 'ping' }))
      }, 25000)
    }
    ws.onmessage = (event) => {
      if (event.data instanceof ArrayBuffer) {
        term.write(new Uint8Array(event.data))
      } else if (typeof event.data === 'string') {
        try {
          const msg = JSON.parse(event.data) as { type?: string; reason?: string }
          if (msg.type === 'exit') {
            session.closeReason = msg.reason || t('term.ended')
            term.writeln(`\r\n\x1b[33m[MingYue] ${session.closeReason}\x1b[0m`)
          }
        } catch {
          // Ignore non-JSON control text.
        }
      }
    }
    ws.onerror = () => {
      session.state = 'error'
      session.closeReason = t('term.socketError')
    }
    ws.onclose = () => {
      clearInterval(pingTimer)
      if (session.state !== 'error') session.state = 'closed'
      session.closeReason ||= t('term.closed')
      socket = null
    }
  }

  function dispose() {
    if (disposed) return
    disposed = true
    stopSocket()
    observer?.disconnect()
    window.removeEventListener('resize', onResize)
    term.dispose()
    host.remove()
  }
  return session
}
