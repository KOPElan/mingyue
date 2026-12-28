import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { confirmAction, promptText } from '@/composables/useAppDialog'
import { t } from '@/i18n'
import AppDialog from './AppDialog.vue'

describe('MingYue dialogs', () => {
  let host: ReturnType<typeof mount>
  const trigger = document.createElement('button')
  const find = (selector: string) => document.body.querySelector<HTMLElement>(selector)!

  beforeEach(() => {
    document.body.append(trigger)
    trigger.focus()
    host = mount(AppDialog)
  })

  afterEach(() => {
    host.unmount()
    trigger.remove()
  })

  it('teleports, focuses cancel, and swallows Escape before the enclosing window', async () => {
    const answer = confirmAction('Delete <file>?')
    await nextTick()
    expect(find('[role="dialog"]').textContent).toContain('Delete <file>?')
    expect(document.activeElement?.textContent).toBe(t('common.cancel'))
    const parent = vi.fn()
    window.addEventListener('keydown', parent)
    document.activeElement!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    window.removeEventListener('keydown', parent)
    expect(parent).not.toHaveBeenCalled()
    expect(await answer).toBe(false)
    await nextTick()
    expect(document.activeElement).toBe(trigger)
    expect(find('.my-modal-backdrop')).toBeNull()
  })

  it('resolves a destructive operation only on explicit confirmation', async () => {
    const answer = confirmAction('Delete?')
    await nextTick()
    find('[data-variant="danger-solid"]').click()
    expect(await answer).toBe(true)
  })

  it('selects the original path, returns edited text, and discards a cancelled prompt', async () => {
    const answer = promptText('Rename', '/old')
    await nextTick()
    const input = find('input') as HTMLInputElement
    expect(document.activeElement).toBe(input)
    expect(input.value).toBe('/old')
    input.value = '/新目录'
    input.dispatchEvent(new Event('input'))
    input.form!.dispatchEvent(new Event('submit', { cancelable: true }))
    expect(await answer).toBe('/新目录')
    const cancelled = promptText('New folder')
    await nextTick()
    find('.my-modal-backdrop').click()
    expect(await cancelled).toBeNull()
  })

  it('cancels superseded requests and resolves outstanding work on navigation', async () => {
    const first = confirmAction('First')
    await nextTick()
    const second = promptText('Second')
    await nextTick()
    expect(await first).toBe(false)
    expect(document.activeElement).toBe(find('input'))
    host.unmount()
    expect(await second).toBeNull()
  })
})
