import { expect, it } from 'vitest'
import { t } from '@/i18n'
import { setup } from './pageTestHarness'
import Store from './StoreSettingsPage.vue'
import Agents from './AgentSettingsPage.vue'

const fields = {
  AgentModelPicker: false, MySearchSelect: false,
  MyFormField: false, MyModal: false, MyInput: false, MySelect: false, MyTextarea: false,
  MyPathInput: false, PathInput: false, MyChip: false, MyButton: false,
}

function checkFields(form, count, required) {
  // MySearchSelect submits through a hidden proxy. Its label belongs to the combobox.
  const inputs = form.findAll('input:not([type=checkbox]), select:not(.my-picker-value), textarea')
  expect(inputs).toHaveLength(count)
  for (const { element } of inputs) {
    expect(element.id).toBeTruthy()
    expect(element.labels).toHaveLength(1)
    expect(element.labels[0].htmlFor).toBe(element.id)
    expect(element.labels[0].control).toBe(element)
    expect(element.labels[0].textContent.trim()).toBeTruthy()
    expect(!!element.labels[0].querySelector('.my-field-required')).toBe(element.required)
  }
  expect(inputs.filter(({ element }) => element.required)).toHaveLength(required)
}

it('names the agent settings and profile fields and preserves native validation', async () => {
  const { w, s } = await setup(Agents, fields)
  const settings = w.get('form')
  checkFields(settings, 6, 0)
  const directory = settings.get('input[name="default_projects_dir"]')
  const hint = settings.get('.my-field-hint')
  expect(hint.text()).toBeTruthy()
  expect(directory.attributes('aria-describedby')).toBe(hint.attributes('id'))
  s.openProfileModal()
  await w.vm.$nextTick()
  const form = w.get('[role="dialog"] form')
  checkFields(form, 6, 2)
  const combo = form.get('input[role="combobox"]')
  const proxy = form.get('select.my-picker-value')
  expect(proxy.attributes('aria-hidden')).toBe('true')
  expect(proxy.element.tabIndex).toBe(-1)
  expect(form.element.checkValidity()).toBe(false)
  await form.findAll('button').find(b => b.text() === t('agentSet.manualModel')).trigger('click')
  checkFields(form, 6, 2)
  expect(form.find('select.my-picker-value').exists()).toBe(false)
  const manual = form.get('input[id="' + combo.element.id + '"]')
  await manual.setValue('private-model')
  expect(s.profileForm.model).toBe('private-model')
  expect(form.element.checkValidity()).toBe(false)
  await form.get('input[required]').setValue('Review')
  await form.findAll('input[required]')[1].setValue('review')
  expect(form.element.checkValidity()).toBe(true)
  expect(s.profileForm.slug).toBe('review')
})

it.each([
  ['openAddSourceModal', 3, 2],
  ['openCreateLocalModal', 5, 1],
  ['openImportModal', 2, 1],
])('associates store fields and required markers in %s', async (open, count, required) => {
  const { w, s } = await setup(Store, fields)
  s[open]()
  await w.vm.$nextTick()
  const form = w.get('[role="dialog"] form')
  checkFields(form, count, required)
  expect(form.element.checkValidity()).toBe(false)
  if (open === 'openImportModal') {
    const directory = form.get('input[name="local_path"]')
    const initialLabel = directory.element.labels[0].textContent
    await directory.setValue('/srv/store')
    expect(form.element.checkValidity()).toBe(true)
    await w.findAll('[role="dialog"] .my-chip')[1].trigger('click')
    const gitForm = w.get('[role="dialog"] form')
    checkFields(gitForm, 4, 2)
    expect(gitForm.element.checkValidity()).toBe(false)
    const destination = gitForm.get('input[name="local_path"]')
    expect(destination.element.labels[0].textContent).not.toBe(initialLabel)
    expect(destination.element.required).toBe(true)
    expect(new FormData(gitForm.element).get('local_path')).toBe('/srv/store')
  }
})
