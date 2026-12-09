import { useI18n } from 'vue-i18n';
import type { DropdownMenuItem } from '@nuxt/ui';

import {
  ALIGN_EDGES,
  DISTRIBUTE_MIN,
  type AlignEdge,
  type DistributeAxis,
} from '@/lib/editor/align';

const ALIGN_ICONS: Record<AlignEdge, string> = {
  left: 'i-lucide-align-start-vertical',
  centerX: 'i-lucide-align-center-vertical',
  right: 'i-lucide-align-end-vertical',
  top: 'i-lucide-align-start-horizontal',
  centerY: 'i-lucide-align-center-horizontal',
  bottom: 'i-lucide-align-end-horizontal',
};

/**
 * Builds the menu entries that line up the selected items at an edge or a center line, or space them evenly,
 * which the align menu of the toolbar and the context menu of the canvas share.
 */
export function useAlignMenuItems() {
  const { t } = useI18n();

  /** Returns the entries in groups for the number of selected items that can move. */
  function alignMenuItems(
    count: number,
    onAlign: (edge: AlignEdge) => void,
    onDistribute: (axis: DistributeAxis) => void,
  ): DropdownMenuItem[][] {
    const alignItem = (edge: AlignEdge): DropdownMenuItem => ({
      label: t(`editor.align.${edge}`),
      icon: ALIGN_ICONS[edge],
      disabled: count === 0,
      onSelect: () => onAlign(edge),
    });
    return [
      ALIGN_EDGES.slice(0, 3).map(alignItem),
      ALIGN_EDGES.slice(3).map(alignItem),
      [
        {
          label: t('editor.distribute.x'),
          icon: 'i-lucide-align-horizontal-distribute-center',
          disabled: count < DISTRIBUTE_MIN,
          onSelect: () => onDistribute('x'),
        },
        {
          label: t('editor.distribute.y'),
          icon: 'i-lucide-align-vertical-distribute-center',
          disabled: count < DISTRIBUTE_MIN,
          onSelect: () => onDistribute('y'),
        },
      ],
    ];
  }

  return {
    alignMenuItems,
  };
}
