import { onMounted, onUnmounted } from 'vue'

// Safari and embedded browsers can leave the layout viewport behind the keyboard.
// Chromium's resizes-content mode already adjusts dvh, so only apply the uncovered gap.
export function useKeyboardViewport() {
  let frame = 0
  const root = document.documentElement
  const viewport = window.visualViewport

  function clear() {
    root.removeAttribute('data-keyboard')
    root.style.removeProperty('--keyboard-top')
    root.style.removeProperty('--keyboard-height')
  }

  function measure() {
    frame = 0
    const field = document.activeElement
    if (!field?.matches('input:not([readonly], [type="checkbox"], [type="radio"], [type="file"], [type="range"], [type="submit"]), textarea:not([readonly]), [contenteditable="true"]')
        || (viewport && Math.abs(viewport.scale - 1) > 0.01)) {
      clear()
      return
    }
    const height = viewport?.height ?? window.innerHeight
    const overlay = window.innerHeight - height > 96
    const shortScreen = height < 480 && window.matchMedia?.('(pointer: coarse)').matches
    if (!overlay && !shortScreen) {
      clear()
      return
    }
    root.dataset.keyboard = ''
    root.style.setProperty('--keyboard-top', (viewport?.offsetTop ?? 0) + 'px')
    root.style.setProperty('--keyboard-height', height + 'px')
  }

  function schedule() {
    if (!frame) frame = requestAnimationFrame(measure)
  }

  onMounted(() => {
    viewport?.addEventListener('resize', schedule)
    viewport?.addEventListener('scroll', schedule)
    window.addEventListener('resize', schedule)
    document.addEventListener('focusin', schedule)
    document.addEventListener('focusout', schedule)
    schedule()
  })
  onUnmounted(() => {
    viewport?.removeEventListener('resize', schedule)
    viewport?.removeEventListener('scroll', schedule)
    window.removeEventListener('resize', schedule)
    document.removeEventListener('focusin', schedule)
    document.removeEventListener('focusout', schedule)
    if (frame) cancelAnimationFrame(frame)
    clear()
  })
}
