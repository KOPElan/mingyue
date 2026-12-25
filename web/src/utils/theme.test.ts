import { describe, expect, it } from 'vitest'
import {
  applyAccentColorToDOM,
  applyGlassVarsToDOM,
  applyThemeToDOM,
  isImageWallpaper,
  normalizeAccentColor,
  normalizeThemeMode,
} from './theme'

describe('theme utilities', () => {
  it('normalizes theme modes with dark fallback', () => {
    expect(normalizeThemeMode('light')).toBe('light')
    expect(normalizeThemeMode('dark')).toBe('dark')
    expect(normalizeThemeMode('system')).toBe('system')
    expect(normalizeThemeMode('unknown')).toBe('dark')
  })

  it('toggles html dark and light classes cleanly', () => {
    expect(applyThemeToDOM('light')).toBe('light')
    expect(document.documentElement.classList.contains('light')).toBe(true)
    expect(document.documentElement.classList.contains('dark')).toBe(false)

    expect(applyThemeToDOM('dark')).toBe('dark')
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(document.documentElement.classList.contains('light')).toBe(false)
  })

  it('distinguishes image wallpapers from preset identifiers', () => {
    expect(isImageWallpaper('/api/v1/portal/wallpaper?v=1')).toBe(true)
    expect(isImageWallpaper('https://example.com/bg.jpg')).toBe(true)
    expect(isImageWallpaper('preset:aurora')).toBe(false)
    expect(isImageWallpaper('')).toBe(false)
  })

  it('normalizes accent colors and writes accent CSS variables to root', () => {
    expect(normalizeAccentColor('emerald')).toBe('emerald')
    expect(normalizeAccentColor('rose')).toBe('rose')
    expect(normalizeAccentColor('not-a-color')).toBe('blue')

    applyAccentColorToDOM('violet', 'dark')
    expect(document.documentElement.style.getPropertyValue('--accent-top')).toBe('#8b5cf6')

    applyAccentColorToDOM('violet', 'light')
    expect(document.documentElement.style.getPropertyValue('--accent-top')).toBe('#7c3aed')
  })

  it('writes and clamps Liquid Glass CSS variables cleanly', () => {
    applyGlassVarsToDOM(4, 16, 22, 30)
    expect(document.documentElement.style.getPropertyValue('--lg-blur')).toBe('4px')
    expect(document.documentElement.style.getPropertyValue('--lg-tint-alpha')).toBe('0.160')
    expect(document.documentElement.style.getPropertyValue('--lg-popover-alpha')).toBe('0.500')

    applyGlassVarsToDOM(99, -5, 100, 150)
    expect(document.documentElement.style.getPropertyValue('--lg-blur')).toBe('24px')
    expect(document.documentElement.style.getPropertyValue('--lg-tint-alpha')).toBe('0.000')
    expect(document.documentElement.style.getPropertyValue('--lg-popover-alpha')).toBe('0.340')
  })
})
