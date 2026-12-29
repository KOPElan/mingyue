import { expect, it } from 'vitest'
import { setup } from './pageTestHarness'
import Store from './StoreSettingsPage.vue'
import Agents from './AgentSettingsPage.vue'

const fields = {
  MyFormField: false, MyModal: false, MyInput: false, MySelect: false, MyTextarea: false,
  MyPathInput: false, PathInput: false, MyChip: false, MyButton: false,
}

function checkFields(form, count, required) {
  const inputs = form.findAll('input:not([type=checkbox]), select, textarea')
  expect(inputs).toHaveLength(count)
  for (const { element } of inputs) {
    expect(element.labels).toHaveLength(1)
    expect(element.labels[0].control).toBe(element)
    expect(element.labels[0].textContent.trim()).toBeTruthy()
    expect(!!element.labels[0].querySelector('.my-field-required')).toBe(element.required)
  }
  expect(inputs.filter(({ element }) => element.required)).toHaveLength(required)
}

it('names the agent settings and profile fields and preserves native validation', async () => {
  const { w, s } = await setup(Agents, fields)
  checkFields(w.get('form'), 6, 0)
  s.openProfileModal()
  await w.vm.$nextTick()
  const form = w.get('[role="dialog"] form')
  checkFields(form, 6, 2)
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
    await form.get('input[required]').setValue('/srv/store')
    expect(form.element.checkValidity()).toBe(true)
    await w.findAll('[role="dialog"] .my-chip')[1].trigger('click')
    const gitForm = w.get('[role="dialog"] form')
    checkFields(gitForm, 4, 2)
    expect(gitForm.element.checkValidity()).toBe(false)
    expect(gitForm.get('label.my-field').element.control.value).toBe('/srv/store')
  }
})
