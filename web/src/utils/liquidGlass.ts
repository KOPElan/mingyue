import type { Directive } from 'vue'
import {
  applyLiquidGlassParams,
  attachLiquidGlass,
  computeDisplacementMapPixels,
  getLiquidGlassParams,
  isChromiumRefractionSupported,
  populateLiquidFilter,
  refreshAllLiquidGlass,
  registerLiquidDefsRoot,
  type LiquidGlassParams,
} from '@mingyue-ui/core'

export {
  applyLiquidGlassParams,
  computeDisplacementMapPixels,
  getLiquidGlassParams,
  isChromiumRefractionSupported,
  populateLiquidFilter,
  refreshAllLiquidGlass,
  registerLiquidDefsRoot,
  type LiquidGlassParams,
}

const detachMap = new WeakMap<HTMLElement, () => void>()

export const vLiquidGlass: Directive<HTMLElement, boolean | undefined> = {
  mounted(el, binding) {
    if (binding.value === false) return
    const detachCore = attachLiquidGlass(el)
    const onPointerMove = (e: PointerEvent) => {
      const r = el.getBoundingClientRect()
      if (r.width <= 0 || r.height <= 0) return
      el.style.setProperty('--lg-mx', `${(((e.clientX - r.left) / r.width) * 100).toFixed(1)}%`)
      el.style.setProperty('--lg-my', `${(((e.clientY - r.top) / r.height) * 100).toFixed(1)}%`)
    }
    el.addEventListener('pointermove', onPointerMove, { passive: true })
    detachMap.set(el, () => {
      el.removeEventListener('pointermove', onPointerMove)
      detachCore()
    })
  },
  updated(el, binding) {
    const existing = detachMap.get(el)
    if (binding.value === false) {
      if (existing) {
        existing()
        detachMap.delete(el)
      }
      return
    }
    if (!existing) {
      const detachCore = attachLiquidGlass(el)
      const onPointerMove = (e: PointerEvent) => {
        const r = el.getBoundingClientRect()
        if (r.width <= 0 || r.height <= 0) return
        el.style.setProperty('--lg-mx', `${(((e.clientX - r.left) / r.width) * 100).toFixed(1)}%`)
        el.style.setProperty('--lg-my', `${(((e.clientY - r.top) / r.height) * 100).toFixed(1)}%`)
      }
      el.addEventListener('pointermove', onPointerMove, { passive: true })
      detachMap.set(el, () => {
        el.removeEventListener('pointermove', onPointerMove)
        detachCore()
      })
    } else {
      refreshAllLiquidGlass()
    }
  },
  unmounted(el) {
    const detach = detachMap.get(el)
    if (detach) {
      detach()
      detachMap.delete(el)
    }
  },
}
