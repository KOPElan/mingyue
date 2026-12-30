import { expect, it } from 'vitest'
import { createWidgetRegistry, defineWidget } from './defineWidget'
import { widgetCatalog } from './portalCards'
import { validTarget, widgetRegistry } from './registry'

it('rejects malformed and duplicate widget IDs, including collisions across catalogs', () => {
  const note = widgetRegistry.note
  expect(() => defineWidget({ ...note, id: '__proto__' })).toThrow(/Invalid widget ID/)
  expect(() => createWidgetRegistry([note, note])).toThrow(/Duplicate widget ID/)
  expect(Object.getPrototypeOf(widgetRegistry)).toBeNull()
})

it('reuses the portal card with only the declared presentation props and rejects arbitrary targets', () => {
  for (const { type, titleKey } of widgetCatalog) {
    expect(widgetRegistry[type]).toMatchObject({ title: titleKey, props: { type, embedded: true } })
    expect(validTarget(type, '')).toBe(true)
    expect(validTarget(type, '/private')).toBe(false)
  }
})

it.each(['anydrop', 'agent_task'] as const)('only accepts plain, positive record IDs for %s', kind => {
  expect(validTarget(kind, '42')).toBe(true)
  for (const value of ['', '0', '01', '1e3', '-1', '1&topic=7', '9007199254740992', '1.0', 1, {}]) {
    expect(validTarget(kind, value)).toBe(false)
  }
})
