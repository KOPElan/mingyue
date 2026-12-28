import { expect, it, vi } from 'vitest'
import { setup } from './pageTestHarness'
import PortalSettingsPage from './PortalSettingsPage.vue'

it('preserves the draft when previewing theme and language cards, then saves the chosen launch mode', async () => {
  const { w, s } = await setup(PortalSettingsPage, { MyRadioGroup: false, MyFormField: false, MyInput: false })
  const groups = w.findAll('[role="radiogroup"][data-variant="card"]')
  expect(groups).toHaveLength(3)
  for (const group of groups) expect(group.attributes('aria-label')).toBeTruthy()
  const save = vi.spyOn(s.portal, 'saveSettings').mockResolvedValue({})
  await w.get('#portal-title').setValue('My workspace')
  await groups[1].get('[value="fullscreen"]').setValue()
  await groups[2].get('[value="light"]').setValue()
  await groups[0].get('[value="en-US"]').setValue()
  expect(s.portal.settings).toMatchObject({ theme_mode: 'light', locale: 'en-US' })
  expect(w.get('#portal-title').element.value).toBe('My workspace')
  expect(groups[1].get('[value="fullscreen"]').element.checked).toBe(true)
  expect(save).not.toHaveBeenCalled()
  await s.savePortalConfig()
  expect(save).toHaveBeenCalledWith(expect.objectContaining({
    title: 'My workspace', app_launch_mode: 'fullscreen', locale: 'en-US', theme_mode: 'light',
  }))
})
