import { afterEach, beforeEach, describe, expect, it } from 'vitest'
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

function makeFakeEvent(type = 'mouseenter'): Event {
  return { type, currentTarget: document.createElement('button') } as unknown as Event
}

describe('useCollapsibleSidebar', () => {
  const originalWidth = window.innerWidth
  const originalLocalStorage = globalThis.localStorage

  beforeEach(() => {
    Object.defineProperty(globalThis, 'localStorage', {
      value: createMemoryStorage(),
      configurable: true,
    })
    Object.defineProperty(window, 'innerWidth', { value: 1280, configurable: true })
  })

  afterEach(() => {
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

    api.showHover(makeFakeEvent(), { label: 'Overview' })
    expect(api.hover.value).toBeTruthy()

    api.toggleCollapsed()
    expect(api.collapsed.value).toBe(false)
    expect(localStorage.getItem(key)).toBe('0')
    expect(api.hover.value).toBeNull()

    api.toggleCollapsed()
    expect(api.collapsed.value).toBe(true)
    expect(localStorage.getItem(key)).toBe('1')
    wrapper.unmount()
  })

  it('ignores hover when expanded or below minDesktopWidth and delegates positioning when collapsed', () => {
    const { wrapper, api } = mountSidebar('test.sidebar.hover', 1024)

    api.showHover(makeFakeEvent(), { label: 'Files' })
    expect(api.hover.value).toBeNull()

    api.setCollapsed(true)
    Object.defineProperty(window, 'innerWidth', { value: 800, configurable: true })
    api.showHover(makeFakeEvent(), { label: 'Files' })
    expect(api.hover.value).toBeNull()

    Object.defineProperty(window, 'innerWidth', { value: 1280, configurable: true })
    api.showHover(makeFakeEvent(), {
      label: 'Anydrop 文件库',
      subtitle: '/home/elan/Anydrop',
      badge: 3,
    })
    expect(api.hover.value).toBeTruthy()
    expect(api.hover.value?.anchor).toBeInstanceOf(HTMLElement)
    expect(api.hover.value?.delay).toBe(60)
    expect(api.hover.value?.label).toBe('Anydrop 文件库')
    expect(api.hover.value?.subtitle).toBe('/home/elan/Anydrop')
    expect(api.hover.value?.badge).toBe(3)

    // Keyboard focus bypasses the pointer delay.
    api.showHover(makeFakeEvent('focus'), { label: '主目录 (~)' })
    expect(api.hover.value?.label).toBe('主目录 (~)')
    expect(api.hover.value?.delay).toBe(0)

    api.hideHover()
    expect(api.hover.value).toBeNull()
    wrapper.unmount()
  })
})
