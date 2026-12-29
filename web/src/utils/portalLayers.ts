// Fixed widgets are independent of the portal grid. The Dock (40) and dialogs
// stay accessible even when a widget is explicitly pinned above app windows.
export const portalLayers = {
  desktop: 10,
  widget: 20,
  app: 30,
  pinnedWidget: 35,
} as const
