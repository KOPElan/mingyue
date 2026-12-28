import { mount, enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { h } from 'vue'
import { afterEach, expect, it, vi } from 'vitest'
import { Folder } from 'lucide-vue-next'
import AppSidebarNav from './AppSidebarNav.vue'

enableAutoUnmount(afterEach)
const item = { id: '42', label: '项目', icon: Folder, subtitle: '/demo', detail: true, badge: 2 }
const props = { items: [item], selected: '42', label: '导航', compact: true }

it('anchors hints to the focused button and keeps the original item on selection', async () => {
  const nav = mount(AppSidebarNav, { props, attachTo: document.body })
  const button = nav.get('button[aria-current=page]')
  expect(nav.get('nav').attributes('aria-label')).toBe('导航')
  expect(button.text()).toContain(item.label)
  button.element.focus()
  await flushPromises()
  const hints = document.querySelectorAll('[role="tooltip"]')
  expect(hints).toHaveLength(1)
  expect(hints[0].textContent).toContain(item.label)
  expect(hints[0].textContent).toContain(item.subtitle)
  await button.trigger('click')
  expect(nav.emitted('select')[0][0]).toEqual(item)
})

it('keeps editing and navigation independently operable for projects and bookmarks', async () => {
  const edit = vi.fn()
  const nav = mount(AppSidebarNav, {
    props: { ...props, compact: false },
    slots: { actions: ({ item }) => h('button', { onClick: () => edit(item.id) }, '编辑') },
  })
  expect(nav.find('button button').exists()).toBe(false)
  await nav.get('.my-nav-actions button').trigger('click')
  expect(edit).toHaveBeenCalledWith(item.id)
  expect(nav.emitted('select')).toBeUndefined()
  await nav.get('button.my-nav-item').trigger('click')
  expect(nav.emitted('select')[0][0]).toEqual(item)
})
