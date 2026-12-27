import {
  DEFAULT_LIQUID_GLASS,
  applyAccent,
  applyGlassVars,
  applyTheme,
  normalizeAccentColor,
  normalizeThemeMode,
  type AccentColor,
  type ResolvedTheme,
  type ThemeMode,
} from '@mingyue-ui/core'

export {
  ACCENT_PALETTES,
  DEFAULT_LIQUID_GLASS,
  WALLPAPER_PRESETS,
  isImageWallpaper,
  normalizeAccentColor,
  normalizeThemeMode,
  resolveTheme,
  type AccentColor,
  type ResolvedTheme,
  type ThemeMode,
} from '@mingyue-ui/core'

// Keep existing installations' cache keys, which do not share the suffixes used by initTheme.
const STORAGE_KEY = 'mingyue_theme_mode'
const GLASS_STORAGE_KEY = 'mingyue_liquid_glass_vars'
const ACCENT_STORAGE_KEY = 'mingyue_accent_color'

export function applyThemeToDOM(mode: ThemeMode): ResolvedTheme {
  const resolved = applyTheme(mode, { storageKey: STORAGE_KEY })
  if (typeof document !== 'undefined') document.documentElement.dataset.theme = resolved
  return resolved
}

export function applyAccentColorToDOM(accent: AccentColor, resolvedTheme: ResolvedTheme) {
  applyAccent(accent, resolvedTheme, { storageKey: ACCENT_STORAGE_KEY })
}

export function applyGlassVarsToDOM(
  blur: number,
  opacity: number,
  refraction = DEFAULT_LIQUID_GLASS.refraction,
  chroma = DEFAULT_LIQUID_GLASS.chroma,
) {
  applyGlassVars({ blur, opacity, refraction, chroma }, { storageKey: GLASS_STORAGE_KEY })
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
