import { expect, it } from 'vitest'
import { setup } from './pageTestHarness'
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
