import { nextTick, shallowRef } from 'vue'
import {
  isNavigationFailure, loadRouteLocation, NavigationFailureType,
  type NavigationGuard, type RouteLocationNormalized, type Router,
} from 'vue-router'

// Start before authentication and lazy imports. Keep the same indicator until
// the destination has mounted and can register its first data request.
export function trackNavigation(router: Router, authorize?: NavigationGuard) {
  const pending = shallowRef<RouteLocationNormalized>()
  const failed = shallowRef<RouteLocationNormalized>()
  router.beforeEach((to, from) => {
    failed.value = undefined
    pending.value = !from.matched.length || to.path !== from.path ? to : undefined
  })
  if (authorize) router.beforeEach(authorize)
  // Resolve lazy chunks only after access checks. An interrupted download
  // aborts the navigation cleanly, leaving the previous screen available.
  router.beforeEach(async to => {
    if (pending.value !== to || !to.matched.length) return
    try {
      await loadRouteLocation(to)
    } catch {
      if (pending.value === to) failed.value = to
      return false
    }
  })
  router.afterEach((to, _from, failure) => {
    if (isNavigationFailure(failure, NavigationFailureType.duplicated)) {
      pending.value = undefined
      failed.value = undefined
      return
    }
    void nextTick(() => {
      if (pending.value === to) pending.value = undefined
    })
  })
  router.onError((_error, to) => {
    if (pending.value !== to) return
    pending.value = undefined
    failed.value = to
  })
  return { pending, failed }
}
