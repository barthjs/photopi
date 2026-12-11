import { reactive, ref } from 'vue';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { useBoxDrag, type BoxDragModel } from '@/composables/editor/useBoxDrag';
import { useEditorSelection } from '@/composables/editor/useEditorSelection';
import { boxBounds, type BoxElement } from '@/lib/editor/boxes';
import { copyElement } from '@/lib/editor/tree';
import { noSnap, type AxisTargets } from '@/lib/editor/snap';
import { pointer } from '@/test/pointer';

type Item = BoxElement & {
  locked: boolean;
  hidden?: boolean;
  turns?: boolean;
  children?: Item[];
};

const childrenOf = (element: Item): Item[] | undefined => element.children;

// The content of the tests, 100 x 100 units
const CONTENT = {
  width: 100,
  height: 100,
};

/** Returns a square item of 20 units whose corner lies at offset on both axes, as fractions of the content. */
function square(id: string, offset: number): Item {
  return {
    id,
    x: offset,
    y: offset,
    w: 0.2,
    h: 0.2,
    locked: false,
  };
}

type SetupOptions = {
  snapping?: boolean;
  // The screen pixels per unit of the content
  scale?: number;
  guides?: AxisTargets;
  // Whether a and b start as the children of a group g
  grouped?: boolean;
};

/**
 * Creates the drag over item a from 10 to 30 units and item b from 50 to 70 units on both axes,
 * with client pixels as units times the scale.
 */
function setup(options: SetupOptions = {}) {
  const [a, b] = [square('a', 0.1), square('b', 0.5)];
  const items = reactive<Item[]>(
    options.grouped
      ? [
          {
            ...square('g', 0),
            children: [a, b],
          },
        ]
      : [a, b],
  );
  const selection = useEditorSelection(() => items.map((item) => item.id));
  const lockedRatio = ref<number | null>(null);
  const commit = vi.fn<() => void>();
  const model: BoxDragModel<Item> = {
    childrenOf,
    content: () => CONTENT,
    minSizeFraction: 0.05,
    snapElements: () => items.filter((item) => !item.hidden),
    movable: () => items.filter((item) => selection.has(item.id) && !item.locked),
    press: (id, additive) => {
      if (additive) selection.toggle(id);
      else if (!selection.has(id)) selection.selectOnly(id);
      return id;
    },
    isSelected: (id) => selection.has(id),
    selectOnly: (id) => selection.selectOnly(id),
    duplicate: () => {
      const copies = items
        .filter((item) => selection.has(item.id))
        .map((item) => copyElement(structuredClone({ ...item }), childrenOf));
      items.push(...copies);
      selection.set(copies.map((copy) => copy.id));
    },
    lockedRatio: () => lockedRatio.value,
    rotatable: (item) => item.turns ?? false,
    dragging: ref(false),
    commit,
  };
  const drag = useBoxDrag(
    {
      snapping: options.snapping ?? false,
      toContent: (clientX, clientY) => ({
        x: clientX / (options.scale ?? 1),
        y: clientY / (options.scale ?? 1),
      }),
      scale: options.scale ?? 1,
      guides: () =>
        options.guides ?? {
          x: [],
          y: [],
        },
    },
    model,
  );
  return {
    items,
    selection,
    lockedRatio,
    commit,
    model,
    drag,
  };
}

/** Moves the pressed pointer to a point. */
function move(to: { x: number; y: number }, init: PointerEventInit = {}): void {
  window.dispatchEvent(
    pointer('pointermove', {
      clientX: to.x,
      clientY: to.y,
      ...init,
    }),
  );
}

/** Releases the pressed pointer. */
function release(): void {
  window.dispatchEvent(pointer('pointerup'));
}

/** Returns the box of an item in units of the content. */
function boundsOf(item: Item) {
  return boxBounds(item, CONTENT);
}

