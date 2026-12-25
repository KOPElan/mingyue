import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import type { PortalApp } from '@/api/client'
import { usePortalStore } from './portal'

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', component: {} }],
  })
}

describe('portal modal maximization', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('keeps the same window maximized but resets on app changes and close', () => {
    const portal = usePortalStore()
    const router = makeRouter()
    portal.openModalApp('/apps/disks')
    portal.modalMaximized = true
    portal.openModalApp('/workspace/storage')
    expect(portal.modalMaximized).toBe(true)

    portal.launchApp({ url: '/apps/docker' } as PortalApp, router)
    expect(portal.activeModalAppPath).toBe('/apps/docker')
    expect(portal.modalMaximized).toBe(false)
    portal.modalMaximized = true
    portal.openAllApps(router)
    expect(portal.modalMaximized).toBe(false)
    portal.modalMaximized = true
    portal.closeModalApp()
    expect(portal.modalMaximized).toBe(false)
  })

  it.each(['/apps/docker', '/'])('returns from maximized Files over %s without a stale flag', async (path) => {
    const portal = usePortalStore()
    const router = makeRouter()
    await router.push(path)
    const returnTo = { path: '/apps/docker', label: 'Docker', inModal: false }
    portal.openFilesAt({ dir: '/data', returnTo }, router)
    portal.modalMaximized = true
    portal.returnFromFiles(router, true)
    expect(portal.activeModalAppPath).toBeNull()
    expect(portal.modalMaximized).toBe(false)
    expect(portal.filesReturnContext).toBeNull()
    portal.openModalApp('/apps/disks')
    expect(portal.modalMaximized).toBe(false)
  })

  it('preserves the Files return target but does not transfer maximization either way', () => {
    const portal = usePortalStore()
    const router = makeRouter()
    const returnTo = { path: '/apps/docker', label: 'Docker', inModal: true }
    portal.openModalApp(returnTo.path)
    portal.modalMaximized = true
    portal.openFilesAt({ dir: '/data', returnTo }, router)
    expect(portal.modalMaximized).toBe(false)
    portal.modalMaximized = true
    portal.returnFromFiles(router, true)
    expect(portal.activeModalAppPath).toBe(returnTo.path)
    expect(portal.modalMaximized).toBe(false)
  })
})
