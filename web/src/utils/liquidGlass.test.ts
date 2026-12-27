import { describe, expect, it } from 'vitest'
import { computeDisplacementMapPixels, populateLiquidFilter } from '@mingyue-ui/core'

describe('liquidGlass optical helpers', () => {
  it('encodes inward convex lens normals along edges and neutral 128 in the flat center', () => {
    const { cw, ch, data } = computeDisplacementMapPixels(160, 120, 22)
    expect(cw).toBe(160)
    expect(ch).toBe(120)

    const px = (x: number, y: number) => {
      const i = (y * cw + x) * 4
      return { r: data[i]!, g: data[i + 1]!, b: data[i + 2]!, a: data[i + 3]! }
    }

    // Flat interior stays neutral (zero displacement)
    const center = px(Math.floor(cw / 2), Math.floor(ch / 2))
    expect(center.r).toBe(128)
    expect(center.g).toBe(128)
    expect(center.a).toBe(255)

    // Left edge shifts inward (+X => R > 128), right edge shifts inward (-X => R < 128)
    expect(px(0, Math.floor(ch / 2)).r).toBeGreaterThan(200)
    expect(px(cw - 1, Math.floor(ch / 2)).r).toBeLessThan(60)

    // Top edge shifts inward (+Y => G > 128), bottom edge shifts inward (-Y => G < 128)
    expect(px(Math.floor(cw / 2), 0).g).toBeGreaterThan(200)
    expect(px(Math.floor(cw / 2), ch - 1).g).toBeLessThan(60)
  })

  it('uses explicit numeric pixel dimensions on feImage instead of percentages', () => {
    const filter = document.createElementNS('http://www.w3.org/2000/svg', 'filter')
    populateLiquidFilter(filter, 320, 148, 'data:image/png;base64,AA==', {
      blur: 4,
      refraction: 22,
      chroma: 30,
    })

    const feImage = filter.querySelector('feImage')
    expect(feImage).not.toBeNull()
    expect(feImage?.getAttribute('width')).toBe('320')
    expect(feImage?.getAttribute('height')).toBe('148')
    expect(filter.querySelector('feGaussianBlur')).not.toBeNull()

    const dispMaps = filter.querySelectorAll('feDisplacementMap')
    expect(dispMaps.length).toBe(3)
    dispMaps.forEach((dm) => {
      expect(dm.getAttribute('in')).toBe('blurred')
    })
  })

  it('skips feGaussianBlur when blur <= 0.05 and caps scale on small elements', () => {
    const filter = document.createElementNS('http://www.w3.org/2000/svg', 'filter')
    populateLiquidFilter(filter, 40, 40, 'data:image/png;base64,AA==', {
      blur: 0,
      refraction: 44,
      chroma: 0,
    })

    expect(filter.querySelector('feGaussianBlur')).toBeNull()
    const disp = filter.querySelector('feDisplacementMap')
    expect(disp).not.toBeNull()
    expect(disp?.getAttribute('in')).toBe('SourceGraphic')
    expect(disp?.getAttribute('scale')).toBe('14.00')
  })
})
