import { ref } from 'vue';

import type { LayoutDetailResponse } from '@/api/types/layout';
import { useBackgroundImage } from '@/composables/editor/useBackgroundImage';
import { useEditorGuides } from '@/composables/editor/useEditorGuides';
import { useEditorSelection } from '@/composables/editor/useEditorSelection';
import { useEditorVisibility } from '@/composables/editor/useEditorVisibility';
import { useHistory } from '@/composables/editor/useHistory';
import { useRatioLock } from '@/composables/editor/useRatioLock';
import { sampleImageStore } from '@/lib/layout/sampleImages';

/**
 * Holds the editing state of the layout canvas apart from the saved layout,
 * with the selection by the IDs of the elements the canvas steps through.
 */
export function useLayoutEditor(
  state: LayoutDetailResponse,
  elementIds: () => readonly string[],
  savedId: () => string | null,
) {
  const selection = useEditorSelection(elementIds);

  // The elements hidden for a while
  const visibility = useEditorVisibility<string>();

  // Whether elements are dragged, which holds back the automatic history checkpoint until the drag ends
  const dragging = ref(false);

  const history = useHistory(state, {
    paused: () => dragging.value,
  });

  // A sample photo the slots show like the print, cropped from its center to the shape of each slot
  const sampleImage = useBackgroundImage({
    store: sampleImageStore,
    keyPrefix: 'layout',
    storageKey: 'layoutEditor',
  });

  // The lines dragged out of the rulers, which the browser keeps per saved layout
  const guides = useEditorGuides({
    storageKey: 'layoutEditor',
    document: savedId,
  });

  // The ratio lock of the selected element is an editing aid and not saved
  const ratioLock = useRatioLock();

  return {
    selection,
    visibility,
    dragging,
    history,
    sampleImage,
    guides,
    ratioLock,
  };
}