describe('useBoxDrag', () => {
  // A test may end with the pointer still pressed, so the gesture is released before the next one
  afterEach(() => release());

  describe('startMove', () => {
    it('selects the pressed item and starts a move', () => {
      const { selection, drag } = setup();

      drag.startMove(pointer('pointerdown'), 'b');

      expect(drag.mode.value).toBe('move');
      expect([...selection.selected.value]).toEqual(['b']);
    });

    it('moves the item by the distance of the pointer on whole units', () => {
      const { items, drag } = setup();
      drag.startMove(pointer('pointerdown'), 'a');
      move({
        x: 5.4,
        y: 10,
      });

      release();

      expect(boundsOf(items[0]!).minX).toBeCloseTo(15);
      expect(boundsOf(items[0]!).minY).toBeCloseTo(20);
    });

    it('records one history entry for the whole move and marks the gesture meanwhile', () => {
      const { commit, model, drag } = setup();
      drag.startMove(pointer('pointerdown'), 'a');
      move({
        x: 5,
        y: 0,
      });
      const during = model.dragging.value;
      move({
        x: 10,
        y: 0,
      });

      release();

      expect(during).toBe(true);
      expect(model.dragging.value).toBe(false);
      expect(commit).toHaveBeenCalledOnce();
    });

    it('moves the whole selection and skips locked items', () => {
      const { items, selection, drag } = setup();
      items[1]!.locked = true;
      selection.selectAll();

      drag.startMove(pointer('pointerdown'), 'a');
      move({
        x: 10,
        y: 0,
      });
      release();

      expect(boundsOf(items[0]!).minX).toBeCloseTo(20);
      expect(boundsOf(items[1]!).minX).toBeCloseTo(50);
    });

    it('stops the whole selection at the border of the content', () => {
      const { items, selection, drag } = setup();
      selection.selectAll();

      drag.startMove(pointer('pointerdown'), 'a');
      move({
        x: 500,
        y: 0,
      });
      release();

      expect(boundsOf(items[1]!).maxX).toBeCloseTo(100);
      expect(boundsOf(items[0]!).minX).toBeCloseTo(40);
    });

    it('selects one of several selected items alone for a click without a drag', () => {
      const { selection, drag } = setup();
      selection.set(['a', 'b']);
      drag.startMove(pointer('pointerdown'), 'b');

      release();

      expect([...selection.selected.value]).toEqual(['b']);
    });

    it('adds an item to the selection with Ctrl or Cmd', () => {
      const { selection, drag } = setup();
      selection.selectOnly('a');

      drag.startMove(
        pointer('pointerdown', {
          ctrlKey: true,
        }),
        'b',
      );

      expect([...selection.selected.value]).toEqual(['a', 'b']);
    });

    it('aligns the edges of the moved item with the other items and marks the crossing', () => {
      const { items, drag } = setup({
        snapping: true,
      });
      drag.startMove(pointer('pointerdown'), 'a');

      move({
        x: 38,
        y: 42,
      });

      expect(boundsOf(items[0]!).minX).toBeCloseTo(50);
      expect(boundsOf(items[0]!).minY).toBeCloseTo(50);
      expect(drag.feedback.value.point).toEqual({
        x: 50,
        y: 50,
      });
    });

    it('places freely while Ctrl or Cmd is held', () => {
      const { items, drag } = setup({
        snapping: true,
      });
      drag.startMove(pointer('pointerdown'), 'a');

      move(
        {
          x: 38,
          y: 42,
        },
        {
          ctrlKey: true,
        },
      );

      expect(boundsOf(items[0]!).minX).toBeCloseTo(48);
      expect(drag.feedback.value.point).toBeNull();
      expect(drag.feedback.value.lines).toEqual([]);
    });

    it('aligns a moved item with a guide', () => {
      const { items, drag } = setup({
        snapping: true,
        guides: {
          x: [43],
          y: [],
        },
      });
      drag.startMove(pointer('pointerdown'), 'a');

      move({
        x: 32,
        y: 0,
      });

      expect(boundsOf(items[0]!).minX).toBeCloseTo(43);
    });

    it('keeps the move on one axis while Shift is held', () => {
      const { items, drag } = setup();
      drag.startMove(pointer('pointerdown'), 'a');

      move(
        {
          x: 20,
          y: 3,
        },
        {
          shiftKey: true,
        },
      );

      expect(boundsOf(items[0]!).minX).toBeCloseTo(30);
      expect(boundsOf(items[0]!).minY).toBeCloseTo(10);
    });

    it('shows the distances to the neighbors', () => {
      const { drag } = setup();
      drag.startMove(pointer('pointerdown'), 'a');

      move({
        x: 0,
        y: 40,
      });

      expect(drag.feedback.value.gaps).toContainEqual(
        expect.objectContaining({
          axis: 'x',
          from: expect.closeTo(30),
          to: 50,
        }),
      );
    });

    it('moves copies of the items and leaves the originals while Alt is held', () => {
      const { items, selection, drag } = setup();
      drag.startMove(
        pointer('pointerdown', {
          altKey: true,
        }),
        'a',
      );
      move({
        x: 20,
        y: 0,
      });

      release();

      expect(items).toHaveLength(3);
      expect(boundsOf(items[0]!).minX).toBeCloseTo(10);
      expect(boundsOf(items[2]!).minX).toBeCloseTo(30);
      expect([...selection.selected.value]).toEqual([items[2]!.id]);
    });

    it('keeps the snap reach the same on the screen when zoomed', () => {
      const { items, drag } = setup({
        snapping: true,
        scale: 4,
      });
      drag.startMove(pointer('pointerdown'), 'a');

      // Within the snap reach in units of the content, but outside it on the screen
      move({
        x: 37 * 4,
        y: 0,
      });

      expect(boundsOf(items[0]!).minX).toBeCloseTo(47);
    });

    it('clears the snap feedback on release', () => {
      const { drag } = setup({
        snapping: true,
      });
      drag.startMove(pointer('pointerdown'), 'a');
      move({
        x: 38,
        y: 42,
      });

      release();

      expect(drag.feedback.value).toEqual(noSnap());
    });

    it('moves the items of a group together', () => {
      const { items, drag } = setup({
        grouped: true,
      });

      drag.startMove(pointer('pointerdown'), 'g');
      move({
        x: 10,
        y: 0,
      });
      release();

      const [first, second] = items[0]!.children!;
      expect(first!.x).toBeCloseTo(0.2);
      expect(second!.x).toBeCloseTo(0.6);
    });

    it('leaves the item in place for a click whose pointer barely moves', () => {
      const { items, drag } = setup({
        snapping: true,
      });
      items[0]!.x = 0.1234;

      drag.startMove(pointer('pointerdown'), 'a');
      move({
        x: 1,
        y: 1,
      });
      release();

      expect(items[0]!.x).toBe(0.1234);
    });

    it('selects a locked item without moving it', () => {
      const { items, selection, drag } = setup();
      items[1]!.locked = true;

      drag.startMove(pointer('pointerdown'), 'b');

      expect(selection.active.value).toBe('b');
      expect(drag.mode.value).toBeNull();
    });
  });

  describe('startResize', () => {
    it('moves the edges at the dragged corner and keeps the opposite ones', () => {
      const { items, selection, drag } = setup();
      selection.selectOnly('a');
      drag.startResize(pointer('pointerdown'), 'nw');

      move({
        x: -5,
        y: -5,
      });
      release();

      expect(boundsOf(items[0]!)).toMatchObject({
        minX: expect.closeTo(5),
        minY: expect.closeTo(5),
        maxX: expect.closeTo(30),
        maxY: expect.closeTo(30),
      });
      expect(drag.mode.value).toBeNull();
    });

    it('keeps the smallest size', () => {
      const { items, selection, drag } = setup();
      selection.selectOnly('a');
      drag.startResize(pointer('pointerdown'), 'se');

      move({
        x: -50,
        y: -50,
      });
      release();

      expect(boundsOf(items[0]!).maxX - boundsOf(items[0]!).minX).toBeCloseTo(5);
    });

    it('lets the height follow the width while the ratio is locked', () => {
      const { items, selection, lockedRatio, drag } = setup();
      lockedRatio.value = 2;
      selection.selectOnly('a');
      drag.startResize(pointer('pointerdown'), 'se');

      move({
        x: 10,
        y: 0,
      });
      release();

      expect(boundsOf(items[0]!).maxX - boundsOf(items[0]!).minX).toBeCloseTo(30);
      expect(boundsOf(items[0]!).maxY - boundsOf(items[0]!).minY).toBeCloseTo(15);
    });

    it('keeps the ratio of the item while Shift is held', () => {
      const { items, selection, drag } = setup();
      selection.selectOnly('a');
      drag.startResize(pointer('pointerdown'), 'se');

      move(
        {
          x: 10,
          y: 0,
        },
        {
          shiftKey: true,
        },
      );

      expect(boundsOf(items[0]!).maxX - boundsOf(items[0]!).minX).toBeCloseTo(30);
      expect(boundsOf(items[0]!).maxY - boundsOf(items[0]!).minY).toBeCloseTo(30);
    });

    it('resizes from the center while Alt is held', () => {
      const { items, selection, drag } = setup();
      selection.selectOnly('a');
      drag.startResize(pointer('pointerdown'), 'se');

      move(
        {
          x: 5,
          y: 5,
        },
        {
          altKey: true,
        },
      );

      expect(boundsOf(items[0]!)).toMatchObject({
        minX: expect.closeTo(5),
        minY: expect.closeTo(5),
        maxX: expect.closeTo(35),
        maxY: expect.closeTo(35),
      });
    });

    it('aligns a moving edge with the other items', () => {
      const { items, selection, drag } = setup({
        snapping: true,
      });
      selection.selectOnly('a');
      drag.startResize(pointer('pointerdown'), 'se');

      move({
        x: 18,
        y: 0,
      });

      expect(boundsOf(items[0]!).maxX).toBeCloseTo(50);
      expect(drag.feedback.value.lines).toEqual([
        {
          axis: 'x',
          value: 50,
        },
      ]);
    });

    it('aligns a moving edge with a guide', () => {
      const { items, selection, drag } = setup({
        snapping: true,
        guides: {
          x: [40],
          y: [],
        },
      });
      selection.selectOnly('a');
      drag.startResize(pointer('pointerdown'), 'se');

      move({
        x: 8,
        y: 0,
      });

      expect(boundsOf(items[0]!).maxX).toBeCloseTo(40);
    });

    it('snaps to no hidden item', () => {
      const { items, selection, drag } = setup({
        snapping: true,
      });
      items[1]!.hidden = true;
      selection.selectOnly('a');
      drag.startResize(pointer('pointerdown'), 'se');

      move({
        x: 38,
        y: 0,
      });

      expect(boundsOf(items[0]!).maxX).toBeCloseTo(68);
    });

    it('scales the items of a group into the new bounds', () => {
      const { items, selection, drag } = setup({
        grouped: true,
      });
      selection.selectOnly('g');

      drag.startResize(pointer('pointerdown'), 'se');
      move({
        x: -30,
        y: 0,
      });
      release();

      const [first, second] = items[0]!.children!;
      expect(boundsOf(first!)).toMatchObject({
        minX: expect.closeTo(10),
        maxX: expect.closeTo(20),
      });
      expect(boundsOf(second!)).toMatchObject({
        minX: expect.closeTo(30),
        maxX: expect.closeTo(40),
      });
    });

    it('scales several selected items together into the new bounds', () => {
      const { items, selection, drag } = setup();
      selection.selectAll();

      drag.startResize(pointer('pointerdown'), 'se');
      move({
        x: -30,
        y: 0,
      });
      release();

      expect(boundsOf(items[0]!)).toMatchObject({
        minX: expect.closeTo(10),
        maxX: expect.closeTo(20),
      });
      expect(boundsOf(items[1]!)).toMatchObject({
        minX: expect.closeTo(30),
        maxX: expect.closeTo(40),
      });
    });

    it('resizes a turned item along its own axes and keeps its opposite corner in place', () => {
      const { items, selection, drag } = setup();
      items[0]!.rotationDeg = 90;
      selection.selectOnly('a');
      drag.startResize(pointer('pointerdown'), 'se');

      // Turned by 90 degrees, the width of the item runs downwards on the content
      move({
        x: 0,
        y: 10,
      });
      release();

      expect(boundsOf(items[0]!)).toMatchObject({
        minX: expect.closeTo(5),
        minY: expect.closeTo(15),
        maxX: expect.closeTo(35),
        maxY: expect.closeTo(35),
      });
      expect(items[0]!.rotationDeg).toBe(90);
    });

    it('ignores a locked item', () => {
      const { items, selection, drag } = setup();
      items[0]!.locked = true;
      selection.selectOnly('a');

      drag.startResize(pointer('pointerdown'), 'se');

      expect(drag.mode.value).toBeNull();
    });
  });

  describe('startRotate', () => {
    it('turns the item around its center towards the pointer in whole degrees', () => {
      const { items, selection, commit, drag } = setup();
      items[0]!.turns = true;
      selection.selectOnly('a');
      drag.startRotate(pointer('pointerdown'));

      move({
        x: 40,
        y: 27,
      });
      release();

      expect(items[0]!.rotationDeg).toBe(109);
      expect(boundsOf(items[0]!)).toMatchObject({
        minX: expect.closeTo(10),
        maxX: expect.closeTo(30),
      });
      expect(commit).toHaveBeenCalledOnce();
    });

    it('turns in steps of 15 degrees while Shift is held', () => {
      const { items, selection, drag } = setup();
      items[0]!.turns = true;
      selection.selectOnly('a');
      drag.startRotate(pointer('pointerdown'));

      move(
        {
          x: 40,
          y: 27,
        },
        {
          shiftKey: true,
        },
      );

      expect(items[0]!.rotationDeg).toBe(105);
    });

    it('ignores an item that does not turn', () => {
      const { selection, drag } = setup();
      selection.selectOnly('a');

      drag.startRotate(pointer('pointerdown'));

      expect(drag.mode.value).toBeNull();
    });
  });
});
