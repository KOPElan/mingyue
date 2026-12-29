import { mount, enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { MyAppShell } from '@mingyue-ui/vue'
import { afterEach, expect, it, vi } from 'vitest'
import AppHeaderSearch from './AppHeaderSearch.vue'

enableAutoUnmount(afterEach)
afterEach(() => vi.unstubAllGlobals())

async function render(mobile) {
  const media = Object.assign(new EventTarget(), { matches: mobile })
  vi.stubGlobal('matchMedia', () => media)
  const wrapper = mount({
    components: { MyAppShell, AppHeaderSearch },
    data: () => ({ query: '', clicks: 0 }),
    template: `<MyAppShell wrap-center>
      <AppHeaderSearch ref="search" v-model="query" placeholder="Filter">
        <template #suffix><button id="sort">Sort</button></template>
      </AppHeaderSearch>
      <button id="outside" @click.stop="clicks++">Outside</button>
    </MyAppShell>`,
  }, { attachTo: document.body })
  await flushPromises()
  return { wrapper, media }
}

const trigger = '#my-app-header-extra-page button[aria-label="Filter"]'
const input = '#my-app-header-center-page input'

it('collapses only on outside clicks, keeps filters and lets the tapped control run', async () => {
  const { wrapper } = await render(true)
  expect(wrapper.find(input).exists()).toBe(false)
  await wrapper.get(trigger).trigger('click')
  await flushPromises()
  expect(document.activeElement).toBe(wrapper.get(input).element)
  await wrapper.get(input).setValue('archive')
  await wrapper.get('#sort').trigger('click')
  expect(wrapper.get(trigger).attributes('aria-expanded')).toBe('true')
  await wrapper.get('#outside').trigger('click')
  expect(wrapper.vm.clicks).toBe(1)
  expect(wrapper.find(input).exists()).toBe(false)
  await wrapper.vm.$refs.search.focus()
  expect(wrapper.get(input).element.value).toBe('archive')
  await wrapper.get('.my-search button.my-btn').trigger('click')
  expect(wrapper.vm.query).toBe('')
  await wrapper.get(input).trigger('keydown', { key: 'Escape' })
  expect(document.activeElement).toBe(wrapper.get(trigger).element)
  expect(wrapper.find(input).exists()).toBe(false)
})

it('keeps desktop search visible and resets the disclosure on breakpoint changes', async () => {
  const { wrapper, media } = await render(false)
  expect(wrapper.find(trigger).exists()).toBe(false)
  await wrapper.get(input).setValue('report')
  await wrapper.get('#outside').trigger('click')
  expect(wrapper.get(input).element.value).toBe('report')
  for (const matches of [true, false, true]) {
    media.matches = matches
    media.dispatchEvent(new Event('change'))
    await flushPromises()
    expect(wrapper.find(input).exists()).toBe(!matches)
    if (matches) await wrapper.get(trigger).trigger('click')
  }
  expect(wrapper.get(input).element.value).toBe('report')
})

it('reserves symmetric space for the title and buttons, and resets when search wraps', async () => {
  let resize
  const disconnect = vi.fn()
  vi.stubGlobal('ResizeObserver', class {
    constructor(fn) { resize = fn }
    observe() {}
    disconnect = disconnect
  })
  const { wrapper } = await render(false)
  const center = wrapper.get('#my-app-header-center-page').element
  const field = center.firstElementChild
  const left = center.previousElementSibling
  const right = center.nextElementSibling
  Object.defineProperty(left, 'offsetWidth', { value: 90, configurable: true })
  Object.defineProperty(right, 'offsetWidth', { value: 184 })
  left.getBoundingClientRect = () => ({ bottom: 44 })
  right.getBoundingClientRect = () => ({ bottom: 44 })
  resize()
  expect(field.style.marginLeft).toBe('94px')
  Object.defineProperty(left, 'offsetWidth', { value: 220 })
  resize()
  expect(field.style.marginRight).toBe('36px')
  expect(field.style.marginLeft).toBe('0px')
  center.getBoundingClientRect = () => ({ top: 52 })
  resize()
  expect(field.style.marginRight).toBe('0px')
  wrapper.unmount()
  expect(disconnect).toHaveBeenCalled()
})
