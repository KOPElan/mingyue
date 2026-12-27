import {
  applyLiquidGlassParams as applyCoreLiquidGlassParams,
  refreshAllLiquidGlass as refreshCoreLiquidGlass,
} from '@mingyue-ui/core'
import { applyLiquidGlassParams, refreshAllLiquidGlass } from './liquidGlass'

export type ThemeMode = 'dark' | 'light' | 'system'
export type ResolvedTheme = 'dark' | 'light'
export type AccentColor = 'blue' | 'indigo' | 'violet' | 'emerald' | 'teal' | 'amber' | 'rose' | 'slate'

const STORAGE_KEY = 'mingyue_theme_mode'
const GLASS_STORAGE_KEY = 'mingyue_liquid_glass_vars'
const ACCENT_STORAGE_KEY = 'mingyue_accent_color'

export const DEFAULT_LIQUID_GLASS = {
  blur: 4,
  opacity: 16,
  refraction: 22,
  chroma: 30,
} as const

export interface AccentPalette {
  id: AccentColor
  label: string
  swatch: string
  dark: {
    top: string
    bottom: string
    hoverTop: string
    hoverBottom: string
    ring: string
    shadow: string
    softBg: string
    softBgHover: string
    softBorder: string
    softText: string
    dot: string
  }
  light: {
    top: string
    bottom: string
    hoverTop: string
    hoverBottom: string
    ring: string
    shadow: string
    softBg: string
    softBgHover: string
    softBorder: string
    softText: string
    dot: string
  }
}

