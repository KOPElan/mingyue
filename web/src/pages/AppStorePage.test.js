import { expect, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
import { gate, setup } from './pageTestHarness'
import AppStore from './AppStorePage.vue'

const preflight = '/api/v1/appstore/preflight'
const prepare = '/api/v1/appstore/prepare-dirs'
const install = '/api/v1/appstore/install'
const missing = ['/apps/new-name/data']
const checked = (paths = []) => ({
  data: { stack_name: 'new-name', stack_dir_exists: false, missing_bind_dirs: paths },
})

async function scenario() {
  const { w, s } = await setup(AppStore, { MyModal: false, MyInput: false })
  s.selectedDetail = {
    id: 'local:demo', title: 'Demo', slug: 'demo', fields: [{ key: 'PORT', label: {} }],
    compose_yaml: 'services: {}',
  }
  Object.assign(s.installForm, { app_id: ' New-Name ', data_root: '/apps', host_port: '8000' })
  s.fieldValues.PORT = '80'
  s.detailStep = 'install'
  s.detailOpen = true
  await w.vm.$nextTick()
  const post = vi.spyOn(apiClient, 'POST').mockResolvedValue({ data: {} })
  return { w, s, post }
}

it('locks the form and rejects a changed stack after a delayed preflight', async () => {
  const { w, s, post } = await scenario()
  const pending = gate()
  post.mockReturnValueOnce(pending.promise)
  const run = s.deploySelectedApp()
  await w.vm.$nextTick()
  expect(w.get('fieldset input').element.matches(':disabled')).toBe(true)
  s.installForm.app_id = 'existing'
  pending.resolve(checked())
  await run
  expect(post).toHaveBeenCalledTimes(1)
  expect(s.deployError).toBeTruthy()
  expect(s.installLocked).toBe(false)
})

it('does not install after the bind directory preparation becomes stale', async () => {
  const { s, post } = await scenario()
  const pending = gate()
  post.mockResolvedValueOnce(checked(missing)).mockReturnValueOnce(pending.promise)
  await s.deploySelectedApp()
  expect(s.preflightModalOpen).toBe(true)
  const run = s.confirmPreflightAndDeploy()
  s.fieldValues.PORT = '81'
  pending.resolve({ data: { preparation_id: 'receipt' } })
  await run
  expect(post.mock.calls.map(([path]) => path)).toEqual([preflight, prepare])
  expect(s.installLocked).toBe(false)
})

it.each([false, true])('installs exactly the checked parameters (prepare=%s)', async prepareDirs => {
  const { s, post } = await scenario()
  post.mockResolvedValueOnce(checked(prepareDirs ? missing : []))
  if (prepareDirs) post.mockResolvedValueOnce({ data: { preparation_id: 'receipt' } })
  await s.deploySelectedApp()
  if (prepareDirs) {
    await s.confirmPreflightAndDeploy()
    expect(post).toHaveBeenCalledWith(prepare, {
      body: { app_id: 'new-name', data_root: '/apps', paths: missing },
    })
  }
  const params = post.mock.calls[0][1].body
  expect(params).toMatchObject({ app_id: 'new-name', host_port: '8000', vars: { PORT: '80' } })
  const payload = post.mock.calls.find(([path]) => path === install)[1].body
  expect(payload).toMatchObject(params)
  expect(payload.preparation_id).toBe(prepareDirs ? 'receipt' : undefined)
  expect(payload).not.toHaveProperty('rollback_on_failure')
  expect(payload).not.toHaveProperty('created_dirs')
})
