import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'
import { useCollapsibleSidebar } from './useCollapsibleSidebar'

function createMemoryStorage(): Storage {
  const map = new Map<string, string>()
  return {
    get length() {
      return map.size
    },
    clear() {
      map.clear()
    },
    getItem(key: string) {
      return map.get(key) ?? null
    },
    key(index: number) {
      return Array.from(map.keys())[index] ?? null
    },
    removeItem(key: string) {
      map.delete(key)
    },
    setItem(key: string, value: string) {
      map.set(key, String(value))
    },
  }
}

function mountSidebar(storageKey: string, minDesktopWidth = 768) {
  let api!: ReturnType<typeof useCollapsibleSidebar>
  const wrapper = mount(
    defineComponent({
      setup() {
        api = useCollapsibleSidebar(storageKey, { minDesktopWidth, showDelayMs: 60 })
        return {}
      },
      template: '<div />',
    }),
  )
  return { wrapper, api }
}

function makeFakeEvent(rect: Partial<DOMRect>): Event {
  return {
    currentTarget: {
      getBoundingClientRect: () => ({
        x: 0,
        y: 0,
        left: 0,
        top: 100,
        right: 52,
        bottom: 140,
        width: 52,
        height: 40,
        toJSON: () => ({}),
        ...rect,
      }),
    },
  } as unknown as Event
}

describe('useCollapsibleSidebar', () => {
  const originalWidth = window.innerWidth
  const originalLocalStorage = globalThis.localStorage

  beforeEach(() => {
    vi.useFakeTimers()
    Object.defineProperty(globalThis, 'localStorage', {
      value: createMemoryStorage(),
      configurable: true,
    })
    Object.defineProperty(window, 'innerWidth', { value: 1280, configurable: true })
  })

  afterEach(() => {
    vi.useRealTimers()
    Object.defineProperty(window, 'innerWidth', { value: originalWidth, configurable: true })
    Object.defineProperty(globalThis, 'localStorage', {
      value: originalLocalStorage,
      configurable: true,
    })
  })

  it('persists collapsed state and hides active hover when toggled', () => {
    const key = 'test.sidebar.persist'
    localStorage.setItem(key, '1')

    const { wrapper, api } = mountSidebar(key)
    expect(api.collapsed.value).toBe(true)

    api.showHover(makeFakeEvent({ right: 50, top: 20, height: 40 }), { label: 'Overview' })
    vi.advanceTimersByTime(60)
    expect(api.hover.visible).toBe(true)

    api.toggleCollapsed()
    expect(api.collapsed.value).toBe(false)
    expect(localStorage.getItem(key)).toBe('0')
    expect(api.hover.visible).toBe(false)

    api.toggleCollapsed()
    expect(api.collapsed.value).toBe(true)
    expect(localStorage.getItem(key)).toBe('1')
    wrapper.unmount()
  })

  it('ignores hover when expanded or below minDesktopWidth and positions pill when collapsed', () => {
    const { wrapper, api } = mountSidebar('test.sidebar.hover', 1024)

    api.showHover(makeFakeEvent({}), { label: 'Files' })
    vi.advanceTimersByTime(100)
    expect(api.hover.visible).toBe(false)

    api.setCollapsed(true)
    Object.defineProperty(window, 'innerWidth', { value: 800, configurable: true })
    api.showHover(makeFakeEvent({}), { label: 'Files' })
    vi.advanceTimersByTime(100)
    expect(api.hover.visible).toBe(false)

    Object.defineProperty(window, 'innerWidth', { value: 1280, configurable: true })
    api.showHover(makeFakeEvent({ right: 60, top: 100, height: 40 }), {
      label: 'Anydrop 文件库',
      subtitle: '/home/elan/Anydrop',
      badge: 3,
    })
    vi.advanceTimersByTime(60)
    expect(api.hover.visible).toBe(true)
    expect(api.hover.x).toBe(70)
    expect(api.hover.y).toBe(120)
    expect(api.hover.label).toBe('Anydrop 文件库')
    expect(api.hover.subtitle).toBe('/home/elan/Anydrop')
    expect(api.hover.badge).toBe(3)

    // Gliding to another icon updates immediately while already visible
    api.showHover(makeFakeEvent({ right: 60, top: 160, height: 40 }), { label: '主目录 (~)' })
    expect(api.hover.label).toBe('主目录 (~)')
    expect(api.hover.y).toBe(180)

    api.hideHover()
    expect(api.hover.visible).toBe(false)
    wrapper.unmount()
  })
})
