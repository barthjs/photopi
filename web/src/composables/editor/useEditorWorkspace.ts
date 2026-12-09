import { ref, type Ref } from 'vue';
import { useEventListener, useFullscreen, useLocalStorage } from '@vueuse/core';

export type EditorWorkspaceOptions = {
  // The prefix of the keys the browser keeps the view options under
  storageKey: string;
  // Runs when the view mode starts
  onEnterViewMode?: () => void;
  // Runs on Escape
  onEscape?: () => void;
  // Runs on Tab while no control has the focus, with 1 for the next and -1 for the previous item
  onTab?: (step: 1 | -1) => void;
  // Reports a running gesture, during which a key must not change the items under the pointer
  busy?: () => boolean;
  // The distance of the main lines of the grid in content units, until the user sets another one
  gridStep: number;
};

/**
 * The tools every editor has: selecting and moving items, moving the canvas with the left button,
 * or zooming in with a click and out with Alt and a click.
 */
export type EditorBaseTool = 'select' | 'hand' | 'zoom';

/** The grid of an editor, which the browser keeps like the view options. */
export type EditorGrid = {
  // The distance of the main lines in content units
  step: Ref<number>;
  // How many parts the minor lines divide a step into, 1 for no minor lines
  subdivisions: Ref<number>;
  // Change the distance and the subdivision, ignoring an emptied field
  setStep: (value: number | null | undefined) => void;
  setSubdivisions: (value: number | null | undefined) => void;
};

/** The display aids of an editor, which the toolbar switches and the browser keeps. */
export type EditorViewOptions = {
  grid: Ref<boolean>;
  guides: Ref<boolean>;
  rulers: Ref<boolean>;
  loupe: Ref<boolean>;
  preview: Ref<boolean>;
  snapping: Ref<boolean>;
};

export type EditorWorkspace = ReturnType<typeof useEditorWorkspace>;

/**
 * Holds the state of an editor page that is not part of the edited data:
 * the view options kept in the browser, the sidebar beside the canvas, the view mode, the fullscreen mode, and the help.
 * It also handles Escape and Tab, which defineShortcuts cannot handle as the editor needs.
 */
export function useEditorWorkspace(options: EditorWorkspaceOptions) {
  // The cards beside the canvas can be hidden to give the canvas the whole width
  const sidebarOpen = storedOption('sidebar', true);

  // The view mode shows the content without editing aids and blocks editing.
  // It leaves the stored view options untouched, so leaving it brings them back.
  const viewMode = ref(false);

  const helpOpen = ref(false);

  // The tool the left button uses on the canvas, the editor adds its own tools that create items
  const tool = ref<string>('select');

  const gridStep = useLocalStorage(`${options.storageKey}.gridStep`, options.gridStep);
  const gridSubdivisions = useLocalStorage(`${options.storageKey}.gridSubdivisions`, 1);
  const grid: EditorGrid = {
    step: gridStep,
    subdivisions: gridSubdivisions,
    setStep: (value) => {
      if (typeof value === 'number' && value > 0) gridStep.value = value;
    },
    setSubdivisions: (value) => {
      if (typeof value === 'number' && value >= 1) gridSubdivisions.value = Math.round(value);
    },
  };

  const view: EditorViewOptions = {
    grid: storedOption('grid', true),
    guides: storedOption('guides', true),
    rulers: storedOption('rulers', true),
    loupe: storedOption('loupe', true),
    preview: storedOption('preview', false),
    snapping: storedOption('snapping', true),
  };

  // The fullscreen mode puts the whole document into fullscreen and the page lays the workspace over itself,
  // so the navigation is hidden. Fullscreen on the workspace element itself would hide everything
  // Nuxt UI renders into the body. Escape and leaving the page end the mode.
  const fullscreen = useFullscreen(undefined, {
    autoExit: true,
  });

  /**
   * Returns a view option the browser keeps,
   * since view options are a matter of taste and not part of the edited data.
   */
  function storedOption(name: string, initial: boolean): Ref<boolean> {
    return useLocalStorage(`${options.storageKey}.${name}`, initial);
  }

  /** Opens the help of the editor. */
  function openHelp(): void {
    helpOpen.value = true;
  }

  /** Enters or leaves the view mode. */
  function toggleViewMode(): void {
    viewMode.value = !viewMode.value;
    if (viewMode.value) options.onEnterViewMode?.();
  }

  /** Wraps an editing action, so it does nothing in the view mode and during a gesture. */
  function whenEditing(action: () => void): () => void {
    return () => {
      if (!viewMode.value && !options.busy?.()) action();
    };
  }

  /** Wraps an action that also works in the view mode, so it does nothing during a gesture. */
  function whenIdle(action: () => void): () => void {
    return () => {
      if (!options.busy?.()) action();
    };
  }

  // Escape is not registered through defineShortcuts, which prevents the default action of every shortcut it handles,
  // and an open dialog only closes on an Escape whose default was not prevented.
  // An Escape inside a menu, a dialog, or a list closes that, so the tool and the selection stay.
  useEventListener(document, 'keydown', (event: KeyboardEvent) => {
    if (event.key !== 'Escape' || insideOverlay(event.target)) return;
    tool.value = 'select';
    options.onEscape?.();
  });

  // Tab moves through the items only while no control has the focus,
  // so the keyboard still moves between the controls of the page as usual.
  useEventListener(document, 'keydown', (event: KeyboardEvent) => {
    if (!options.onTab || event.key !== 'Tab' || viewMode.value) return;
    if (event.ctrlKey || event.metaKey || event.altKey) return;
    if (document.activeElement && document.activeElement !== document.body) return;
    event.preventDefault();
    options.onTab(event.shiftKey ? -1 : 1);
  });

  return {
    sidebarOpen,
    viewMode,
    helpOpen,
    view,
    tool,
    grid,
    fullscreen,
    storedOption,
    toggle,
    openHelp,
    toggleViewMode,
    whenEditing,
    whenIdle,
  };
}

/**
 * Reports whether an event target lies in an open menu, dialog, list of choices, or other floating content,
 * or is the button of one that is open.
 */
function insideOverlay(target: EventTarget | null): boolean {
  return (
    target instanceof Element &&
    target.closest(
      '[role="menu"], [role="dialog"], [role="alertdialog"], [role="listbox"], [data-reka-popper-content-wrapper], [aria-expanded="true"]',
    ) !== null
  );
}

/** Switches a view option on or off. */
function toggle(option: Ref<boolean>): void {
  option.value = !option.value;
}
