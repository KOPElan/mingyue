import { mount, enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { nextTick } from 'vue'
import { afterEach, expect, it, vi } from 'vitest'
import AppWorkspace from './AppWorkspace.vue'

enableAutoUnmount(afterEach)
afterEach(() => vi.unstubAllGlobals())

function renderWorkspace() {
  const media = Object.assign(new EventTarget(), { matches: false })
  vi.stubGlobal('matchMedia', () => media)
  const wrapper = mount(AppWorkspace, {
    attachTo: document.body,
    props: {
      desktopWidth: '15rem',
      drawerTitle: 'Navigation',
      compact: true,
      mobileOpen: false,
      'onUpdate:mobileOpen': (value) => wrapper.setProps({ mobileOpen: value }),
    },
    slots: { sidebar: '<button>Navigate</button>', default: '<button>Open</button>' },
  })
  async function resize(matches) {
    media.matches = matches
    media.dispatchEvent(Object.assign(new Event('change'), { matches }))
    await nextTick()
  }
  return { wrapper, resize }
}

it('keeps the compact desktop rail, hides the closed drawer and resets mobile state on resize', async () => {
  const { wrapper, resize } = renderWorkspace()
  const width = () => wrapper.get('aside').element.style.getPropertyValue('--my-sidebar-w')
  expect(width()).toBe('60px')
  await resize(true)
  expect(document.querySelector('.my-drawer')).toBeNull()
  await wrapper.setProps({ mobileOpen: true })
  expect(document.querySelector('.my-drawer')?.getAttribute('aria-label')).toBe('Navigation')
  expect(wrapper.find('aside').exists()).toBe(false)
  await resize(false)
  expect(wrapper.props('mobileOpen')).toBe(false)
  expect(width()).toBe('60px')
  expect(document.querySelector('.my-drawer-layer')).toBeNull()
  await wrapper.setProps({ compact: false })
  expect(width()).not.toBe('60px')
})

it.each(['Escape', 'backdrop'])('restores focus and main controls on %s dismissal', async (method) => {
  const { wrapper, resize } = renderWorkspace()
  await resize(true)
  const trigger = wrapper.get('.my-split-main button').element
  trigger.focus()
  await wrapper.setProps({ mobileOpen: true })
  await flushPromises()
  expect(document.querySelector('.my-drawer').contains(document.activeElement)).toBe(true)
  expect(trigger.closest('[inert]')).toBeTruthy()
  if (method === 'Escape') {
    const parent = vi.fn()
    window.addEventListener('keydown', parent)
    try {
      document.activeElement.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
      expect(parent).not.toHaveBeenCalled()
    } finally {
      window.removeEventListener('keydown', parent)
    }
  } else {
    document.querySelector('.my-drawer-layer').click()
  }
  await flushPromises()
  expect(document.querySelector('.my-drawer')).toBeNull()
  expect(trigger.closest('[inert]')).toBeNull()
  expect(document.activeElement).toBe(trigger)
})
