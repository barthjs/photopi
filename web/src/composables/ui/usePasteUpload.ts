import { onBeforeUnmount, onMounted, toValue, type MaybeRefOrGetter, type Ref } from 'vue';

import { pastedFile } from '@/lib/browser/clipboard';
import { isInTopmostLayer } from '@/lib/ui/dialogLayers';

/** An area of the page that takes pasted files. */
type PasteArea = {
  root: Readonly<Ref<HTMLElement | null | undefined>>;
  onFile: (file: File) => void;
  accept: string;
  enabled: MaybeRefOrGetter<boolean>;
};

// Every mounted area, which one listener of the window serves, so the innermost area can take a file first
const areas = new Set<PasteArea>();

/**
 * Takes a file pasted from the clipboard like a file chosen in the file dialog.
 * An area acts while it is enabled and its root shows in the topmost layer, so a section hidden by v-show
 * or below an open dialog takes nothing. A paste of text or of a file that accept rules out stays with the browser.
 * Of several areas that could take a file, the innermost one takes it, and the paste ends there.
 */
export function usePasteUpload(
  root: Readonly<Ref<HTMLElement | null | undefined>>,
  onFile: (file: File) => void,
  accept = '',
  enabled: MaybeRefOrGetter<boolean> = true,
): void {
  const area: PasteArea = {
    root,
    onFile,
    accept,
    enabled,
  };

  // Mounted only, since the page renders on the server without a window
  onMounted(() => {
    if (areas.size === 0) window.addEventListener('paste', onPaste);
    areas.add(area);
  });

  onBeforeUnmount(() => {
    areas.delete(area);
    if (areas.size === 0) window.removeEventListener('paste', onPaste);
  });
}

/** Hands a pasted file to the innermost area that takes it. */
function onPaste(event: ClipboardEvent): void {
  // An editor that takes pasted files itself has handled the paste already
  if (event.defaultPrevented) return;

  const candidates = Array.from(areas).flatMap((area) => {
    const element = activeRoot(area);
    const file = element ? pastedFile(event.clipboardData, area.accept) : undefined;
    return element && file
      ? [
          {
            area,
            element,
            file,
          },
        ]
      : [];
  });
  const innermost = candidates.find(
    (candidate) =>
      !candidates.some((other) => other !== candidate && candidate.element.contains(other.element)),
  );
  if (!innermost) return;

  event.preventDefault();
  innermost.area.onFile(innermost.file);
}

/** Returns the root of an area that takes files right now. */
function activeRoot(area: PasteArea): HTMLElement | undefined {
  const element = area.root.value;
  if (!element || !toValue(area.enabled)) return undefined;
  if (!element.checkVisibility() || !isInTopmostLayer(element)) return undefined;
  return element;
}
