import { fileURLToPath, URL } from 'node:url'
import { defineConfig, type Plugin } from 'vitest/config'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

// Work around an @xterm/xterm 6.0.0 + esbuild minification bug where a dead TypeScript
// enum IIFE (`let r;(P=>...)(r||={});`) inside InputHandler.requestMode gets lowered to
// `void 0||(i={})`, throwing `ReferenceError: i is not defined` whenever a TUI app
// (such as OpenAI Codex CLI) sends a DECRQM sequence (`CSI 8 $ p` / `CSI ? 1007 $ p`).
function fixXtermRequestModePlugin(): Plugin {
  return {
    name: 'fix-xterm-request-mode-enum',
    transform(code, id) {
      if (!id.replace(/\\/g, '/').includes('@xterm/xterm/lib/xterm.mjs')) return null
      const patched = code.replace(
        /let\s+([a-zA-Z0-9_$]+);\([^;]*?NOT_RECOGNIZED[^;]*?\)\(\1\|\|=\{\}\);/,
        '',
      )
      if (patched === code) return null
      return { code: patched, map: null }
    },
  }
}

export default defineConfig({
  plugins: [fixXtermRequestModePlugin(), vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:7070',
        changeOrigin: true,
      },
      '/openapi.json': {
        target: 'http://127.0.0.1:7070',
        changeOrigin: true,
      },
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
  },
  test: {
    environment: 'jsdom',
    globals: true,
  },
})