export const ACCENT_PALETTES: AccentPalette[] = [
  {
    id: 'blue',
    label: '晴海蓝',
    swatch: '#2563eb',
    dark: {
      top: '#3b82f6',
      bottom: '#2563eb',
      hoverTop: '#5091f8',
      hoverBottom: '#2f6ef0',
      ring: 'rgba(59, 130, 246, 0.26)',
      shadow: 'rgba(37, 99, 235, 0.28)',
      softBg: 'rgba(59, 130, 246, 0.15)',
      softBgHover: 'rgba(59, 130, 246, 0.24)',
      softBorder: 'rgba(96, 165, 250, 0.3)',
      softText: '#93c5fd',
      dot: '#60a5fa',
    },
    light: {
      top: '#2563eb',
      bottom: '#1d4ed8',
      hoverTop: '#3b82f6',
      hoverBottom: '#2563eb',
      ring: 'rgba(37, 99, 235, 0.22)',
      shadow: 'rgba(37, 99, 235, 0.24)',
      softBg: 'rgba(37, 99, 235, 0.1)',
      softBgHover: 'rgba(37, 99, 235, 0.17)',
      softBorder: 'rgba(37, 99, 235, 0.24)',
      softText: '#1d4ed8',
      dot: '#2563eb',
    },
  },
  {
    id: 'indigo',
    label: '靛海蓝',
    swatch: '#4f46e5',
    dark: {
      top: '#6366f1',
      bottom: '#4f46e5',
      hoverTop: '#7578f5',
      hoverBottom: '#5b53eb',
      ring: 'rgba(99, 102, 241, 0.28)',
      shadow: 'rgba(79, 70, 229, 0.3)',
      softBg: 'rgba(99, 102, 241, 0.16)',
      softBgHover: 'rgba(99, 102, 241, 0.25)',
      softBorder: 'rgba(129, 140, 248, 0.32)',
      softText: '#a5b4fc',
      dot: '#818cf8',
    },
    light: {
      top: '#4f46e5',
      bottom: '#4338ca',
      hoverTop: '#6366f1',
      hoverBottom: '#4f46e5',
      ring: 'rgba(79, 70, 229, 0.22)',
      shadow: 'rgba(79, 70, 229, 0.24)',
      softBg: 'rgba(79, 70, 229, 0.1)',
      softBgHover: 'rgba(79, 70, 229, 0.16)',
      softBorder: 'rgba(79, 70, 229, 0.24)',
      softText: '#4338ca',
      dot: '#4f46e5',
    },
  },
  {
    id: 'violet',
    label: '星云紫',
    swatch: '#7c3aed',
    dark: {
      top: '#8b5cf6',
      bottom: '#7c3aed',
      hoverTop: '#9c72f8',
      hoverBottom: '#884df2',
      ring: 'rgba(139, 92, 246, 0.28)',
      shadow: 'rgba(124, 58, 237, 0.3)',
      softBg: 'rgba(139, 92, 246, 0.16)',
      softBgHover: 'rgba(139, 92, 246, 0.25)',
      softBorder: 'rgba(167, 139, 250, 0.32)',
      softText: '#c4b5fd',
      dot: '#a78bfa',
    },
    light: {
      top: '#7c3aed',
      bottom: '#6d28d9',
      hoverTop: '#8b5cf6',
      hoverBottom: '#7c3aed',
      ring: 'rgba(124, 58, 237, 0.22)',
      shadow: 'rgba(124, 58, 237, 0.24)',
      softBg: 'rgba(124, 58, 237, 0.1)',
      softBgHover: 'rgba(124, 58, 237, 0.16)',
      softBorder: 'rgba(124, 58, 237, 0.24)',
      softText: '#6d28d9',
      dot: '#7c3aed',
    },
  },
  {
    id: 'teal',
    label: '青碧蓝',
    swatch: '#0d9488',
    dark: {
      top: '#14b8a6',
      bottom: '#0d9488',
      hoverTop: '#26c9b7',
      hoverBottom: '#10a396',
      ring: 'rgba(20, 184, 166, 0.28)',
      shadow: 'rgba(13, 148, 136, 0.3)',
      softBg: 'rgba(20, 184, 166, 0.15)',
      softBgHover: 'rgba(20, 184, 166, 0.24)',
      softBorder: 'rgba(45, 212, 191, 0.3)',
      softText: '#5eead4',
      dot: '#2dd4bf',
    },
    light: {
      top: '#0d9488',
      bottom: '#0f766e',
      hoverTop: '#14b8a6',
      hoverBottom: '#0d9488',
      ring: 'rgba(13, 148, 136, 0.22)',
      shadow: 'rgba(13, 148, 136, 0.24)',
      softBg: 'rgba(13, 148, 136, 0.1)',
      softBgHover: 'rgba(13, 148, 136, 0.16)',
      softBorder: 'rgba(13, 148, 136, 0.24)',
      softText: '#0f766e',
      dot: '#0d9488',
    },
  },
  {
    id: 'emerald',
    label: '松石绿',
    swatch: '#059669',
    dark: {
      top: '#10b981',
      bottom: '#059669',
      hoverTop: '#22c991',
      hoverBottom: '#08a675',
      ring: 'rgba(16, 185, 129, 0.28)',
      shadow: 'rgba(5, 150, 105, 0.3)',
      softBg: 'rgba(16, 185, 129, 0.15)',
      softBgHover: 'rgba(16, 185, 129, 0.24)',
      softBorder: 'rgba(52, 211, 153, 0.3)',
      softText: '#6ee7b7',
      dot: '#34d399',
    },
    light: {
      top: '#059669',
      bottom: '#047857',
      hoverTop: '#10b981',
      hoverBottom: '#059669',
      ring: 'rgba(5, 150, 105, 0.22)',
      shadow: 'rgba(5, 150, 105, 0.24)',
      softBg: 'rgba(5, 150, 105, 0.1)',
      softBgHover: 'rgba(5, 150, 105, 0.16)',
      softBorder: 'rgba(5, 150, 105, 0.24)',
      softText: '#047857',
      dot: '#059669',
    },
  },
  {
    id: 'amber',
    label: '琥珀金',
    swatch: '#d97706',
    dark: {
      top: '#f59e0b',
      bottom: '#d97706',
      hoverTop: '#f7ad26',
      hoverBottom: '#e2830a',
      ring: 'rgba(245, 158, 11, 0.28)',
      shadow: 'rgba(217, 119, 6, 0.3)',
      softBg: 'rgba(245, 158, 11, 0.15)',
      softBgHover: 'rgba(245, 158, 11, 0.24)',
      softBorder: 'rgba(251, 191, 36, 0.3)',
      softText: '#fcd34d',
      dot: '#fbbf24',
    },
    light: {
      top: '#d97706',
      bottom: '#b45309',
      hoverTop: '#e5860d',
      hoverBottom: '#c25e0a',
      ring: 'rgba(217, 119, 6, 0.22)',
      shadow: 'rgba(217, 119, 6, 0.24)',
      softBg: 'rgba(217, 119, 6, 0.1)',
      softBgHover: 'rgba(217, 119, 6, 0.16)',
      softBorder: 'rgba(217, 119, 6, 0.24)',
      softText: '#b45309',
      dot: '#d97706',
    },
  },
  {
    id: 'rose',
    label: '绯樱红',
    swatch: '#e11d48',
    dark: {
      top: '#f43f5e',
      bottom: '#e11d48',
      hoverTop: '#f65873',
      hoverBottom: '#ea2752',
      ring: 'rgba(244, 63, 94, 0.28)',
      shadow: 'rgba(225, 29, 72, 0.3)',
      softBg: 'rgba(244, 63, 94, 0.15)',
      softBgHover: 'rgba(244, 63, 94, 0.24)',
      softBorder: 'rgba(251, 113, 133, 0.3)',
      softText: '#fda4af',
      dot: '#fb7185',
    },
    light: {
      top: '#e11d48',
      bottom: '#be123c',
      hoverTop: '#f43f5e',
      hoverBottom: '#e11d48',
      ring: 'rgba(225, 29, 72, 0.22)',
      shadow: 'rgba(225, 29, 72, 0.24)',
      softBg: 'rgba(225, 29, 72, 0.09)',
      softBgHover: 'rgba(225, 29, 72, 0.15)',
      softBorder: 'rgba(225, 29, 72, 0.22)',
      softText: '#be123c',
      dot: '#e11d48',
    },
  },
  {
    id: 'slate',
    label: '极简石墨',
    swatch: '#475569',
    dark: {
      top: '#64748b',
      bottom: '#475569',
      hoverTop: '#75869d',
      hoverBottom: '#55657b',
      ring: 'rgba(148, 163, 184, 0.28)',
      shadow: 'rgba(15, 23, 42, 0.38)',
      softBg: 'rgba(148, 163, 184, 0.15)',
      softBgHover: 'rgba(148, 163, 184, 0.24)',
      softBorder: 'rgba(148, 163, 184, 0.3)',
      softText: '#cbd5e1',
      dot: '#94a3b8',
    },
    light: {
      top: '#334155',
      bottom: '#1e293b',
      hoverTop: '#475569',
      hoverBottom: '#334155',
      ring: 'rgba(51, 65, 85, 0.22)',
      shadow: 'rgba(15, 23, 42, 0.22)',
      softBg: 'rgba(51, 65, 85, 0.1)',
      softBgHover: 'rgba(51, 65, 85, 0.16)',
      softBorder: 'rgba(51, 65, 85, 0.22)',
      softText: '#1e293b',
      dot: '#334155',
    },
  },
]

