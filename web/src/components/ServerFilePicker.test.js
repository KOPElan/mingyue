import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { DOMWrapper, enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { t } from '@/i18n'
import ServerFilePicker from './ServerFilePicker.vue'

enableAutoUnmount(afterEach)
afterEach(() => vi.restoreAllMocks())
const file = (path, extra = {}) => ({ path, name: path.split('/').at(-1), size: 12, mode: '-rw-r--r--', ...extra })
const dir = (path, entries, parent = '/') => ({ data: { path, entries, parent } })
let get
beforeEach(() => {
  setActivePinia(createPinia())
  get = vi.spyOn(apiClient, 'GET').mockResolvedValueOnce({ data: {
    default_home: '/home', quick_roots: [{ name: 'Data', path: '/data' }, { name: 'Home', path: '/home' }],
  } })
})

async function open(props = {}) {
  const wrapper = mount(ServerFilePicker, { attachTo: document.body, props: { excluded: [], limit: 2, ...props } })
  await flushPromises()
  const ui = new DOMWrapper(document.body)
  const button = text => ui.findAll('button').find(b => b.text() === text)
  const check = name => ui.get('input[aria-label="' + t('files.selectFile', { name }) + '"]')
  return { wrapper, ui, button, check }
}

it('browses and filters metadata, retaining only explicit eligible selections across folders', async () => {
  const first = file('/work/first.md')
  const last = file('/work/docs/last.md')
  get.mockResolvedValueOnce(dir('/work', [
    file('/work/docs', { is_dir: true }), first, file('/work/link', { is_symlink: true }),
    file('/work/socket', { mode: 'Srw-------' }), file('/work/imported.md'),
  ])).mockResolvedValueOnce(dir('/work/docs', [last, file('/work/docs/other.md')], '/work'))
  const { ui, wrapper, button, check } = await open({ initialDir: '/work', excluded: ['/work/imported.md'] })
  expect(ui.get('code').text()).toBe('/work')
  for (const name of ['socket', 'link', 'imported.md']) expect(check(name).element.disabled).toBe(true)
  await ui.get('input[type=search]').setValue('FIRST')
  expect(ui.findAll('input[type=checkbox]')).toHaveLength(1)
  await check('first.md').setValue(true)
  await ui.get('input[type=search]').setValue('')
  await button('docs').trigger('click')
  await flushPromises()
  await check('last.md').setValue(true)
  expect(check('other.md').element.disabled).toBe(true)
  expect(wrapper.emitted('select')).toBeUndefined()
  await button(t('files.addSelection', { count: 2 })).trigger('click')
  expect(wrapper.emitted('select')).toEqual([[[first, last]]])
  expect(get.mock.calls.map(([path, opt]) => [path, opt.params?.query.path])).toEqual([
    ['/api/v1/files/roots', undefined], ['/api/v1/files/list', '/work'], ['/api/v1/files/list', '/work/docs'],
  ])
})

it('ignores stale requests and can return from a denied parent without selecting files', async () => {
  let finish
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    .mockResolvedValueOnce(dir('/data', [file('/data/plan')]))
    .mockResolvedValueOnce({ error: { detail: 'denied' } })
    .mockResolvedValueOnce(dir('/data', [file('/data/plan')]))
    .mockResolvedValueOnce(dir('/home', []))
  const { wrapper, ui, button } = await open()
  await button('Data').trigger('click')
  await flushPromises()
  expect(get.mock.calls[1][1].signal.aborted).toBe(true)
  finish(dir('/home', [file('/home/stale')]))
  await flushPromises()
  expect(ui.get('code').text()).toBe('/data')
  await ui.get('button[aria-label="' + t('files.parentDir') + '"]').trigger('click')
  await flushPromises()
  expect(ui.get('[role=alert]').text()).toContain('denied')
  await button(t('common.back')).trigger('click')
  await flushPromises()
  expect(get.mock.calls.at(-1)[1].params.query.path).toBe('/data')
  await button(t('files.homeDir')).trigger('click')
  await flushPromises()
  expect(ui.get('code').text()).toBe('/home')
  await button(t('common.cancel')).trigger('click')
  expect(wrapper.emitted('close')).toHaveLength(1)
  expect(wrapper.emitted('select')).toBeUndefined()
})

it('bounds large directory rendering and searches beyond the first page locally', async () => {
  get.mockResolvedValueOnce(dir('/home', Array.from({ length: 101 }, (_, i) => file('/home/item-' + i))))
  const { ui, check } = await open()
  expect(ui.findAll('input[type=checkbox]')).toHaveLength(100)
  await ui.get('input[type=search]').setValue('item-100')
  expect(check('item-100').exists()).toBe(true)
  expect(get).toHaveBeenCalledTimes(2)
})
