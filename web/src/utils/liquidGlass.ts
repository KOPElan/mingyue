import type { Directive } from 'vue'

export interface LiquidGlassParams {
  blur: number
  opacity: number
  refraction: number
  chroma: number
}

const SVG_NS = 'http://www.w3.org/2000/svg'
const MAX_MAP_CACHE = 64
const MAX_MAP_DIM = 420

let params: LiquidGlassParams = {
  blur: 4,
  opacity: 16,
  refraction: 22,
  chroma: 30,
}

let defsRoot: SVGDefsElement | null = null
let rafPending = false
let cachedSupport: boolean | null = null

const mapCache = new Map<string, string>()
const activeElements = new Set<HTMLElement>()
const elementMeta = new WeakMap<
  HTMLElement,
  {
    ro: ResizeObserver
    onPointerMove: (e: PointerEvent) => void
  }
>()

/** Detects whether Chromium SVG backdrop-filter URL refraction is supported. */
export function isChromiumRefractionSupported(): boolean {
  if (cachedSupport !== null) return cachedSupport
  if (typeof window === 'undefined' || typeof CSS === 'undefined' || typeof navigator === 'undefined') {
    return false
  }
  const ua = navigator.userAgent || ''
  const isFirefox = /Firefox\//i.test(ua)
  const navWithUAD = navigator as Navigator & {
    userAgentData?: { brands?: Array<{ brand: string }> }
  }
  const isChromium =
    Boolean(
      navWithUAD.userAgentData?.brands?.some((b) =>
        /Chromium|Google Chrome|Microsoft Edge/i.test(b.brand),
      ),
    ) ||
    (/Chrome|Chromium|Edg\//i.test(ua) && !isFirefox)
  cachedSupport = isChromium && CSS.supports('backdrop-filter', 'url(#lg-probe)')
  return cachedSupport
}

export function registerLiquidDefsRoot(el: SVGDefsElement | null) {
  defsRoot = el
  if (el) {
    refreshAllLiquidGlass()
  }
}

export function getLiquidGlassParams(): LiquidGlassParams {
  return { ...params }
}

export function applyLiquidGlassParams(next: Partial<LiquidGlassParams>) {
  params = {
    blur: typeof next.blur === 'number' ? Math.max(0, Math.min(24, next.blur)) : params.blur,
    opacity: typeof next.opacity === 'number' ? Math.max(0, Math.min(60, next.opacity)) : params.opacity,
    refraction:
      typeof next.refraction === 'number'
        ? Math.max(0, Math.min(44, next.refraction))
        : params.refraction,
    chroma:
      typeof next.chroma === 'number' ? Math.max(0, Math.min(100, next.chroma)) : params.chroma,
  }
  refreshAllLiquidGlass()
}

function createSvgEl<K extends keyof SVGElementTagNameMap>(
  tag: K,
  attrs: Record<string, string | number>,
): SVGElementTagNameMap[K] {
  const el = document.createElementNS(SVG_NS, tag)
  for (const [k, v] of Object.entries(attrs)) {
    el.setAttribute(k, String(v))
  }
  return el
}

export function computeDisplacementMapPixels(
  w: number,
  h: number,
  radius: number,
): { cw: number; ch: number; data: Uint8ClampedArray } {
  const scaleDown = Math.min(1, MAX_MAP_DIM / Math.max(w, h, 1))
  const cw = Math.max(24, Math.round(w * scaleDown))
  const ch = Math.max(24, Math.round(h * scaleDown))
  const r = Math.max(4, Math.min(radius * scaleDown, cw * 0.5, ch * 0.5))
  const bezel = Math.min(r * 0.92, Math.min(cw, ch) * 0.42, 26 * scaleDown)

  const data = new Uint8ClampedArray(cw * ch * 4)
  const cx = cw * 0.5
  const cy = ch * 0.5
  const innerX = cw * 0.5 - r
  const innerY = ch * 0.5 - r

  for (let y = 0; y < ch; y++) {
    const dy = y + 0.5 - cy
    const signY = dy >= 0 ? 1 : -1
    const py = Math.abs(dy) - innerY

    for (let x = 0; x < cw; x++) {
      const dx = x + 0.5 - cx
      const signX = dx >= 0 ? 1 : -1
      const px = Math.abs(dx) - innerX

      const qx = Math.max(px, 0)
      const qy = Math.max(py, 0)
      const distOut = Math.hypot(qx, qy)
      const sd = distOut + Math.min(Math.max(px, py), 0) - r
      const dIn = Math.max(0, -sd)

      const idx = (y * cw + x) * 4
      if (bezel > 0 && dIn < bezel) {
        let nx = 0
        let ny = 0
        if (qx > 0 || qy > 0) {
          const len = distOut || 1
          nx = (qx / len) * signX
          ny = (qy / len) * signY
        } else if (px > py) {
          nx = signX
        } else {
          ny = signY
        }
        // Inward convex lens normals (-nx, -ny) keep every displaced sample strictly inside [0..pw, 0..ph].
        const t = Math.min(1, dIn / bezel)
        const mag = Math.pow(1 - t, 2.0)
        data[idx] = Math.max(0, Math.min(255, Math.round(128 - nx * mag * 127)))
        data[idx + 1] = Math.max(0, Math.min(255, Math.round(128 - ny * mag * 127)))
      } else {
        data[idx] = 128
        data[idx + 1] = 128
      }
      data[idx + 2] = 128
      data[idx + 3] = 255
    }
  }

  return { cw, ch, data }
}

function buildDisplacementDataUrl(w: number, h: number, radius: number): string {
  const pw = Math.max(24, Math.ceil(w))
  const ph = Math.max(24, Math.ceil(h))
  const pr = Math.max(4, Math.min(Math.round(radius), Math.floor(Math.min(pw, ph) / 2)))
  const key = `${pw}x${ph}r${pr}`
  const hit = mapCache.get(key)
  if (hit) return hit

  const { cw, ch, data } = computeDisplacementMapPixels(pw, ph, pr)
  const canvas = document.createElement('canvas')
  canvas.width = cw
  canvas.height = ch
  const ctx = canvas.getContext('2d')
  if (!ctx) return ''

  const img = ctx.createImageData(cw, ch)
  img.data.set(data)
  ctx.putImageData(img, 0, 0)
  const url = canvas.toDataURL('image/png')
  if (mapCache.size >= MAX_MAP_CACHE) {
    const oldest = mapCache.keys().next().value
    if (oldest) mapCache.delete(oldest)
  }
  mapCache.set(key, url)
  return url
}

export function populateLiquidFilter(
  filter: SVGFilterElement,
  pw: number,
  ph: number,
  dataUrl: string,
  p: Pick<LiquidGlassParams, 'blur' | 'refraction' | 'chroma'>,
) {
  filter.textContent = ''

  const blurStd = (p.blur * 0.55).toFixed(2)
  const baseScale = Math.min(p.refraction, Math.min(pw, ph) * 0.35)
  const caFactor = (p.chroma / 100) * 0.28

  let dispInput = 'SourceGraphic'
  if (p.blur > 0.05) {
    filter.appendChild(
      createSvgEl('feGaussianBlur', {
        in: 'SourceGraphic',
        stdDeviation: blurStd,
        edgeMode: 'duplicate',
        result: 'blurred',
      }),
    )
    dispInput = 'blurred'
  }

  // Always use explicit numeric CSS pixel dimensions here (NEVER "100%"):
  // inside filterUnits="objectBoundingBox" with default primitiveUnits="userSpaceOnUse",
  // Chromium resolves "%" against the 0x0 hidden <svg> viewport, producing an empty dispMap!
  filter.appendChild(
    createSvgEl('feImage', {
      href: dataUrl,
      x: '0',
      y: '0',
      width: pw,
      height: ph,
      preserveAspectRatio: 'none',
      result: 'dispMap',
    }),
  )

  if (caFactor > 0.005) {
    const sR = (baseScale * (1 + caFactor)).toFixed(2)
    const sG = baseScale.toFixed(2)
    const sB = (baseScale * (1 - caFactor)).toFixed(2)

    filter.appendChild(
      createSvgEl('feDisplacementMap', {
        in: dispInput,
        in2: 'dispMap',
        scale: sR,
        xChannelSelector: 'R',
        yChannelSelector: 'G',
        result: 'dispR',
      }),
    )
    filter.appendChild(
      createSvgEl('feColorMatrix', {
        in: 'dispR',
        type: 'matrix',
        result: 'onlyR',
        values: '1 0 0 0 0  0 0 0 0 0  0 0 0 0 0  0 0 0 1 0',
      }),
    )

    filter.appendChild(
      createSvgEl('feDisplacementMap', {
        in: dispInput,
        in2: 'dispMap',
        scale: sG,
        xChannelSelector: 'R',
        yChannelSelector: 'G',
        result: 'dispG',
      }),
    )
    filter.appendChild(
      createSvgEl('feColorMatrix', {
        in: 'dispG',
        type: 'matrix',
        result: 'onlyG',
        values: '0 0 0 0 0  0 1 0 0 0  0 0 0 0 0  0 0 0 1 0',
      }),
    )

    filter.appendChild(
      createSvgEl('feDisplacementMap', {
        in: dispInput,
        in2: 'dispMap',
        scale: sB,
        xChannelSelector: 'R',
        yChannelSelector: 'G',
        result: 'dispB',
      }),
    )
    filter.appendChild(
      createSvgEl('feColorMatrix', {
        in: 'dispB',
        type: 'matrix',
        result: 'onlyB',
        values: '0 0 0 0 0  0 0 0 0 0  0 0 1 0 0  0 0 0 1 0',
      }),
    )

    filter.appendChild(
      createSvgEl('feBlend', {
        in: 'onlyR',
        in2: 'onlyG',
        mode: 'screen',
        result: 'rg',
      }),
    )
    filter.appendChild(
      createSvgEl('feBlend', {
        in: 'rg',
        in2: 'onlyB',
        mode: 'screen',
      }),
    )
  } else {
    filter.appendChild(
      createSvgEl('feDisplacementMap', {
        in: dispInput,
        in2: 'dispMap',
        scale: baseScale.toFixed(2),
        xChannelSelector: 'R',
        yChannelSelector: 'G',
      }),
    )
  }
}

function getOrBuildFilter(w: number, h: number, radius: number): string | null {
  if (!defsRoot) return null
  const pw = Math.max(24, Math.ceil(w))
  const ph = Math.max(24, Math.ceil(h))
  const pr = Math.max(4, Math.min(Math.round(radius), Math.floor(Math.min(pw, ph) / 2)))
  const id = `lg-f-${pw}x${ph}-r${pr}`
  const sig = `${params.blur.toFixed(1)}:${params.refraction}:${params.chroma}`

  let filter = defsRoot.querySelector(`#${id}`) as SVGFilterElement | null
  if (filter && filter.dataset.sig === sig) {
    return id
  }

  const dataUrl = buildDisplacementDataUrl(pw, ph, pr)
  if (!dataUrl) return null

  if (!filter) {
    filter = createSvgEl('filter', {
      id,
      x: '0',
      y: '0',
      width: '1',
      height: '1',
      filterUnits: 'objectBoundingBox',
      'color-interpolation-filters': 'sRGB',
    })
    defsRoot.appendChild(filter)
  }
  filter.dataset.sig = sig
  populateLiquidFilter(filter, pw, ph, dataUrl, params)
  return id
}

function updateElement(el: HTMLElement) {
  if (!el.isConnected) return
  if (!isChromiumRefractionSupported() || params.refraction <= 0 || !defsRoot) {
    el.style.backdropFilter = ''
    el.style.setProperty('-webkit-backdrop-filter', '')
    return
  }

  const rect = el.getBoundingClientRect()
  if (rect.width < 12 || rect.height < 12) return

  const cs = getComputedStyle(el)
  const rawR = parseFloat(cs.borderTopLeftRadius) || 16
  const radius = Math.min(rawR, rect.width * 0.5, rect.height * 0.5)
  const filterId = getOrBuildFilter(rect.width, rect.height, radius)
  if (!filterId) return

  const isLight = document.documentElement.classList.contains('light')
  const sat = isLight ? '175%' : '165%'
  const bright = isLight ? '1.02' : '1.04'
  el.style.setProperty('-webkit-backdrop-filter', '')
  el.style.backdropFilter = `url(#${filterId}) saturate(${sat}) brightness(${bright})`
}

export function refreshAllLiquidGlass() {
  if (typeof window === 'undefined' || rafPending) return
  rafPending = true
  window.requestAnimationFrame(() => {
    rafPending = false
    activeElements.forEach((el) => updateElement(el))
  })
}

export const vLiquidGlass: Directive<HTMLElement> = {
  mounted(el) {
    if (typeof window === 'undefined') return
    activeElements.add(el)

    const ro = new ResizeObserver(() => {
      refreshAllLiquidGlass()
    })
    ro.observe(el)

    const onPointerMove = (e: PointerEvent) => {
      const r = el.getBoundingClientRect()
      if (r.width <= 0 || r.height <= 0) return
      const x = (((e.clientX - r.left) / r.width) * 100).toFixed(1)
      const y = (((e.clientY - r.top) / r.height) * 100).toFixed(1)
      el.style.setProperty('--lg-mx', `${x}%`)
      el.style.setProperty('--lg-my', `${y}%`)
    }
    el.addEventListener('pointermove', onPointerMove, { passive: true })

    elementMeta.set(el, { ro, onPointerMove })
    updateElement(el)
  },
  updated(el) {
    refreshAllLiquidGlass()
    updateElement(el)
  },
  unmounted(el) {
    activeElements.delete(el)
    const meta = elementMeta.get(el)
    if (meta) {
      meta.ro.disconnect()
      el.removeEventListener('pointermove', meta.onPointerMove)
      elementMeta.delete(el)
    }
  },
}
