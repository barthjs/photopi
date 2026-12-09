/** Names the keys of each shortcut, as the keys a tooltip or the help shows. */
export type ShortcutMap = Record<string, readonly string[]>;

/**
 * The keyboard shortcuts every editor offers, the tools and the zoom as in Affinity,
 * leaving the digits and arrow keys to its items.
 */
export const EDITOR_SHORTCUTS = {
  undo: ['meta', 'z'],
  redo: ['meta', 'y'],
  redoAlternative: ['meta', 'shift', 'z'],
  save: ['meta', 's'],
  selectAll: ['meta', 'a'],
  selectTool: ['v'],
  handTool: ['h'],
  zoomTool: ['z'],
  zoomIn: ['meta', '+'],
  zoomInAlternative: ['meta', '='],
  zoomOut: ['meta', '-'],
  resetZoom: ['meta', '0'],
  actualSize: ['meta', '1'],
  zoomToSelection: ['shift', 'z'],
  grid: ['g'],
  guides: ['shift', 'g'],
  rulers: ['r'],
  loupe: ['o'],
  preview: ['p'],
  snapping: ['shift', 'm'],
  image: ['i'],
  viewMode: ['w'],
  sidebar: ['s'],
  fullscreen: ['f'],
  help: ['?'],
} as const satisfies ShortcutMap;

export type EditorShortcut = keyof typeof EDITOR_SHORTCUTS;

/**
 * Returns the keys of a shortcut as a new array,
 * the form a UTooltip and the keyLabels of useShortcutLabels take.
 */
export function shortcutKeys(keys: readonly string[]): string[] {
  return [...keys];
}