export function normalizeAccentColor(raw: string | undefined | null): AccentColor {
  const found = ACCENT_PALETTES.find((p) => p.id === raw)
  return found ? found.id : 'blue'
}

export function applyAccentColorToDOM(accent: AccentColor, resolvedTheme: ResolvedTheme) {
  const palette = ACCENT_PALETTES.find((p) => p.id === accent) ?? ACCENT_PALETTES[0]!
  const t = resolvedTheme === 'light' ? palette.light : palette.dark

  if (typeof document !== 'undefined') {
    const root = document.documentElement.style
    root.setProperty('--accent-top', t.top)
    root.setProperty('--accent-bottom', t.bottom)
    root.setProperty('--accent-hover-top', t.hoverTop)
    root.setProperty('--accent-hover-bottom', t.hoverBottom)
    root.setProperty('--accent-ring', t.ring)
    root.setProperty('--accent-shadow', t.shadow)
    root.setProperty('--accent-soft-bg', t.softBg)
    root.setProperty('--accent-soft-bg-hover', t.softBgHover)
    root.setProperty('--accent-soft-border', t.softBorder)
    root.setProperty('--accent-soft-text', t.softText)
    root.setProperty('--accent-dot', t.dot)

    // Dual-write @mingyue-ui/core tokens for progressive Phase 1–3 migration
    root.setProperty('--my-accent-top', t.top)
    root.setProperty('--my-accent-bottom', t.bottom)
    root.setProperty('--my-accent-hover-top', t.hoverTop)
    root.setProperty('--my-accent-hover-bottom', t.hoverBottom)
    root.setProperty('--my-accent-ring', t.ring)
    root.setProperty('--my-accent-shadow', t.shadow)
    root.setProperty('--my-accent-soft-bg', t.softBg)
    root.setProperty('--my-accent-soft-bg-hover', t.softBgHover)
    root.setProperty('--my-accent-soft-border', t.softBorder)
    root.setProperty('--my-accent-soft-text', t.softText)
    root.setProperty('--my-accent-dot', t.dot)
  }
  try {
    localStorage.setItem(ACCENT_STORAGE_KEY, palette.id)
  } catch {
    // Ignore storage errors.
  }
}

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
    html.dataset.myTheme = resolved
    refreshAllLiquidGlass()
    refreshCoreLiquidGlass()
  }
  try {
    localStorage.setItem(STORAGE_KEY, mode)
  } catch {
    // Ignore storage restriction errors.
  }
  return resolved
}

