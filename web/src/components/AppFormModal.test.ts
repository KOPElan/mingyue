import { enableAutoUnmount, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, describe, expect, it } from 'vitest'
import { nextTick } from 'vue'
import { t } from '@/i18n'
import AppFormModal from './AppFormModal.vue'

enableAutoUnmount(afterEach)

function showForm() {
  return mount(AppFormModal, {
    props: { open: true, editingApp: null },
    global: { plugins: [createPinia()], stubs: { IconPicker: true } },
  })
}

describe('application editor', () => {
  it('keeps native validation and IME input when the save button is outside the scrolling form', async () => {
    const editor = showForm()
    const dialog = document.querySelector<HTMLElement>('[role="dialog"]')!
    const title = dialog.querySelector<HTMLInputElement>('input[required]')!
    const save = dialog.querySelector<HTMLButtonElement>('button[type="submit"]')!
    expect(document.activeElement).toBe(title)
    expect(title.labels?.[0]?.textContent).toContain(t('appForm.name'))
    expect(title.labels?.[0]?.textContent?.match(/\*/g)).toHaveLength(1)
    expect(save.form).toBe(title.form)
    expect(save.closest('.my-modal-body')).toBeNull()
    save.click()
    expect(editor.emitted('save')).toBeUndefined()
    await nextTick()
    expect(title.getAttribute('aria-invalid')).toBe('true')
    expect(dialog.querySelector('.my-field-error')?.textContent).toBeTruthy()
    title.dispatchEvent(new Event('compositionstart'))
    title.value = '明月'
    title.dispatchEvent(new Event('compositionend'))
    await nextTick()
    save.click()
    expect(editor.emitted('save')).toEqual([[expect.objectContaining({ title: '明月', open_mode: 'new_tab' })]])
  })

  it('keeps the dialog open when a picker consumes Escape, then closes on the next Escape', () => {
    const editor = showForm()
    const input = document.querySelector<HTMLInputElement>('[role="dialog"] input')!
    input.addEventListener('keydown', (event) => event.preventDefault(), { once: true })
    const escape = () => input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    escape()
    expect(editor.emitted('close')).toBeUndefined()
    escape()
    expect(editor.emitted('close')).toHaveLength(1)
  })
})
