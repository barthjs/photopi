import { nextTick } from 'vue';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { faker } from '@faker-js/faker';

import { ApiError } from '@/api/client/errors';
import type {
  LayoutDetailResponse,
  LayoutElementRequest,
  LayoutResponse,
} from '@/api/types/layout';
import { LAYOUT_LIMITS, type LayoutForm } from '@/composables/layout/useLayoutForm';
import { LAYOUT_KINDS, layoutSlots, newTextData } from '@/lib/layout/layoutElements';
import { boxBounds } from '@/lib/editor/boxes';
import { paperSize } from '@/lib/layout/layoutGeometry';
import { layoutFormMocks, mountLayoutForm, resetLayoutFormMocks } from '@/test/layoutForm';

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
    te: () => false,
  }),
}));
vi.mock('@nuxt/ui/composables', async () => {
  const mocks = (await import('@/test/layoutFormMocks')).layoutFormMocks;
  return {
    useToast: () => mocks.toast,
  };
});
vi.mock('@/composables/ui/useConfirm', async () => {
  const mocks = (await import('@/test/layoutFormMocks')).layoutFormMocks;
  return {
    useConfirm: () => ({
      confirm: mocks.confirm,
    }),
  };
});
vi.mock('@/api/repositories/layout', async () => ({
  layoutRepository: (await import('@/test/layoutFormMocks')).layoutFormMocks.layouts,
}));
vi.mock('@/api/repositories/config', async () => ({
  configRepository: (await import('@/test/layoutFormMocks')).layoutFormMocks.config,
}));
vi.mock('@/lib/browser/download', async () => ({
  downloadJSON: (await import('@/test/layoutFormMocks')).layoutFormMocks.download,
}));
vi.mock('@/lib/layout/sampleImages', async () => ({
  sampleImageStore: (await import('@/test/layoutFormMocks')).layoutFormMocks.images,
}));

const { images, layouts, toast, confirm, download, config } = layoutFormMocks;

// Three words, so no name of a single word the tests choose matches it
const layoutName = faker.lorem.words(3);

/** Lets pending promise callbacks run. */
async function flush(): Promise<void> {
  for (let i = 0; i < 5; i++) await Promise.resolve();
}

/** Returns an element of kind with an ID and a box, whose data the caller adds. */
function box(
  id: string,
  kind: LayoutElementRequest['kind'],
  x: number,
  y: number,
  w: number,
  h: number,
) {
  return {
    id,
    kind,
    name: '',
    x,
    y,
    w,
    h,
    rotationDeg: 0,
    locked: false,
  };
}

/**
 * Returns a valid layout with two pages, slots a and b on the first and slot c on the second,
 * and text m on all pages.
 */
function storedLayout(): LayoutDetailResponse {
  return {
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
            ...box('a', 'slot', 0, 0, 0.5, 0.5),
            slot: {
              photoIndex: 1,
            },
          },
          {
            ...box('b', 'slot', 0.5, 0.5, 0.5, 0.5),
            slot: {
              photoIndex: 2,
            },
          },
        ],
      },
      {
        elements: [
          {
            ...box('c', 'slot', 0, 0, 1, 1),
            slot: {
              photoIndex: 3,
            },
          },
        ],
      },
    ],
    master: {
      elements: [
        {
          ...box('m', 'text', 0, 0.9, 1, 0.1),
          text: newTextData(faker.lorem.word()),
        },
      ],
    },
  };
}

/** Returns the layout of storedLayout with as many slots on its first page as a page may hold. */
function fullLayout(): LayoutDetailResponse {
  const layout = storedLayout();
  const max = LAYOUT_KINDS.slot.count!.max!;
  layout.pages[0]!.elements = Array.from({ length: max }, (_, index) => ({
    ...box(`s${index}`, 'slot', 0, 0, 0.1, 0.1),
    slot: {
      photoIndex: index + 1,
    },
  }));
  layout.pages[1]!.elements[0]!.slot!.photoIndex = max + 1;
  return layout;
}

/** Returns the IDs of elements. */
function ids(elements: LayoutElementRequest[]): string[] {
  return elements.map((element) => element.id);
}

/** Returns the photo numbers of the slots of every page, page by page. */
function photoIndices(form: LayoutForm): number[] {
  return layoutSlots(form.state).map((slot) => slot.slot!.photoIndex);
}

/** Returns the summary of the stored layout of storedLayout. */
function storedSummary(): LayoutResponse {
  return {
    name: layoutName,
    description: null,
    paperWidthMM: 100,
    paperHeightMM: 150,
    slots: 3,
    pages: 2,
    inUse: false,
  };
}

/** Returns the names of the fields that fail validation. */
function failedFields(form: LayoutForm): (string | undefined)[] {
  return form.validate(form.state).map((error) => error.name);
}

