import { inject, onBeforeUnmount, onMounted, provide, reactive, shallowRef, type InjectionKey, type ShallowRef } from 'vue'

interface Launch {
  failed: boolean
}

const launchKey: InjectionKey<ShallowRef<Launch | undefined>> = Symbol('appLaunch')

export function provideAppLaunch() {
  const active = shallowRef<Launch>()
  provide(launchKey, active)
  return active
}

// Only the initial request participates. Refreshes and subsequent interactions
// keep their local indicators. A late response cannot dismiss another app.
// Return false on a failed HTTP response so an unavailable status is never shown as a locked app.
export function onAppLaunch(load: () => Promise<void | boolean>) {
  const active = inject(launchKey, null)
  if (!active) {
    onMounted(load)
    return
  }
  const launch = reactive({ failed: false })
  active.value = launch
  onBeforeUnmount(() => {
    if (active.value === launch) active.value = undefined
  })
  onMounted(async () => {
    try {
      const result = await load()
      if (result === false) launch.failed = true
      else if (active.value === launch) active.value = undefined
    } catch {
      launch.failed = true
    }
  })
}
