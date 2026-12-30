import type { Component } from 'vue'
import type { MessageKey } from '@/i18n'

export type WidgetSize = { width: number; height: number }
export type Corner = 'top-left' | 'top-right' | 'bottom-left' | 'bottom-right'

type Content = {
  // The host supplies a frame. The original component never needs to know
  // that it is inside a widget, or receive a copy of the whole app state.
  customFrame?: false
  props?: Record<string, unknown> | ((target: string) => Record<string, unknown>)
  openApp?: string | ((target: string) => string)
}
type CustomFrame = {
  // A specialized view owns the frame slots, close guard and navigation.
  customFrame: true
}

export type WidgetDefinition<Id extends string = string> = {
  id: Id
  title: MessageKey
  icon: Component
  component: Component
  // A singleton can change its target (e.g. a directory). A per-target
  // widget always belongs to one record or session for its whole lifetime.
  instances?: 'single' | 'per-target'
  // Session targets cease to exist when closed. Forget their layer, too.
  transientTarget?: boolean
  validateTarget?: (target: string) => boolean
  defaultSize?: { width: number; height?: number }
  minSize?: WidgetSize
  corner?: Corner
  accent?: string
  darkSurface?: boolean
  silent?: boolean
  storagePrefix?: string
} & (Content | CustomFrame)

export function defineWidget<const Id extends string>(definition: WidgetDefinition<Id>) {
  if (!/^[a-z][a-z0-9_-]*$/.test(definition.id)) throw new Error('Invalid widget ID: ' + definition.id)
  return Object.freeze(definition)
}

export function createWidgetRegistry<Id extends string>(definitions: readonly WidgetDefinition<Id>[]) {
  const registry = Object.create(null) as Record<Id, WidgetDefinition>
  for (const definition of definitions) {
    if (registry[definition.id]) throw new Error('Duplicate widget ID: ' + definition.id)
    registry[definition.id] = definition
  }
  return Object.freeze(registry)
}
