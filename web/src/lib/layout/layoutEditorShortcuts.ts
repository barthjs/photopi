import type { ShortcutMap } from '@/lib/editor/shortcuts';

/**
 * The keyboard shortcuts of the layout editor beside those every editor offers.
 * Tab steps through the elements while no control has the focus, see useEditorWorkspace.
 */
export const LAYOUT_EDITOR_SHORTCUTS = {
  copy: ['meta', 'c'],
  paste: ['meta', 'v'],
  duplicate: ['meta', 'd'],
  nextElement: ['tab'],
  previousElement: ['shift', 'tab'],
  slotTool: ['m'],
  textTool: ['t'],
  imageTool: ['shift', 'i'],
  copyProperties: ['meta', 'alt', 'c'],
  pasteProperties: ['meta', 'alt', 'v'],
  remove: ['delete'],
  removeAlternative: ['backspace'],
  lock: ['l'],
  documentSetup: ['meta', 'alt', 'p'],
  group: ['meta', 'g'],
  ungroup: ['meta', 'shift', 'g'],
  bringForward: ['pageup'],
  sendBackward: ['pagedown'],
  bringToFront: ['home'],
  sendToBack: ['end'],
} as const satisfies ShortcutMap;

export type LayoutEditorShortcut = keyof typeof LAYOUT_EDITOR_SHORTCUTS;
