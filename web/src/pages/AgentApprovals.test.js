import { afterEach, expect, it, vi } from 'vitest'
import { currentLocale, t } from '@/i18n'
import { apiClient } from '@/api/client'
import { gate, setup } from './pageTestHarness'
import Agents from './AgentsPage.vue'

it('uses scoped ACP choices while retaining Codex session approval', async () => {
  const { s } = await setup(Agents)
  const options = [{ optionId: 'directory', name: 'Remember for this directory', kind: 'allow_always' }]
  const choices = s.approvalChoices({ options })
  expect(choices.map((c) => c.decision)).toEqual(['acp:directory', 'cancel'])
  expect(choices.map((c) => c.variant)).toEqual(['soft', 'soft'])
  expect(s.approvalChoices({}).map((c) => c.variant)).toEqual(['primary', 'soft', 'danger'])
  expect(choices[0].name).toBe(options[0].name)
  expect(s.approvalChoices({}).map((c) => c.decision)).toContain('acceptForSession')
})

const initialLocale = currentLocale.value
afterEach(() => { currentLocale.value = initialLocale })

it.each(['zh-CN', 'zh-TW', 'en-US'])('keeps an unconfirmed approval visible and localizes the decision in %s', async (lang) => {
  const { s } = await setup(Agents)
  currentLocale.value = lang
  s.pendingApprovalsByTask[3] = [{ approval_id: 'req' }]
  const error = vi.spyOn(s.toast, 'error')
  const success = vi.spyOn(s.toast, 'success')
  const pending = gate()
  const post = vi.spyOn(apiClient, 'POST')
    .mockReturnValueOnce(pending.promise)
    .mockRejectedValueOnce(new Error('offline'))
    .mockResolvedValueOnce({ data: { ok: true } })
  const sending = s.respondApproval(3, 'req', 'decline')
  await s.respondApproval(3, 'req', 'accept')
  expect(post).toHaveBeenCalledTimes(1)
  expect(post).toHaveBeenCalledWith('/api/v1/agents/tasks/{id}/approvals/{approvalId}', {
    params: { path: { id: 3, approvalId: 'req' } }, body: { decision: 'decline' },
  })
  pending.resolve({ error: { detail: 'expired' } })
  await sending
  expect(error).toHaveBeenCalledWith(t('agents.approvalFailed') + ' · expired')
  await s.respondApproval(3, 'req', 'decline')
  expect(error).toHaveBeenCalledWith(t('agents.approvalUnknown'))
  expect(s.pendingApprovalsByTask[3]).toHaveLength(1)
  expect(success).not.toHaveBeenCalled()
  await s.respondApproval(3, 'req', 'decline')
  expect(success).toHaveBeenCalledWith(t('agents.declined'))
  expect(s.pendingApprovalsByTask[3]).toHaveLength(0)
  expect(s.runStatusLabel('interrupted')).toBe(t('agents.interrupted'))
  expect(s.runStatusLabel('cancelled')).toBe(t('agents.cancelled'))
})
