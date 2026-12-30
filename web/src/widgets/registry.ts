import { appWidgets } from './appWidgets'
import { createWidgetRegistry } from './defineWidget'
import { portalWidgets } from './portalWidgets'

export const widgetRegistry = createWidgetRegistry([...appWidgets, ...portalWidgets])
export type WidgetKind = keyof typeof widgetRegistry
export const widgetKinds = Object.keys(widgetRegistry) as WidgetKind[]

export function validTarget(kind: WidgetKind, target: unknown): target is string {
  const definition = widgetRegistry[kind]
  if (!definition || typeof target !== 'string') return false
  return definition.validateTarget ? definition.validateTarget(target) : target === ''
}
