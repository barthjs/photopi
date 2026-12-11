import { nextTick, reactive } from 'vue';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { faker } from '@faker-js/faker';

import type { LayoutDetailResponse } from '@/api/types/layout';
import type { KeyValueStore } from '@/lib/browser/keyValueStore';

import { useLayoutEditor } from '@/composables/layout/useLayoutEditor';

const store = vi.hoisted(() => ({
  get: vi.fn<KeyValueStore<Blob>['get']>(async () => null),
  set: vi.fn<KeyValueStore<Blob>['set']>(async () => {}),
  delete: vi.fn<KeyValueStore<Blob>['delete']>(async () => {}),
}));

vi.mock('@/lib/layout/sampleImages', () => ({
  sampleImageStore: store,
}));

const layoutName = faker.lorem.word();

/** Returns a reactive layout with one page and one slot. */
function layout(): LayoutDetailResponse {
  return reactive<LayoutDetailResponse>({
    name: layoutName,
    description: null,
    paper: {
      widthMM: 100,
      heightMM: 150,
      safeMarginMM: 0,
    },
    pages: [
      {
        elements: [
          {
            id: 'a',
            kind: 'slot',
            name: '',
            x: 0.1,
            y: 0.1,
            w: 0.8,
            h: 0.3,
            rotationDeg: 0,
            locked: false,
            slot: {
              photoIndex: 1,
            },
          },
        ],
      },
    ],
    master: {
      elements: [],
    },
  });
}

/** Changes the name of a layout twice in quick succession and lets the changes settle. */
async function typeName(state: LayoutDetailResponse): Promise<void> {
  state.name = `${layoutName} ${faker.lorem.word()}`;
  await nextTick();
  vi.advanceTimersByTime(100);
  state.name = `${state.name}${faker.string.alpha(1)}`;
  await nextTick();
  vi.advanceTimersByTime(400);
}

describe('useLayoutEditor', () => {
  beforeEach(() => {
    localStorage.clear();
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  /** Creates the editor over a layout whose canvas steps through three elements. */
  function setup() {
    const state = layout();
    const editor = useLayoutEditor(
      state,
      () => ['a', 'b', 'c'],
      () => state.name,
    );
    editor.history.reset();
    return {
      state,
      editor,
    };
  }

  describe('selection', () => {
    it('steps through the elements by their IDs', () => {
      const { editor } = setup();
      editor.selection.selectOnly('c');

      editor.selection.selectNext(1);

      expect(editor.selection.active.value).toBe('a');
    });
  });

  describe('history', () => {
    it('reverts typed changes as one step', async () => {
      const { state, editor } = setup();
      await typeName(state);

      editor.history.undo();

      expect(state.name).toBe(layoutName);
      expect(editor.history.canUndo.value).toBe(false);
    });

    it('leaves the commit of a drag to its end', async () => {
      const { state, editor } = setup();
      editor.dragging.value = true;

      state.pages[0]!.elements[0]!.x = 0.2;
      await nextTick();
      vi.advanceTimersByTime(1000);

      expect(editor.history.canUndo.value).toBe(false);
    });
  });

  describe('sampleImage', () => {
    it('keeps the photo of a layout under its name', async () => {
      const { editor } = setup();
      const image = new Blob([faker.string.alphanumeric(8)]);
      const name = faker.lorem.word();

      await editor.sampleImage.set(image, name);

      expect(store.set).toHaveBeenCalledWith(`layout:${name}`, image);
    });

    it('never warns about the aspect ratio, since every slot crops the photo', () => {
      const { editor } = setup();

      editor.sampleImage.onLoad({
        target: {
          naturalWidth: 300,
          naturalHeight: 200,
        },
      } as unknown as Event);

      expect(editor.sampleImage.mismatch.value).toBe(false);
    });
  });

  describe('guides', () => {
    it('keeps the guides of a layout under its name', async () => {
      const { editor } = setup();
      const lines = [
        {
          axis: 'x' as const,
          value: 100,
        },
      ];

      editor.guides.lines.value = lines;
      await nextTick();

      expect(JSON.parse(localStorage.getItem(`layoutEditor.guides.${layoutName}`) ?? '[]')).toEqual(
        lines,
      );
    });
  });

  describe('ratioLock', () => {
    it('captures the ratio when switched on', () => {
      const editor = useLayoutEditor(
        layout(),
        () => [],
        () => null,
      );

      editor.ratioLock.toggle(0.75);

      expect(editor.ratioLock.locked.value).toBe(true);
      expect(editor.ratioLock.ratio.value).toBe(0.75);
    });

    it('keeps the captured ratio when switched off', () => {
      const editor = useLayoutEditor(
        layout(),
        () => [],
        () => null,
      );
      editor.ratioLock.toggle(0.75);

      editor.ratioLock.toggle(3);

      expect(editor.ratioLock.locked.value).toBe(false);
      expect(editor.ratioLock.ratio.value).toBe(0.75);
    });
  });
});
