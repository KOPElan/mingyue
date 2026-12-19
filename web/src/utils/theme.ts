export type ThemeMode = 'dark' | 'light' | 'system'
export type ResolvedTheme = 'dark' | 'light'

const STORAGE_KEY = 'mingyue_theme_mode'

export interface WallpaperPreset {
  id: string
  label: string
  darkBg: string
  lightBg: string
}

export const WALLPAPER_PRESETS: WallpaperPreset[] = [
  {
    id: '',
    label: '默认星云',
    darkBg: 'radial-gradient(circle at 20% 20%, rgba(14,165,233,0.28), transparent 55%), radial-gradient(circle at 80% 80%, rgba(139,92,246,0.24), transparent 55%), linear-gradient(135deg, #101322 0%, #090a10 55%, #05060a 100%)',
    lightBg: 'radial-gradient(circle at 18% 18%, rgba(56,189,248,0.24), transparent 55%), radial-gradient(circle at 84% 82%, rgba(167,139,250,0.22), transparent 55%), linear-gradient(135deg, #eef6ff 0%, #f5f7fb 55%, #edf2f7 100%)',
  },
  {
    id: 'preset:aurora',
    label: '极光苍穹',
    darkBg: 'radial-gradient(circle at 15% 25%, rgba(16,185,129,0.34), transparent 50%), radial-gradient(circle at 78% 18%, rgba(56,189,248,0.32), transparent 52%), radial-gradient(circle at 60% 85%, rgba(99,102,241,0.3), transparent 55%), linear-gradient(155deg, #06131c 0%, #0a1024 60%, #070914 100%)',
    lightBg: 'radial-gradient(circle at 18% 22%, rgba(52,211,153,0.28), transparent 52%), radial-gradient(circle at 80% 20%, rgba(56,189,248,0.3), transparent 54%), radial-gradient(circle at 55% 86%, rgba(129,140,248,0.24), transparent 56%), linear-gradient(155deg, #ecfdf5 0%, #eff6ff 55%, #eef2ff 100%)',
  },
  {
    id: 'preset:ocean',
    label: '深海微澜',
    darkBg: 'radial-gradient(circle at 22% 75%, rgba(6,182,212,0.34), transparent 54%), radial-gradient(circle at 82% 24%, rgba(37,99,235,0.34), transparent 54%), linear-gradient(135deg, #041322 0%, #082038 52%, #050c18 100%)',
    lightBg: 'radial-gradient(circle at 22% 75%, rgba(34,211,238,0.26), transparent 54%), radial-gradient(circle at 82% 24%, rgba(59,130,246,0.24), transparent 54%), linear-gradient(135deg, #e0f2fe 0%, #f0f9ff 52%, #e0e7ff 100%)',
  },
  {
    id: 'preset:sunset',
    label: '晚霞流金',
    darkBg: 'radial-gradient(circle at 20% 25%, rgba(244,63,94,0.32), transparent 52%), radial-gradient(circle at 78% 72%, rgba(245,158,11,0.28), transparent 52%), radial-gradient(circle at 50% 45%, rgba(168,85,247,0.22), transparent 58%), linear-gradient(145deg, #1b0b18 0%, #160d1f 54%, #0c0912 100%)',
    lightBg: 'radial-gradient(circle at 20% 25%, rgba(251,113,133,0.28), transparent 52%), radial-gradient(circle at 78% 72%, rgba(251,191,36,0.26), transparent 52%), radial-gradient(circle at 50% 45%, rgba(192,132,252,0.2), transparent 58%), linear-gradient(145deg, #fff1f2 0%, #fffbeb 54%, #f5f3ff 100%)',
  },
  {
    id: 'preset:forest',
    label: '青岚薄雾',
    darkBg: 'radial-gradient(circle at 28% 22%, rgba(20,184,166,0.3), transparent 54%), radial-gradient(circle at 76% 78%, rgba(34,197,94,0.26), transparent 54%), linear-gradient(145deg, #071614 0%, #091d1b 52%, #050d0c 100%)',
    lightBg: 'radial-gradient(circle at 28% 22%, rgba(45,212,191,0.26), transparent 54%), radial-gradient(circle at 76% 78%, rgba(74,222,128,0.24), transparent 54%), linear-gradient(145deg, #f0fdfa 0%, #ecfdf5 52%, #f1f5f9 100%)',
  },
]

export function getPresetById(id: string): WallpaperPreset | null {
  return WALLPAPER_PRESETS.find((p) => p.id === id) ?? null
}

export function isImageWallpaper(url: string | undefined | null): boolean {
  if (!url) return false
  const u = url.trim().toLowerCase()
  return u.startsWith('/') || u.startsWith('http://') || u.startsWith('https://')
}

export function normalizeThemeMode(raw: string | undefined | null): ThemeMode {
  if (raw === 'light' || raw === 'dark' || raw === 'system') return raw
  return 'dark'
}

export function resolveTheme(mode: ThemeMode): ResolvedTheme {
  if (mode === 'light') return 'light'
  if (mode === 'dark') return 'dark'
  if (typeof window !== 'undefined' && window.matchMedia) {
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  }
  return 'dark'
}

export function applyThemeToDOM(mode: ThemeMode): ResolvedTheme {
  const resolved = resolveTheme(mode)
  if (typeof document !== 'undefined') {
    const html = document.documentElement
    html.classList.toggle('dark', resolved === 'dark')
    html.classList.toggle('light', resolved === 'light')
    html.dataset.theme = resolved
  }
  try {
    localStorage.setItem(STORAGE_KEY, mode)
  } catch {
    // Ignore storage restriction errors.
  }
  return resolved
}

export function initCachedTheme(): ThemeMode {
  let cached: ThemeMode = 'dark'
  try {
    cached = normalizeThemeMode(localStorage.getItem(STORAGE_KEY))
  } catch {
    cached = 'dark'
  }
  applyThemeToDOM(cached)
  return cached
}
