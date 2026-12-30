import { afterEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { t } from '@/i18n'
import FileReferenceCard from './FileReferenceCard.vue'

enableAutoUnmount(afterEach)
afterEach(() => { vi.unstubAllGlobals(); vi.restoreAllMocks() })

it('does not download a missing source as an error document and retries the live URL', async () => {
  const url = '/api/v1/agents/attachments/1/raw'
  const w = mount(FileReferenceCard, { props: { name: 'report.txt', size: 50, url, removable: true } })
  const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
  const http = vi.fn().mockResolvedValueOnce(new Response('missing', { status: 404 })).mockResolvedValue(new Response('new'))
  vi.stubGlobal('fetch', http)
  await w.get('button').trigger('click')
  await flushPromises()
  expect(w.get('[role=alert]').text()).toBe(t('files.referenceUnavailable'))
  expect(click).not.toHaveBeenCalled()
  await w.get('button').trigger('click')
  await flushPromises()
  expect(click).toHaveBeenCalledOnce()
  expect(w.find('[role=alert]').exists()).toBe(false)
  await w.findAll('button').at(-1).trigger('click')
  expect(w.emitted('remove')).toHaveLength(1)
  expect(http).toHaveBeenCalledTimes(2)
  expect(http).toHaveBeenCalledWith(url, expect.objectContaining({ method: 'HEAD', cache: 'no-store' }))
})
