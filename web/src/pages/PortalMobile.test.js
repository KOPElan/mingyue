import { DOMWrapper, flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { t } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import AllAppsPage from './AllAppsPage.vue'
import PortalHomePage from './PortalHomePage.vue'
import { setup } from './pageTestHarness'

const body = new DOMWrapper(document.body)
const controls = {
  AppCategoryFilter: false, MyChipGroup: false, MyChip: false,
  MyMenu: false, MyPopover: false, MyButton: false, teleport: false,
}

beforeEach(() => {
  vi.stubGlobal('matchMedia', () => Object.assign(new EventTarget(), { matches: true }))
  const portal = usePortalStore()
  portal.apps = [
    { id: 1, title: 'Mail', url: '/mail', category: 'Work', is_system: true },
    { id: 2, title: 'Music', url: '/music', category: 'Home', is_system: false },
  ]
})
afterEach(() => vi.unstubAllGlobals())

it('opens quick search and keeps customization, theme and sign out in the compact menu', async () => {
  const portal = usePortalStore()
  const { w } = await setup(PortalHomePage, controls)
  const header = w.get('header')
  await header.get(`button[aria-label="${t('home.quickSearch')}"]`).trigger('click')
  expect(portal.paletteOpen).toBe(true)
  portal.paletteOpen = false
  await header.get('[aria-haspopup="menu"]').trigger('click')
  const items = body.findAll('[role="menuitem"]')
  expect(items.map(item => item.text())).toEqual([
    t('home.customize'), t(portal.resolvedTheme === 'dark' ? 'home.switchLight' : 'home.switchDark'), t('home.logout'),
  ])
  await items[0].trigger('click')
  expect(portal.customizeMode).toBe(true)
  expect(body.find('[role="menu"]').exists()).toBe(false)
})

it.each([
  ['.home-app-tile', PortalHomePage],
  ['.lp-tile', AllAppsPage],
])('filters %s via the mobile menu and preserves the choice on desktop', async (tile, page) => {
  const portal = usePortalStore()
  const { w } = await setup(page, controls)
  const trigger = () => w.get(`button[aria-label^="${t('allApps.categories')}"]`)
  await trigger().trigger('click')
  const menu = body.get(`[role="menu"][aria-label="${t('allApps.categories')}"]`)
  await menu.findAll('[role="menuitem"]').find(item => item.text() === t('cat.homeAutomation')).trigger('click')
  expect(trigger().text()).toBe(t('cat.homeAutomation'))
  expect(body.find('[role="menu"]').exists()).toBe(false)
  expect(w.findAll(tile).map(row => row.text())).toEqual(['Music'])

  portal.isMobile = false
  await flushPromises()
  expect(w.get('.my-chip[aria-pressed="true"]').text()).toBe(t('cat.homeAutomation'))
  portal.apps[1].category = 'Media'
  await flushPromises()
  expect(w.findAll(tile)).toHaveLength(2)
})

it('launches mobile rows normally and keeps selection separate from editing', async () => {
  const portal = usePortalStore()
  const launch = vi.spyOn(portal, 'launchApp').mockImplementation(() => {})
  const { w, s } = await setup(AllAppsPage, controls)
  const music = () => w.findAll('.lp-tile').find(row => row.text().includes('Music'))
  await music().trigger('click')
  expect(launch).toHaveBeenCalledOnce()
  await w.get('.app-toolbar-end [aria-pressed]').trigger('click')
  expect(w.findAll('.lp-tile input[type="checkbox"]')).toHaveLength(1)
  await music().trigger('click')
  expect(music().get('input').element.checked).toBe(true)
  await music().get(`button[aria-label="${t('common.edit')}"]`).trigger('click')
  expect(s.editingApp.id).toBe(2)
  expect(s.selectedIds.has(2)).toBe(true)
  expect(launch).toHaveBeenCalledOnce()
})