describe('provideLayoutForm', () => {
  let unmount = () => {};

  beforeEach(() => {
    localStorage.clear();
    resetLayoutFormMocks();
  });
  afterEach(() => unmount());

  /** Creates the layout form inside a mounted component. */
  function mountForm(): LayoutForm {
    const mounted = mountLayoutForm((layoutForm) => layoutForm);
    unmount = mounted.unmount;
    return mounted.layoutForm;
  }

  describe('boxModel', () => {
    it('lets the boxes snap to the visible elements of the level and keep the locked ratio', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.editor.visibility.toggle('b');
      form.editor.ratioLock.lock(2);

      const snapped = form.boxModel.snapElements();

      expect(ids(snapped)).toEqual(['a', 'm']);
      expect(form.boxModel.lockedRatio()).toBe(2);
      expect(form.boxModel.content()).toEqual({
        width: 100,
        height: 150,
      });
    });
  });

  describe('hasEmptyPage', () => {
    it('reports a page without slots', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      form.removeElementsById(['a', 'b']);

      expect(form.hasEmptyPage.value).toBe(true);
    });
  });

  describe('applyLayout', () => {
    it('shows a stored layout without changes and selects nothing', () => {
      const form = mountForm();

      form.applyLayout(storedLayout());

      expect(form.isDirty.value).toBe(false);
      expect(form.isDraft.value).toBe(false);
      expect(form.editor.selection.selected.value.size).toBe(0);
    });

    it('shows the background image kept for the layout', () => {
      const form = mountForm();

      form.applyLayout(storedLayout());

      expect(images.get).toHaveBeenCalledWith(`layout:${layoutName}`);
    });
  });

  describe('openImported', () => {
    it('shows the layout of a file as a new layout', () => {
      const form = mountForm();

      form.openImported(storedLayout());

      expect(form.isDraft.value).toBe(true);
      expect(form.state.name).toBe(layoutName);
    });
  });

  describe('loadEventName', () => {
    it('shows the event name of the configuration in its placeholder', async () => {
      const form = mountForm();
      const eventName = faker.lorem.words(2);
      config.get.mockResolvedValue({
        capture: {
          eventName,
        },
      });

      await form.loadEventName();

      expect(form.placeholders.value[0]?.sample).toBe(eventName);
    });

    it('reports a failure', async () => {
      const form = mountForm();
      config.get.mockRejectedValue(new Error(faker.lorem.sentence()));

      await form.loadEventName();

      expect(toast.add).toHaveBeenCalledOnce();
      expect(form.placeholders.value[0]?.sample).toBe('pages.editor.placeholders.eventName');
    });
  });

  describe('loadLayouts', () => {
    it('stores the stored layouts', async () => {
      const form = mountForm();
      layouts.list.mockResolvedValue([storedSummary()]);

      await form.loadLayouts();

      expect(form.layouts.value.map((layout) => layout.name)).toEqual([layoutName]);
      expect(form.loadingList.value).toBe(false);
    });

    it('reports a failure', async () => {
      const form = mountForm();
      layouts.list.mockRejectedValue(new Error(faker.lorem.sentence()));

      await form.loadLayouts();

      expect(toast.add).toHaveBeenCalledOnce();
    });
  });

  describe('selectLayout', () => {
    it('opens a stored layout as the saved state', async () => {
      const form = mountForm();
      layouts.get.mockResolvedValue(storedLayout());

      await form.selectLayout(layoutName);

      expect(form.savedName.value).toBe(layoutName);
      expect(form.isDirty.value).toBe(false);
      expect(form.openCount.value).toBe(1);
      expect(confirm).not.toHaveBeenCalled();
    });

    it('keeps an opened layout when it is selected again', async () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      await form.selectLayout(layoutName);

      expect(layouts.get).not.toHaveBeenCalled();
    });

    it('opens only the latest selected layout when an earlier answer arrives late', async () => {
      const form = mountForm();
      let resolve: (layout: LayoutDetailResponse) => void = () => {};
      layouts.get.mockReturnValueOnce(
        new Promise((done) => {
          resolve = done;
        }),
      );
      const [firstName = '', secondName = ''] = faker.helpers.uniqueArray(faker.lorem.word, 2);
      layouts.get.mockResolvedValueOnce({
        ...storedLayout(),
        name: secondName,
      });
      const first = form.selectLayout(firstName);
      await form.selectLayout(secondName);

      resolve({
        ...storedLayout(),
        name: firstName,
      });
      await first;

      expect(form.savedName.value).toBe(secondName);
    });

    it('offers the unsaved changes the browser kept for the layout', async () => {
      const form = mountForm();
      const keptName = faker.lorem.word();
      layouts.get.mockResolvedValue(storedLayout());
      localStorage.setItem(
        `layoutEditor.draft.${layoutName}`,
        JSON.stringify({
          ...storedLayout(),
          name: keptName,
        }),
      );

      await form.selectLayout(layoutName);

      expect(form.state.name).toBe(keptName);
      expect(form.isDirty.value).toBe(true);
    });

    it('drops kept changes of an earlier format without asking', async () => {
      const form = mountForm();
      layouts.get.mockResolvedValue(storedLayout());
      localStorage.setItem(
        `layoutEditor.draft.${layoutName}`,
        JSON.stringify({
          name: faker.lorem.word(),
          pages: [
            {
              slots: [],
            },
          ],
        }),
      );

      await form.selectLayout(layoutName);

      expect(form.state.name).toBe(layoutName);
      expect(confirm).not.toHaveBeenCalledWith(
        expect.objectContaining({
          title: 'editor.draft.title',
        }),
      );
    });

    it('shows every hidden element of the last layout again', async () => {
      const form = mountForm();
      form.applyLayout({
        ...storedLayout(),
        name: faker.lorem.word(),
      });
      form.editor.visibility.toggle('a');
      layouts.get.mockResolvedValue(storedLayout());

      await form.selectLayout(layoutName);

      expect(form.editor.visibility.isHidden('a')).toBe(false);
    });

    it('reports a layout that cannot be loaded', async () => {
      const form = mountForm();
      layouts.get.mockRejectedValue(new Error(faker.lorem.sentence()));

      await form.selectLayout(faker.lorem.word());

      expect(toast.add).toHaveBeenCalledOnce();
    });

    it('asks before unsaved changes are dropped', async () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      const changedName = faker.lorem.word();
      form.state.name = changedName;
      confirm.mockResolvedValue(false);

      await form.selectLayout(faker.lorem.word());

      expect(layouts.get).not.toHaveBeenCalled();
      expect(form.state.name).toBe(changedName);
    });
  });

  describe('showFirstLayout', () => {
    it('opens the first stored layout', async () => {
      const form = mountForm();
      layouts.list.mockResolvedValue([storedSummary()]);
      layouts.get.mockResolvedValue(storedLayout());
      await form.loadLayouts();

      await form.showFirstLayout();

      expect(layouts.get).toHaveBeenCalledWith(layoutName);
    });

    it('starts a new layout without stored ones', async () => {
      const form = mountForm();

      await form.showFirstLayout();

      expect(form.isDraft.value).toBe(true);
    });
  });

  describe('newLayout', () => {
    it('opens the dialog for a new layout', () => {
      const form = mountForm();

      form.newLayout();

      expect(form.newLayoutOpen.value).toBe(true);
    });
  });

  describe('createLayout', () => {
    it('starts a new layout with its paper and a grid of slots', async () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      const name = faker.lorem.word();

      const created = await form.createLayout({
        name,
        paper: {
          widthMM: 150,
          heightMM: 100,
          safeMarginMM: 0,
        },
        slots: 4,
      });

      expect(created).toBe(true);
      expect(form.isDraft.value).toBe(true);
      expect(form.state.name).toBe(name);
      expect(form.state.paper.widthMM).toBe(150);
      expect(form.pageElements.value.map((element) => element.slot?.photoIndex)).toEqual([
        1, 2, 3, 4,
      ]);
    });

    it('asks before unsaved changes are dropped', async () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.state.name = faker.lorem.word();
      confirm.mockResolvedValue(false);

      const created = await form.createLayout({
        name: faker.lorem.word(),
        paper: {
          widthMM: 150,
          heightMM: 100,
          safeMarginMM: 0,
        },
        slots: 1,
      });

      expect(created).toBe(false);
      expect(form.isDraft.value).toBe(false);
    });
  });

  describe('importLayout', () => {
    it('opens a layout file as a new layout named after the file without a name', async () => {
      const form = mountForm();
      const fileName = faker.lorem.word();
      const file = new File(
        [
          JSON.stringify({
            ...storedLayout(),
            name: '',
          }),
        ],
        `${fileName}.json`,
      );

      await form.importLayout(file);

      expect(form.isDraft.value).toBe(true);
      expect(form.state.name).toBe(fileName);
    });

    it('asks before an import replaces a stored layout', async () => {
      const form = mountForm();
      layouts.list.mockResolvedValue([storedSummary()]);
      await form.loadLayouts();
      confirm.mockResolvedValue(false);

      await form.importLayout(
        new File([JSON.stringify(storedLayout())], `${faker.lorem.word()}.json`),
      );

      expect(confirm).toHaveBeenCalledOnce();
      expect(form.openCount.value).toBe(0);
    });

    it('rejects a file that is not a layout', async () => {
      const form = mountForm();

      await form.importLayout(
        new File([faker.lorem.sentence()], faker.system.commonFileName('txt')),
      );

      expect(toast.add).toHaveBeenCalledOnce();
    });

    it('ignores a missing file', async () => {
      const form = mountForm();

      await form.importLayout(undefined);

      expect(toast.add).not.toHaveBeenCalled();
    });
  });

  describe('applySaved', () => {
    it('keeps the background image of a new layout under its name', async () => {
      const form = mountForm();
      form.startNewLayout();
      const image = new Blob([faker.string.alphanumeric(8)]);
      await form.setSampleImage(image);

      const name = faker.lorem.word();

      await form.applySaved(
        {
          ...storedLayout(),
          name,
        },
        null,
      );

      expect(images.set).toHaveBeenCalledWith(`layout:${name}`, image);
    });
  });

  describe('setSampleImage', () => {
    it('keeps the image of a stored layout at once', async () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      const image = new Blob([faker.string.alphanumeric(8)]);

      await form.setSampleImage(image);

      expect(images.set).toHaveBeenCalledWith(`layout:${layoutName}`, image);
    });

    it('keeps the image of a new layout until its first save', async () => {
      const form = mountForm();
      form.startNewLayout();

      await form.setSampleImage(new Blob([faker.string.alphanumeric(8)]));

      expect(images.set).not.toHaveBeenCalled();
    });
  });

  describe('downloadLayout', () => {
    it('downloads the layout with its unsaved changes', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      const description = faker.lorem.sentence();
      form.state.description = description;

      form.downloadLayout();

      expect(download).toHaveBeenCalledWith(
        `${layoutName}.json`,
        expect.objectContaining({
          name: layoutName,
          description,
        }),
      );
    });
  });

  describe('saveLayout', () => {
    it('saves the layout and reloads the stored layouts', async () => {
      const form = mountForm();
      form.startNewLayout();
      const name = faker.lorem.word();
      form.state.name = name;
      layouts.save.mockImplementation(async (_name, request) => ({
        ...storedLayout(),
        ...request,
      }));

      await form.saveLayout();
      await flush();

      expect(layouts.save).toHaveBeenCalledWith(
        name,
        expect.objectContaining({
          name,
        }),
      );
      expect(form.savedName.value).toBe(name);
      expect(layouts.list).toHaveBeenCalled();
    });

    it('saves a renamed layout under its new name and deletes it under the old one', async () => {
      const form = mountForm();
      layouts.list.mockResolvedValue([storedSummary()]);
      await form.loadLayouts();
      form.applyLayout(storedLayout());
      const newName = faker.lorem.word();
      form.state.name = newName;
      layouts.save.mockImplementation(async (_name, request) => ({
        ...storedLayout(),
        ...request,
      }));

      await form.saveLayout();
      await flush();

      expect(layouts.save).toHaveBeenCalledWith(newName, expect.anything());
      expect(layouts.delete).toHaveBeenCalledWith(layoutName);
      expect(form.savedName.value).toBe(newName);
    });

    it('rejects a new name another layout has', async () => {
      const form = mountForm();
      const takenName = faker.lorem.word();
      layouts.list.mockResolvedValue([
        storedSummary(),
        {
          ...storedSummary(),
          name: takenName,
        },
      ]);
      await form.loadLayouts();
      form.applyLayout(storedLayout());
      form.state.name = takenName;

      await form.saveLayout();

      expect(layouts.save).not.toHaveBeenCalled();
      expect(toast.add).toHaveBeenCalledWith(
        expect.objectContaining({
          title: 'pages.editor.layoutExists',
        }),
      );
    });

    it('keeps the name of the layout the print settings use', async () => {
      const form = mountForm();
      layouts.list.mockResolvedValue([
        {
          ...storedSummary(),
          inUse: true,
        },
      ]);
      await form.loadLayouts();
      form.applyLayout(storedLayout());
      form.state.name = faker.lorem.word();

      await form.saveLayout();

      expect(layouts.save).not.toHaveBeenCalled();
      expect(toast.add).toHaveBeenCalledWith(
        expect.objectContaining({
          title: 'pages.editor.renameInUse',
        }),
      );
    });
  });

  describe('deleteLayout', () => {
    it('deletes the stored layout after a confirmation and shows the first one', async () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      await form.deleteLayout();
      await flush();

      expect(layouts.delete).toHaveBeenCalledWith(layoutName);
      expect(images.delete).toHaveBeenCalledWith(`layout:${layoutName}`);
      expect(form.isDraft.value).toBe(true);
    });

    it('keeps the layout without a confirmation', async () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      confirm.mockResolvedValue(false);

      await form.deleteLayout();

      expect(layouts.delete).not.toHaveBeenCalled();
    });

    it('reports a layout the print settings use', async () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      layouts.delete.mockRejectedValue(
        new ApiError({
          message: faker.lorem.sentence(),
          status: 409,
          code: 'conflict',
        }),
      );

      await form.deleteLayout();
      await flush();

      expect(toast.add).toHaveBeenCalledWith(
        expect.objectContaining({
          title: 'pages.editor.deleteInUse',
        }),
      );
    });

    it('ignores a new layout', async () => {
      const form = mountForm();
      form.startNewLayout();

      await form.deleteLayout();

      expect(confirm).not.toHaveBeenCalled();
    });
  });

  describe('addSlot', () => {
    it('adds a slot for the next photo on top of the page and selects it', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      form.addSlot();

      const added = form.pageElements.value.at(-1)!;
      expect(added.slot?.photoIndex).toBe(4);
      expect(form.editor.selection.active.value).toBe(added.id);
    });

    it('adds no slot beyond the most a page holds', () => {
      const form = mountForm();
      form.applyLayout(fullLayout());

      form.addSlot();

      expect(form.canAdd('slot')).toBe(false);
      expect(form.pageElements.value).toHaveLength(LAYOUT_KINDS.slot.count!.max!);
    });

    it('fills the drawn bounds or centers the slot on the clicked point', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      form.addSlot({
        bounds: {
          minX: 10,
          maxX: 40,
          minY: 20,
          maxY: 50,
        },
        start: {
          x: 10,
          y: 20,
        },
      });
      form.addSlot({
        bounds: null,
        start: {
          x: 50,
          y: 75,
        },
      });

      const [drawn, clicked] = form.pageElements.value.slice(-2);
      expect(boxBounds(drawn!, paperSize(form.state.paper))).toEqual({
        minX: expect.closeTo(10),
        maxX: expect.closeTo(40),
        minY: expect.closeTo(20),
        maxY: expect.closeTo(50),
      });
      const center = boxBounds(clicked!, paperSize(form.state.paper));
      // The box ends on whole millimeters, so its center lies within half a millimeter of the click
      expect(Math.abs((center.minX + center.maxX) / 2 - 50)).toBeLessThanOrEqual(0.5);
      expect(Math.abs((center.minY + center.maxY) / 2 - 75)).toBeLessThanOrEqual(0.5);
    });
  });

  describe('addText', () => {
    it('adds a text with the event name in the default font on top of the page and selects it', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      const [other, standard] = [faker.lorem.word(), faker.lorem.words(2)];
      form.files.fonts.value = [false, true].map((isDefault, index) => ({
        name: [other, standard][index]!,
        family: faker.lorem.word(),
        style: faker.lorem.word(),
        system: true,
        default: isDefault,
        ascent: 0.9,
        descent: 0.2,
      }));

      form.addText();

      const added = form.pageElements.value.at(-1)!;
      expect(added.text?.template).toBe('{{eventName}}');
      expect(added.text?.font).toBe(standard);
      expect(form.editor.selection.active.value).toBe(added.id);
    });

    it('adds no text to a page that holds the most elements it takes', () => {
      const form = mountForm();
      const layout = storedLayout();
      layout.pages[0]!.elements.push(
        ...Array.from({ length: LAYOUT_LIMITS.elements - 2 }, (_, index) => ({
          ...box(`t${index}`, 'text', 0, 0, 0.1, 0.1),
          text: newTextData(faker.lorem.word()),
        })),
      );
      form.applyLayout(layout);

      form.addText();

      expect(form.canAdd('text')).toBe(false);
      expect(form.pageElements.value).toHaveLength(LAYOUT_LIMITS.elements);
    });
  });

  describe('addImage', () => {
    it('adds an image of an asset in its shape on top of the page and selects it', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      const asset = {
        name: faker.system.fileName(),
        width: 300,
        height: 100,
      };

      form.addImage(asset);

      const added = form.pageElements.value.at(-1)!;
      expect(added.image?.asset).toBe(asset.name);
      const bounds = boxBounds(added, paperSize(form.state.paper));
      expect((bounds.maxX - bounds.minX) / (bounds.maxY - bounds.minY)).toBeCloseTo(3, 0);
      expect(form.editor.selection.active.value).toBe(added.id);
    });
  });

  describe('removeElementsById', () => {
    it('removes the elements and numbers the remaining slots without gaps', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      form.removeElementsById(['a', 'm']);

      expect(ids(form.pageElements.value)).toEqual(['b']);
      expect(form.masterElements.value).toEqual([]);
      expect(photoIndices(form)).toEqual([1, 2]);
      expect(form.editor.selection.selected.value.size).toBe(0);
    });
  });

  describe('removeSelected', () => {
    it('removes the selected elements', async () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.selectLayer('a', false);

      await form.removeSelected();

      expect(ids(form.pageElements.value)).toEqual(['b']);
    });

    it('asks before the last slot of the page is removed', async () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.editor.selection.set(['a', 'b']);
      confirm.mockResolvedValue(false);

      await form.removeSelected();

      expect(ids(form.pageElements.value)).toEqual(['a', 'b']);
    });
  });

  describe('toggleLock', () => {
    it('locks the selected elements and unlocks them once all are locked', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.editor.selection.set(['a', 'b']);

      form.toggleLock();
      expect(form.pageElements.value.slice(0, 2).map((element) => element.locked)).toEqual([
        true,
        true,
      ]);

      form.toggleLock();
      expect(form.pageElements.value.slice(0, 2).map((element) => element.locked)).toEqual([
        false,
        false,
      ]);
    });
  });

  describe('setLocked', () => {
    it('locks a single element', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      form.setLocked('b', true);

      expect(form.locate('b')?.location.element.locked).toBe(true);
    });
  });

  describe('rename', () => {
    it('names an element and removes the name with an empty one', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      const name = faker.lorem.word();

      form.rename('a', ` ${name} `);
      expect(form.locate('a')?.location.element.name).toBe(name);

      form.rename('a', ' ');
      expect(form.locate('a')?.location.element.name).toBe('');
    });
  });

  describe('changePhotoIndex', () => {
    it('swaps the number with the slot that had it', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      form.changePhotoIndex('a', 3);

      expect(photoIndices(form)).toEqual([3, 2, 1]);
    });
  });

  describe('reverseNumbers', () => {
    it('turns the photo numbers of all pages around', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      form.reverseNumbers();

      expect(photoIndices(form)).toEqual([3, 2, 1]);
    });
  });

  describe('selectAllOfKind', () => {
    it('selects every element of the kind of the selection on its level', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.editor.selection.set(['a']);

      form.selectAllOfKind();

      expect([...form.editor.selection.selected.value]).toEqual(['a', 'b']);
    });
  });

  describe('copyProperties', () => {
    it('keeps the data of the selected text for pasting', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.addText();
      form.selectLayer('m', false);
      form.copyProperties();
      form.selectLayer(form.pageElements.value.at(-1)!.id, false);

      form.pasteProperties();

      expect(form.canPasteProperties.value).toBe(true);
      expect(form.pageElements.value.at(-1)!.text).toEqual(form.masterElements.value[0]!.text);
    });

    it('copies nothing from a slot', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.selectLayer('a', false);

      form.copyProperties();

      expect(form.canCopyProperties.value).toBe(false);
      expect(form.canPasteProperties.value).toBe(false);
    });
  });

  describe('pasteProperties', () => {
    it('gives the selected elements of the copied kind its data and keeps their boxes', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      const source = form.masterElements.value[0]!;
      source.text!.color = faker.color.rgb();
      form.selectLayer('m', false);
      form.copyProperties();
      form.addText();
      const target = form.pageElements.value.at(-1)!;
      const place = {
        x: target.x,
        y: target.y,
      };
      form.editor.selection.set([target.id, 'a']);

      form.pasteProperties();

      expect(target.text?.color).toBe(source.text!.color);
      expect(target.text).not.toBe(source.text);
      expect(target).toMatchObject(place);
      expect(form.pageElements.value[0]!.text).toBeUndefined();
    });
  });

  describe('rotateSelection', () => {
    it('turns the single selected text within half a turn each way', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.selectLayer('m', false);

      form.rotateSelection(200);

      expect(form.masterElements.value[0]!.rotationDeg).toBe(180);
      expect(form.movableRotation.value).toBe(180);
    });

    it('turns no slot', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.selectLayer('a', false);

      form.rotateSelection(45);

      expect(form.pageElements.value[0]!.rotationDeg).toBe(0);
      expect(form.movableRotation.value).toBeNull();
    });
  });

  describe('restack', () => {
    it('moves the selected elements within their list', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.selectLayer('a', false);

      form.restack('front');

      expect(ids(form.pageElements.value)).toEqual(['b', 'a']);
    });
  });

  describe('moveLayer', () => {
    it('moves an element before or after another one of its list', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      form.moveLayer('b', 'a', false);
      expect(ids(form.pageElements.value)).toEqual(['b', 'a']);

      form.moveLayer('b', 'a', true);
      expect(ids(form.pageElements.value)).toEqual(['a', 'b']);
    });

    it('leaves elements of different lists alone', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      form.addSlot();
      const added = form.pageElements.value.at(-1)!;
      form.editor.selection.set(['a', 'b']);
      form.groupSelection();

      form.moveLayer('a', added.id, true);

      expect(ids(form.pageElements.value[0]!.group!.children)).toEqual(['a', 'b']);
    });
  });

  describe('groupSelection', () => {
    it('puts the selected elements into a group and selects it', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.editor.selection.set(['a', 'b']);

      form.groupSelection();

      const group = form.pageElements.value[0]!;
      expect(ids(group.group!.children)).toEqual(['a', 'b']);
      expect(form.editor.selection.active.value).toBe(group.id);
    });
  });

  describe('canMoveToMaster', () => {
    it('lets elements of the top level without a slot move between the page and all pages', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.addText();

      expect(form.canMoveToMaster(form.pageElements.value.at(-1)!.id)).toBe(true);
      expect(form.canMoveToMaster('m')).toBe(true);
      expect(form.canMoveToMaster('a')).toBe(false);
    });
  });

  describe('toggleMaster', () => {
    it('moves an element between the page and all pages on top of the other list', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.addText();
      const added = form.pageElements.value.at(-1)!.id;

      form.toggleMaster(added);
      form.toggleMaster('m');

      expect(ids(form.masterElements.value)).toEqual([added]);
      expect(ids(form.pageElements.value)).toEqual(['a', 'b', 'm']);
    });
  });

  describe('ungroupSelection', () => {
    it('puts the children of the selected group in its place and selects them', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.editor.selection.set(['a', 'b']);
      form.groupSelection();

      form.ungroupSelection();

      expect(ids(form.pageElements.value)).toEqual(['a', 'b']);
      expect([...form.editor.selection.selected.value]).toEqual(['a', 'b']);
    });
  });

  describe('pressElement', () => {
    it('selects the outermost group of an element until the group is entered', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.editor.selection.set(['a', 'b']);
      form.groupSelection();
      const group = form.editor.selection.active.value;

      form.clearSelection();
      expect(form.pressElement('a', false)).toBe(group);

      form.enterGroupAt('a');
      expect(form.enteredGroup.value).toBe(group);
      expect(form.pressElement('b', false)).toBe('b');
    });

    it('leaves the entered group for a press outside it', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.addSlot();
      const outside = form.pageElements.value.at(-1)!.id;
      form.editor.selection.set(['a', 'b']);
      form.groupSelection();
      form.enterGroupAt('a');

      const target = form.pressElement(outside, false);

      expect(target).toBe(outside);
      expect(form.enteredGroup.value).toBeNull();
    });
  });

  describe('selectLayer', () => {
    it('selects an element in a group and enters the group', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.editor.selection.set(['a', 'b']);
      form.groupSelection();

      form.selectLayer('b', false);

      expect(form.editor.selection.active.value).toBe('b');
      expect(form.enteredGroup.value).not.toBeNull();
    });
  });

  describe('duplicateInPlace', () => {
    it('adds unlocked copies above the selection with new photo numbers and selects them', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.setLocked('a', true);
      form.selectLayer('a', false);

      form.duplicateInPlace();

      const copy = form.pageElements.value[1]!;
      expect(copy.id).not.toBe('a');
      expect(copy.locked).toBe(false);
      expect(copy.slot?.photoIndex).toBe(4);
      expect([...form.editor.selection.selected.value]).toEqual([copy.id]);
    });
  });

  describe('transformSelection', () => {
    it('moves and scales the selected elements into new bounds', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.editor.selection.set(['a', 'b']);

      form.transformSelection({
        minX: 0,
        maxX: 50,
        minY: 0,
        maxY: 75,
      });

      const [a, b] = form.pageElements.value;
      expect(boxBounds(a!, paperSize(form.state.paper))).toEqual({
        minX: 0,
        maxX: 25,
        minY: 0,
        maxY: 38,
      });
      expect(boxBounds(b!, paperSize(form.state.paper)).maxX).toBeCloseTo(50);
    });

    it('sets the box of a single turned text before its rotation', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.selectLayer('m', false);
      form.rotateSelection(90);

      form.transformSelection({
        minX: 10,
        maxX: 60,
        minY: 20,
        maxY: 40,
      });

      expect(boxBounds(form.masterElements.value[0]!, paperSize(form.state.paper))).toEqual({
        minX: 10,
        maxX: 60,
        minY: 20,
        maxY: 40,
      });
      expect(form.movableBounds.value).toEqual({
        minX: 10,
        maxX: 60,
        minY: 20,
        maxY: 40,
      });
    });
  });

  describe('nudgeElements', () => {
    it('keeps the selected elements on the paper', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.selectLayer('b', false);

      form.nudgeElements(5, 1);

      expect(boxBounds(form.locate('b')!.location.element, paperSize(form.state.paper))).toEqual({
        minX: 50,
        maxX: 100,
        minY: 75,
        maxY: 150,
      });
    });

    it('keeps a locked element in place', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.setLocked('a', true);
      form.selectLayer('a', false);

      form.nudgeElements(5, 5);

      expect(form.locate('a')?.location.element.x).toBe(0);
    });
  });

  describe('alignSelection', () => {
    it('lines up the selected elements at an edge', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.editor.selection.set(['a', 'b']);

      form.alignSelection('left');

      expect(form.locate('b')?.location.element.x).toBe(0);
    });
  });

  describe('distributeSelection', () => {
    it('evens out the gaps between the selected elements', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.addSlot();
      const middle = form.pageElements.value.at(-1)!;
      middle.x = 0.1;
      middle.w = 0.1;
      form.editor.selection.set(['a', 'b', middle.id]);

      form.distributeSelection('x');

      expect(middle.x).toBeCloseTo(0.45);
    });
  });

  describe('copyElements', () => {
    it('keeps the selected elements for pasting', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.selectLayer('a', false);

      form.copyElements();
      form.pasteElements();

      expect(form.pageElements.value).toHaveLength(3);
      expect(form.pageElements.value.at(-1)?.slot?.photoIndex).toBe(4);
    });
  });

  describe('pasteElements', () => {
    it('adds shifted copies with new IDs and shifts the next copies further', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.selectLayer('a', false);
      form.copyElements();

      form.pasteElements();
      form.pasteElements();

      const [first, second] = form.pageElements.value.slice(-2);
      expect(first!.id).not.toBe('a');
      expect(first!.x * 100).toBeCloseTo(5);
      expect(second!.x * 100).toBeCloseTo(10);
      expect([first!.slot?.photoIndex, second!.slot?.photoIndex]).toEqual([4, 5]);
    });

    it('adds no copies beyond the most slots a page holds and tells why', () => {
      const form = mountForm();
      form.applyLayout(fullLayout());
      form.selectLayer('s0', false);
      form.copyElements();

      form.pasteElements();

      expect(form.pageElements.value).toHaveLength(LAYOUT_KINDS.slot.count!.max!);
      expect(toast.add).toHaveBeenCalledWith(
        expect.objectContaining({
          title: 'pages.editor.slotLimit',
        }),
      );
    });

    it('ignores an empty clipboard', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      form.pasteElements();

      expect(form.pageElements.value).toHaveLength(2);
    });
  });

  describe('duplicateElements', () => {
    it('adds shifted copies of the selected elements and selects them', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.selectLayer('a', false);

      form.duplicateElements();

      const copy = form.pageElements.value.at(-1)!;
      expect(copy.id).not.toBe('a');
      expect(form.editor.selection.active.value).toBe(copy.id);
    });
  });

  describe('setActivePage', () => {
    it('shows the other page and clears the selection', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.selectLayer('a', false);

      form.setActivePage(1);

      expect(ids(form.pageElements.value)).toEqual(['c']);
      expect(form.editor.selection.selected.value.size).toBe(0);
    });
  });

  describe('addPage', () => {
    it('adds a page with a slot for the next photo and shows it', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      form.addPage();

      expect(form.activePageIndex.value).toBe(2);
      expect(form.pageElements.value[0]?.slot?.photoIndex).toBe(4);
    });

    it('shows the last page left once undo takes the added page away', async () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.addPage();

      form.editor.history.undo();
      await nextTick();

      expect(form.activePageIndex.value).toBe(1);
      expect(ids(form.pageElements.value)).toEqual(['c']);
    });

    it('adds no page beyond the most a layout holds', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      for (let page = 2; page < LAYOUT_LIMITS.pages; page++) form.addPage();

      form.addPage();

      expect(form.canAddPage.value).toBe(false);
      expect(form.state.pages).toHaveLength(LAYOUT_LIMITS.pages);
    });
  });

  describe('removeActivePage', () => {
    it('removes the shown page and numbers the remaining slots without gaps', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      form.removeActivePage();

      expect(form.state.pages).toHaveLength(1);
      expect(ids(form.pageElements.value)).toEqual(['c']);
      expect(photoIndices(form)).toEqual([1]);
    });

    it('keeps the last page', () => {
      const form = mountForm();
      form.startNewLayout();

      form.removeActivePage();

      expect(form.state.pages).toHaveLength(1);
    });
  });

  describe('validate', () => {
    it('accepts a stored layout', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());

      const failed = failedFields(form);

      expect(failed).toEqual([]);
    });

    it('requires the name', () => {
      const form = mountForm();
      form.startNewLayout();

      const failed = failedFields(form);

      expect(failed).toEqual(['name']);
    });

    it('rejects a name over the maximum length', () => {
      const form = mountForm();
      form.applyLayout(storedLayout());
      form.state.name = 'x'.repeat(LAYOUT_LIMITS.name + 1);

      const failed = failedFields(form);

      expect(failed).toEqual(['name']);
    });
  });
});