export function applyGlassVarsToDOM(
  blurPx: number,
  opacityPct: number,
  refractionPx: number = DEFAULT_LIQUID_GLASS.refraction,
  chromaPct: number = DEFAULT_LIQUID_GLASS.chroma,
) {
  const blur = Math.max(0, Math.min(24, Math.round(blurPx)))
  const pct = Math.max(0, Math.min(60, Math.round(opacityPct)))
  const refraction = Math.max(0, Math.min(44, Math.round(refractionPx)))
  const chroma = Math.max(0, Math.min(100, Math.round(chromaPct)))
  const alpha = pct / 100

  if (typeof document !== 'undefined') {
    const root = document.documentElement.style
    // Liquid Glass tokens (primary system)
    root.setProperty('--lg-blur', `${blur}px`)
    root.setProperty('--lg-tint-alpha', alpha.toFixed(3))
    root.setProperty('--lg-popover-alpha', Math.min(0.86, alpha + 0.34).toFixed(3))

    // Dual-write @mingyue-ui/core optical tokens
    root.setProperty('--my-lg-blur', `${blur}px`)
    root.setProperty('--my-lg-tint-alpha', alpha.toFixed(3))
    root.setProperty('--my-lg-popover-alpha', Math.min(0.86, alpha + 0.34).toFixed(3))
    root.setProperty('--my-window-blur', `${Math.max(blur, 36)}px`)

    // Coherent legacy --glass-* tokens for any remaining secondary surfaces
    root.setProperty('--glass-blur', `${blur}px`)
    root.setProperty('--glass-card-blur', `${blur}px`)
    root.setProperty('--glass-dock-blur', `${blur}px`)
    root.setProperty('--glass-popover-blur', `${Math.max(blur, 14)}px`)
    root.setProperty('--glass-window-blur', `${Math.max(blur, 36)}px`)

    root.setProperty('--glass-light-panel', Math.min(0.92, alpha + 0.08).toFixed(3))
    root.setProperty('--glass-light-card-top', Math.min(0.94, alpha + 0.1).toFixed(3))
    root.setProperty('--glass-light-card-bottom', Math.max(0.06, alpha * 0.85).toFixed(3))
    root.setProperty('--glass-light-card-hover', Math.min(0.96, alpha + 0.18).toFixed(3))
    root.setProperty('--glass-light-dock', Math.min(0.92, alpha + 0.08).toFixed(3))
    root.setProperty('--glass-light-popover', Math.min(0.9, alpha + 0.36).toFixed(3))

    root.setProperty('--glass-dark-panel', Math.min(0.92, alpha + 0.08).toFixed(3))
    root.setProperty('--glass-dark-card-top', Math.min(0.92, alpha + 0.06).toFixed(3))
    root.setProperty('--glass-dark-card-bottom', Math.min(0.88, alpha).toFixed(3))
    root.setProperty('--glass-dark-card-hover', Math.min(0.94, alpha + 0.14).toFixed(3))
    root.setProperty('--glass-dark-dock', Math.min(0.92, alpha + 0.08).toFixed(3))
    root.setProperty('--glass-dark-popover', Math.min(0.92, alpha + 0.42).toFixed(3))
  }
  applyLiquidGlassParams({ blur, opacity: pct, refraction, chroma })
  applyCoreLiquidGlassParams({ blur, opacity: pct, refraction, chroma })
  try {
    localStorage.setItem(
      GLASS_STORAGE_KEY,
      JSON.stringify({ blur, opacity: pct, refraction, chroma }),
    )
  } catch {
    // Ignore storage errors.
  }
}

export function initCachedTheme(): { mode: ThemeMode; accent: AccentColor } {
  let cached: ThemeMode = 'dark'
  let cachedAccent: AccentColor = 'blue'
  try {
    cached = normalizeThemeMode(localStorage.getItem(STORAGE_KEY))
  } catch {
    cached = 'dark'
  }
  try {
    cachedAccent = normalizeAccentColor(localStorage.getItem(ACCENT_STORAGE_KEY))
  } catch {
    cachedAccent = 'blue'
  }
  const resolved = applyThemeToDOM(cached)
  applyAccentColorToDOM(cachedAccent, resolved)
  let restored = false
  try {
    const rawGlass = localStorage.getItem(GLASS_STORAGE_KEY)
    if (rawGlass) {
      const parsed = JSON.parse(rawGlass) as {
        blur?: number
        opacity?: number
        refraction?: number
        chroma?: number
      }
      if (typeof parsed.blur === 'number' && typeof parsed.opacity === 'number') {
        applyGlassVarsToDOM(
          parsed.blur,
          parsed.opacity,
          typeof parsed.refraction === 'number' ? parsed.refraction : DEFAULT_LIQUID_GLASS.refraction,
          typeof parsed.chroma === 'number' ? parsed.chroma : DEFAULT_LIQUID_GLASS.chroma,
        )
        restored = true
      }
    }
  } catch {
    // Ignore malformed cache.
  }
  if (!restored) {
    applyGlassVarsToDOM(
      DEFAULT_LIQUID_GLASS.blur,
      DEFAULT_LIQUID_GLASS.opacity,
      DEFAULT_LIQUID_GLASS.refraction,
      DEFAULT_LIQUID_GLASS.chroma,
    )
  }
  return { mode: cached, accent: cachedAccent }
}
