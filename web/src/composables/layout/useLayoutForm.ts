import {
  computed,
  inject,
  provide,
  reactive,
  ref,
  toRaw,
  toValue,
  watch,
  type InjectionKey,
  type MaybeRefOrGetter,
} from 'vue';
import { useI18n } from 'vue-i18n';
import { useToast } from '@nuxt/ui/composables';

import { ApiError } from '@/api/client/errors';
import { layoutRepository } from '@/api/repositories/layout';
import type {
  LayoutDetailResponse,
  LayoutElementKind,
  LayoutElementRequest,
  LayoutPaperRequest,
  LayoutResponse,
  LayoutSaveRequest,
} from '@/api/types/layout';
import type { BoxDragModel } from '@/composables/editor/useBoxDrag';
import { useApiError } from '@/composables/form/useApiError';
import { useConfirm } from '@/composables/ui/useConfirm';
import { useDeleteConfirm } from '@/composables/ui/useDeleteConfirm';
import { useDraftRecovery } from '@/composables/editor/useDraftRecovery';
import { useDiscardGuard } from '@/composables/form/useDiscardConfirm';
import { useDirtyForm } from '@/composables/form/useDirtyForm';
import { useFormValidation, type FormErrorTarget } from '@/composables/form/useFormValidation';
import { useLayoutEditor } from '@/composables/layout/useLayoutEditor';
import { useMutation } from '@/composables/form/useMutation';
import {
  alignOffsets,
  alignReference,
  distributeOffsets,
  type AlignEdge,
  type DistributeAxis,
} from '@/lib/editor/align';
import {
  copyElement,
  elementWithDescendants,
  groupElements,
  locateElement,
  removeElements,
  restackElements,
  ungroupElement,
  walkElements,
  type ElementLocation,
  type StackStep,
} from '@/lib/editor/tree';
import {
  clamp,
  clampOffset,
  sizeBounds,
  unionBounds,
  type Bounds,
  type Point,
} from '@/lib/editor/geometry';
import {
  boxElements,
  boxesBounds,
  elementBounds,
  fitElement,
  moveElement,
  roundBox,
} from '@/lib/editor/boxes';
import { canAddElement } from '@/lib/editor/kinds';
import { reverseNumbers as reverseSequence } from '@/lib/editor/sequence';
import { downloadJSON } from '@/lib/browser/download';
import { parseLayout } from '@/lib/layout/layoutFile';
import {
  gridSlots,
  LAYOUT_KINDS,
  layoutChildren,
  layoutSlots,
  newGroupElement,
  newSlotElement,
  nextPhotoIndex,
  PHOTO_SEQUENCE,
  renumberSlots,
  setPhotoIndex,
} from '@/lib/layout/layoutElements';
import { paperSize } from '@/lib/layout/layoutGeometry';
import type { FormRules } from '@/lib/form/validation';

/** The maximum lengths the server accepts for the text fields of a layout. */
export const LAYOUT_LIMITS = {
  name: 60,
  description: 1000,
  elementName: 60,
  pages: 10,
} as const;

/** The smallest width or height of an element, as a fraction of the page. */
export const MIN_SIZE_FRACTION = 0.05;

/**
 * The range of a paper dimension in whole millimeters, the unit the editor works in.
 * The server caps it at 500 mm, since a larger page would need a canvas too big for a low-power device.
 */
export const PAPER_MIN_MM = 1;
export const PAPER_MAX_MM = 500;

/** How far pasted and duplicated elements lie from their originals, so they do not cover them. */
const PASTE_OFFSET_MM = 5;

export type LayoutForm = ReturnType<typeof createLayoutForm>;

const layoutFormKey: InjectionKey<LayoutForm> = Symbol('layoutForm');

/** Creates the layout form for a page and makes it available to its components. */
export function provideLayoutForm(
  form: MaybeRefOrGetter<FormErrorTarget | null | undefined>,
): LayoutForm {
  const layoutForm = createLayoutForm(form);
  provide(layoutFormKey, layoutForm);
  return layoutForm;
}

/** Returns the layout form provided by the layout page. */
export function useLayoutForm(): LayoutForm {
  const layoutForm = inject(layoutFormKey);
  if (!layoutForm) {
    throw new Error('useLayoutForm must be used below provideLayoutForm');
  }
  return layoutForm;
}

/** What the dialog for a new layout asks for. */
export type NewLayoutInput = {
  name: string;
  paper: LayoutPaperRequest;
  // The number of slots of the first page
  slots: number;
};

/** Where a tool places a new element: the bounds drawn in millimeters, or null and the clicked point for a click. */
export type ElementPlacement = {
  bounds: Bounds | null;
  start: Point;
};

/**
 * Holds the edited layout, its active page, the editing state of the canvas,
 * and the operations on elements and stored layouts.
 */
function createLayoutForm(form: MaybeRefOrGetter<FormErrorTarget | null | undefined>) {
  const { t } = useI18n();
  const { messageFor } = useApiError();
  const { confirm } = useConfirm();
  const { confirmDelete } = useDeleteConfirm();
  const toast = useToast();

  const state = reactive<LayoutDetailResponse>(emptyLayout());
  const dirtyForm = useDirtyForm(state);
  // The empty layout before the first one opens holds no change, so opening one does not ask to discard it
  dirtyForm.capture();
  const { confirmDiscard } = useDiscardGuard(dirtyForm.isDirty);

  const layouts = ref<LayoutResponse[]>([]);
  const loadingList = ref(false);
  // The name the edited layout is saved under, or null for a new, unsaved layout
  const savedName = ref<string | null>(null);
  const isDraft = computed(() => savedName.value === null);
  const activePageIndex = ref(0);
  // Counts every opened layout, also consecutive new ones,
  // so views can reset their editing aids whenever another layout opens.
  const openCount = ref(0);
  // Numbers the opened layouts and the requests for stored ones,
  // so a stored layout that arrives after another one was selected or opened does not replace it.
  let latestOpen = 0;

  // The unsaved changes of a stored layout survive a reload in the browser, opening it again offers them
  const recovery = useDraftRecovery({
    storageKey: 'layoutEditor',
    document: () => savedName.value,
    state,
    dirty: dirtyForm.isDirty,
    confirm: async () =>
      confirm({
        title: t('editor.draft.title'),
        description: t('editor.draft.description'),
        confirmLabel: t('editor.draft.restore'),
        cancelLabel: t('editor.draft.discard'),
        icon: 'i-lucide-history',
      }),
    accepts: isLayoutDraft,
  });

  // The size of the paper in millimeters, the units the canvas, the boxes, and the fields work in
  const content = computed(() => paperSize(state.paper));

  // The elements of the active page, which a run fills
  const pageElements = computed<LayoutElementRequest[]>(
    () => state.pages[activePageIndex.value]?.elements ?? [],
  );

  // The number of slots of the active page, also those in groups, which the maximum of the kind counts
  const pageSlotCount = computed(() => {
    let count = 0;
    walkElements(pageElements.value, layoutChildren, (element) => {
      if (element.slot) count++;
    });
    return count;
  });
  const canAddSlot = computed(() => canAddElement(LAYOUT_KINDS.slot, pageSlotCount.value));
  const canAddPage = computed(() => state.pages.length < LAYOUT_LIMITS.pages);

  // The group whose elements a click on the canvas selects, entered by a double click, or null for the top level
  const enteredGroup = ref<string | null>(null);

  // The elements the selection and Tab step through, the children of the entered group or the top level
  const levelElements = computed<LayoutElementRequest[]>(() => {
    if (enteredGroup.value !== null) {
      const group = locate(enteredGroup.value);
      if (group?.location.element.group) return group.location.element.group.children;
    }
    return pageElements.value;
  });

  const editor = useLayoutEditor(
    state,
    () => levelElements.value.map((element) => element.id),
    () => savedName.value,
  );
  const { selection } = editor;

  // The selected elements in stacking order
  const selectedElements = computed<LayoutElementRequest[]>(() =>
    levelElements.value.filter((element) => selection.has(element.id)),
  );

  // The kind all selected elements share, whose fields the properties panel edits together, or null
  const selectedKind = computed<LayoutElementKind | null>(() => {
    const kinds = new Set(selectedElements.value.map((element) => element.kind));
    return kinds.size === 1 ? [...kinds][0]! : null;
  });

  // The details of the properties panel only apply to a single selected element
  const selectedElement = computed<LayoutElementRequest | undefined>(() =>
    selection.active.value !== null ? locate(selection.active.value)?.location.element : undefined,
  );

  // The selected elements that can move, since a locked element or one in a locked group keeps its place
  const movableElements = computed<LayoutElementRequest[]>(() =>
    selectedElements.value.filter((element) => !isLocked(element.id)),
  );

  // The bounds of the selected elements in millimeters, which zooming to the selection fills the canvas with
  const selectionBounds = computed<Bounds | null>(() =>
    unionBounds(
      selectedElements.value.map((element) =>
        elementBounds(element, layoutChildren, content.value),
      ),
    ),
  );

  // The bounds of the selected elements that can move, which the transform fields show
  const movableBounds = computed<Bounds | null>(() =>
    unionBounds(
      movableElements.value.map((element) => elementBounds(element, layoutChildren, content.value)),
    ),
  );

  // The elements copied last, kept for pasting into any page or layout
  const clipboard = ref<LayoutElementRequest[]>([]);

  // Whether the dialog with the name, the paper, and the safe margin of the layout is open
  const documentSetupOpen = ref(false);

  // The server rejects a page without a slot, which the field rules cannot express
  const hasEmptyPage = computed(() =>
    state.pages.some(
      (page) =>
        !layoutSlots({
          pages: [page],
        }).length,
    ),
  );

  /** Starts a freshly shown layout with a clean editing state. */
  function startEditing(): void {
    latestOpen++;
    openCount.value++;
    toValue(form)?.clear();
    activePageIndex.value = 0;
    enteredGroup.value = null;
    selection.clear();
    editor.visibility.showAll();
    dirtyForm.capture();
    editor.history.reset();
  }

  /** Shows a stored layout with the sample photo kept for it. */
  function applyLayout(layout: LayoutDetailResponse): void {
    Object.assign(state, structuredClone(layout));
    savedName.value = layout.name;
    startEditing();
    void editor.sampleImage.show(layout.name);
  }

  /** Shows a layout from a file as a new layout, which replaces a stored one with the same name on save. */
  function openImported(layout: LayoutDetailResponse): void {
    Object.assign(state, structuredClone(layout));
    savedName.value = null;
    startEditing();
  }

  /** Shows an empty layout to create, or one with a name, a paper, and a grid of slots. */
  function startNewLayout(input?: NewLayoutInput): void {
    Object.assign(state, emptyLayout());
    if (input) {
      state.name = input.name;
      state.paper = {
        ...input.paper,
      };
      state.pages = [
        {
          elements: gridSlots(input.slots, input.paper),
        },
      ];
    }
    savedName.value = null;
    startEditing();
  }

  /** Reads the stored layouts. */
  async function loadLayouts(): Promise<void> {
    loadingList.value = true;
    try {
      layouts.value = await layoutRepository.list();
    } catch (err) {
      toast.add({
        title: messageFor(err),
        icon: 'i-lucide-circle-alert',
        color: 'error',
      });
    } finally {
      loadingList.value = false;
    }
  }

  /**
   * Opens a stored layout after asking to discard unsaved changes.
   * Only the latest selection is opened, the answer for an earlier one is dropped.
   */
  async function selectLayout(name: string): Promise<void> {
    if (name === savedName.value) return;
    if (!(await confirmDiscard())) return;
    await openStored(name);
  }

  /** Opens a stored layout without asking, unless another one opened meanwhile. */
  async function openStored(name: string): Promise<void> {
    const request = ++latestOpen;
    try {
      const stored = await layoutRepository.get(name);
      if (request !== latestOpen) return;
      applyLayout(stored);
      await recovery.offer();
    } catch (err) {
      if (request !== latestOpen) return;
      toast.add({
        title: messageFor(err),
        icon: 'i-lucide-circle-alert',
        color: 'error',
      });
    }
  }

  /** Opens the first stored layout, or a new one if none is stored. */
  async function showFirstLayout(): Promise<void> {
    const first = layouts.value[0];
    if (first) {
      await openStored(first.name);
      return;
    }
    startNewLayout();
  }

  // Whether the dialog that asks for the name, the paper, and the slots of a new layout is open
  const newLayoutOpen = ref(false);

  /** Opens the dialog for a new layout. */
  function newLayout(): void {
    newLayoutOpen.value = true;
  }

  /** Starts a new layout from the dialog after asking to discard unsaved changes, and reports whether it did. */
  async function createLayout(input: NewLayoutInput): Promise<boolean> {
    if (!(await confirmDiscard())) return false;
    startNewLayout(input);
    return true;
  }

  /**
   * Opens a layout file as a new layout, named after the file if it holds no name.
   * A stored layout with the same name is replaced on save, so the import asks first.
   */
  async function importLayout(file: File | null | undefined): Promise<void> {
    if (!file) return;

    const imported = parseLayout(await file.text());
    if (!imported) {
      toast.add({
        title: t('pages.editor.importError', {
          name: file.name,
        }),
        icon: 'i-lucide-circle-alert',
        color: 'error',
      });
      return;
    }

    const name = imported.name.trim() || file.name.replace(/\.json$/i, '');

    if (layouts.value.some((stored) => stored.name === name)) {
      const replace = await confirm({
        title: t('pages.editor.importReplaceTitle'),
        description: t('pages.editor.importReplaceDescription', {
          name,
        }),
        confirmLabel: t('pages.editor.importReplace'),
        color: 'error',
        icon: 'i-lucide-file-up',
      });
      if (!replace) return;
    }

    if (!(await confirmDiscard())) return;
    openImported({
      ...imported,
      name,
    });
  }

  /**
   * Shows the layout the server stored and tracks changes from it.
   * A new or renamed layout takes the sample photo and the guides along from its previous name.
   */
  async function applySaved(layout: LayoutDetailResponse, previous: string | null): Promise<void> {
    Object.assign(state, layout);
    savedName.value = layout.name;
    dirtyForm.capture();
    await editor.sampleImage.persist(layout.name, previous);
    editor.guides.persist(layout.name, previous);
  }

  /**
   * Shows a sample photo in the slots, or removes it with null, kept in the browser at once for a stored layout
   * and on the first save for a new one.
   */
  async function setSampleImage(image: Blob | null): Promise<void> {
    await editor.sampleImage.set(image, savedName.value);
  }

  /** Builds the request that saves the edited layout. */
  function saveRequest(): LayoutSaveRequest {
    return {
      name: state.name,
      description: state.description,
      paper: state.paper,
      pages: state.pages,
    };
  }

  /**
   * Saves the layout as shown in the editor, including unsaved changes,
   * as a file that openImported reads back.
   */
  function downloadLayout(): void {
    downloadJSON(`${state.name || 'layout'}.json`, saveRequest());
  }

  const { mutate: persistLayout, pending: saving } = useMutation(
    async () => layoutRepository.save(state.name, saveRequest()),
    {
      form,
      values: state,
      success: () => t('pages.editor.saveSuccess'),
      onSuccess: async (saved) => {
        const previous = savedName.value;
        await applySaved(saved, previous);
        // A renamed layout leaves nothing under its old name
        if (previous !== null && previous !== saved.name) {
          recovery.discard(previous);
          await layoutRepository.delete(previous);
        }
        await loadLayouts();
      },
    },
  );

  /**
   * Stores the shown layout, a renamed one in place of the stored one,
   * unless the name is taken or the print settings use the stored one.
   */
  async function saveLayout(): Promise<void> {
    const previous = savedName.value;
    if (previous === null || previous === state.name) {
      await persistLayout();
      return;
    }

    if (layouts.value.some((stored) => stored.name === state.name)) {
      toast.add({
        title: t('pages.editor.layoutExists'),
        icon: 'i-lucide-circle-alert',
        color: 'error',
      });
      return;
    }
    if (layouts.value.some((stored) => stored.name === previous && stored.inUse)) {
      toast.add({
        title: t('pages.editor.renameInUse'),
        icon: 'i-lucide-circle-alert',
        color: 'error',
      });
      return;
    }
    await persistLayout();
  }

  const { mutate: removeLayout, pending: deleting } = useMutation(
    async (id: string) => layoutRepository.delete(id),
    {
      confirm: async () =>
        confirmDelete({
          title: t('pages.editor.deleteConfirmTitle'),
          description: t('pages.editor.deleteConfirmText'),
        }),
      // The server keeps the layout the print settings use
      onError: (err) => {
        if (!(err instanceof ApiError) || err.status !== 409) return false;
        toast.add({
          title: t('pages.editor.deleteInUse'),
          icon: 'i-lucide-circle-alert',
          color: 'error',
        });
        return true;
      },
      onSuccess: async (_result, name) => {
        await editor.sampleImage.remove(name);
        editor.guides.remove(name);
        recovery.discard(name);
        await loadLayouts();
        await showFirstLayout();
      },
    },
  );

  /** Deletes the shown layout after a confirmation. */
  async function deleteLayout(): Promise<void> {
    const name = savedName.value;
    if (!name) return;

    await removeLayout(name);
  }

  /** Returns where the element with the given ID sits on the active page, or null. */
  function locate(id: string): { location: ElementLocation<LayoutElementRequest> } | null {
    const onPage = locateElement(pageElements.value, id, layoutChildren);
    return onPage
      ? {
          location: onPage,
        }
      : null;
  }

  /** Reports whether an element keeps its place, since it or one of its groups is locked. */
  function isLocked(id: string): boolean {
    const found = locate(id);
    if (!found) return false;
    return found.location.element.locked || found.location.ancestors.some((group) => group.locked);
  }

  /** Reports whether an element is hidden, also through one of its groups. */
  function isHidden(id: string): boolean {
    const found = locate(id);
    if (!found) return false;
    return [...found.location.ancestors, found.location.element].some((element) =>
      editor.visibility.isHidden(element.id),
    );
  }

  /**
   * Adds an element on top of the active page and selects it alone. With a placement, its box fills the drawn bounds,
   * or keeps its size centered on the clicked point, and stays on the paper.
   */
  function addElement(element: LayoutElementRequest, placement?: ElementPlacement): void {
    if (placement) placeBox(element, placement);
    state.pages[activePageIndex.value]?.elements.push(element);
    enteredGroup.value = null;
    selection.selectOnly(element.id);
    editor.history.commit();
  }

  /** Moves the box of a new element to where a tool placed it, on whole millimeters. */
  function placeBox(element: LayoutElementRequest, placement: ElementPlacement): void {
    const { widthMM, heightMM } = state.paper;
    if (placement.bounds) {
      element.x = clamp(placement.bounds.minX / widthMM, 0, 1);
      element.y = clamp(placement.bounds.minY / heightMM, 0, 1);
      element.w = Math.max(
        MIN_SIZE_FRACTION,
        (placement.bounds.maxX - placement.bounds.minX) / widthMM,
      );
      element.h = Math.max(
        MIN_SIZE_FRACTION,
        (placement.bounds.maxY - placement.bounds.minY) / heightMM,
      );
    } else {
      element.x = placement.start.x / widthMM - element.w / 2;
      element.y = placement.start.y / heightMM - element.h / 2;
    }
    roundBox(element, content.value, MIN_SIZE_FRACTION);
  }

  /** Adds a slot for the next photo of a run to the active page and selects it. */
  function addSlot(placement?: ElementPlacement): void {
    if (!canAddSlot.value) return;
    addElement(newSlotElement(nextPhotoIndex(state)), placement);
  }

  /**
   * Removes elements and every group they leave empty, numbers the remaining slots without gaps,
   * and selects nothing. The hidden elements are shown again, since their IDs may be gone.
   */
  function removeElementsById(ids: string[]): void {
    if (ids.length === 0) return;
    const remove = new Set(ids);
    removeElements(pageElements.value, remove, layoutChildren);
    renumberSlots(state);
    if (enteredGroup.value !== null && !locate(enteredGroup.value)) enteredGroup.value = null;
    selection.clear();
    editor.visibility.showAll();
    editor.history.commit();
  }

  /** Removes the selected elements, after a confirmation if the page would keep no slot. */
  async function removeSelected(): Promise<void> {
    const ids = [...selection.selected.value];
    if (ids.length === 0) return;

    const removed = new Set(
      ids.flatMap((id) => {
        const found = locate(id);
        return found
          ? elementWithDescendants(found.location.element, layoutChildren).map(
              (element) => element.id,
            )
          : [];
      }),
    );
    const slotsLeft = layoutSlots({
      pages: [
        {
          elements: pageElements.value,
        },
      ],
    }).filter((slot) => !removed.has(slot.id));
    if (slotsLeft.length === 0) {
      const confirmed = await confirmDelete({
        title: t('pages.editor.removeLastSlotTitle'),
        description: t('pages.editor.removeLastSlotConfirm'),
      });
      if (!confirmed) return;
    }
    removeElementsById(ids);
  }

  /** Locks every selected element while one of them is unlocked, and unlocks them otherwise. */
  function toggleLock(): void {
    const elements = selectedElements.value;
    if (elements.length === 0) return;

    const lock = elements.some((element) => !element.locked);
    for (const element of elements) {
      element.locked = lock;
    }
    editor.history.commit();
  }

  /** Locks or unlocks a single element. */
  function setLocked(id: string, locked: boolean): void {
    const element = locate(id)?.location.element;
    if (!element || element.locked === locked) return;
    element.locked = locked;
    editor.history.commit();
  }

  /** Gives an element a name, which an empty one removes again. */
  function rename(id: string, name: string): void {
    const element = locate(id)?.location.element;
    if (!element) return;
    element.name = name.trim();
    editor.history.commit();
  }

  /** Gives a slot another photo number, which the slot that had it takes over. */
  function changePhotoIndex(id: string, photoIndex: number): void {
    const element = locate(id)?.location.element;
    if (!element?.slot) return;
    setPhotoIndex(state, element, photoIndex);
    editor.history.commit();
  }

  /** Turns the photo numbers of the slots around, so the last photo of a run fills the first slot. */
  function reverseNumbers(): void {
    reverseSequence(layoutSlots(state), PHOTO_SEQUENCE);
    editor.history.commit();
  }

  /**
   * Selects every element of the level of the selection that has the kind of the selected ones,
   * so the properties panel edits them together.
   */
  function selectAllOfKind(): void {
    const kind = selectedKind.value;
    if (kind === null) return;
    selection.set(
      levelElements.value.filter((element) => element.kind === kind).map((element) => element.id),
    );
  }

  /** Moves the selected elements within their list up or down the stack, or to its top or bottom. */
  function restack(step: StackStep): void {
    const ids = new Set(selection.selected.value);
    if (ids.size === 0) return;

    const lists = new Set(
      [...ids].map((id) => locate(id)?.location.siblings).filter((list) => list !== undefined),
    );
    for (const list of lists) {
      restackElements(list, ids, step);
    }
    editor.history.commit();
  }

  /**
   * Moves an element of a layer list to the place of another one of the same list,
   * before it in stacking order or after it.
   */
  function moveLayer(id: string, targetId: string, after: boolean): void {
    const moved = locate(id);
    const target = locate(targetId);
    if (!moved || moved.location.siblings !== target?.location.siblings) return;

    const siblings = moved.location.siblings;
    const [element] = siblings.splice(moved.location.index, 1);
    const targetIndex = siblings.findIndex((candidate) => candidate.id === targetId);
    siblings.splice(after ? targetIndex + 1 : targetIndex, 0, element!);
    editor.history.commit();
  }

  /** Puts the selected elements of one list into a new group and selects it. */
  function groupSelection(): void {
    const ids = new Set(selection.selected.value);
    if (ids.size < 2) return;

    // The children come from the reactive state, and the history can only clone a group of raw elements
    const created = groupElements(pageElements.value, ids, layoutChildren, (children) =>
      newGroupElement(children.map((child) => toRaw(child))),
    );
    if (!created) return;
    selection.selectOnly(created.id);
    editor.history.commit();
  }

  /** Replaces the selected groups by their children and selects these. */
  function ungroupSelection(): void {
    const groups = selectedElements.value.filter((element) => element.group);
    if (groups.length === 0) return;

    const children = groups.flatMap((element) => {
      const found = locate(element.id);
      return found ? ungroupElement(found.location.siblings, element.id, layoutChildren) : [];
    });
    selection.set(children.map((child) => child.id));
    editor.history.commit();
  }

  /**
   * Selects what a press on an element of the canvas reaches: the element in the entered group,
   * or else the outermost group it is part of. A modifier adds it to the selection or removes it.
   */
  function pressElement(id: string, additive: boolean): string | null {
    const target = canvasTarget(id);
    if (target === null) return null;
    selection.press(target, additive);
    return target;
  }

  /** Enters the group of the element a double click hit and selects the element of it that the click reaches. */
  function enterGroupAt(id: string): void {
    const found = locate(id);
    if (!found) return;

    const path = [...found.location.ancestors, found.location.element];
    const enteredIndex = path.findIndex((element) => element.id === enteredGroup.value);
    const group = path[enteredIndex + 1];
    const next = path[enteredIndex + 2];
    if (!group?.group || !next) return;
    enteredGroup.value = group.id;
    selection.selectOnly(next.id);
  }

  /** Returns the element of the path to id that a press on the canvas reaches. */
  function canvasTarget(id: string): string | null {
    const found = locate(id);
    if (!found) return null;

    const path = [...found.location.ancestors, found.location.element];
    const enteredIndex = path.findIndex((element) => element.id === enteredGroup.value);
    // A press outside the entered group leaves it
    if (enteredGroup.value !== null && enteredIndex === -1) enteredGroup.value = null;
    return path[enteredIndex + 1]?.id ?? null;
  }

  /** Selects an element of the layer list, also one in a group, which the canvas then steps into. */
  function selectLayer(id: string, additive: boolean): void {
    const found = locate(id);
    if (!found) return;

    const parent = found.location.ancestors.at(-1)?.id ?? null;
    if (parent !== enteredGroup.value) {
      enteredGroup.value = parent;
      selection.selectOnly(id);
      return;
    }
    if (additive) {
      selection.toggle(id);
      return;
    }
    selection.selectOnly(id);
  }

  /** Leaves the entered group and selects nothing. */
  function clearSelection(): void {
    enteredGroup.value = null;
    selection.clear();
  }

  /**
   * Adds unlocked copies of the selected elements above their originals and selects the copies,
   * so a drag can move them away. It records no history entry, the drag does.
   */
  function duplicateInPlace(): void {
    if (!fitsCopies(selectedElements.value)) return;
    const copies = selectedElements.value.map((element) => {
      const copy = copyElement(toRaw(element), layoutChildren);
      numberCopiedSlots(copy);
      const siblings = locate(element.id)?.location.siblings;
      siblings?.splice(siblings.indexOf(element) + 1, 0, copy);
      return copy;
    });
    selection.set(copies.map((copy) => copy.id));
  }

  /**
   * Moves and scales the selected, unlocked elements together into new bounds in millimeters,
   * so they keep their places relative to each other. The boxes stay on the paper and end on whole millimeters.
   */
  function transformSelection(target: Bounds): void {
    const from = movableBounds.value;
    if (!from) return;

    for (const element of movableElements.value) {
      fitElement(element, layoutChildren, from, target, content.value, MIN_SIZE_FRACTION);
      for (const box of boxElements(element, layoutChildren)) {
        roundBox(box, content.value, MIN_SIZE_FRACTION);
      }
    }
    editor.history.commit();
  }

  /**
   * Moves every selected, unlocked element by whole millimeters within the paper.
   * A series of nudges becomes one history entry once it rests.
   */
  function nudgeElements(dxMm: number, dyMm: number): void {
    const elements = movableElements.value;
    const bounds = boxesBounds(elements, layoutChildren, content.value);
    if (!bounds) return;

    const offset = clampOffset(bounds, sizeBounds(content.value), {
      x: dxMm,
      y: dyMm,
    });
    for (const element of elements) {
      moveElement(element, layoutChildren, offset.x, offset.y, content.value);
      for (const box of boxElements(element, layoutChildren)) {
        roundBox(box, content.value, MIN_SIZE_FRACTION);
      }
    }
  }

  /** Lines up the selected, unlocked elements at an edge or a center line of their bounds, or one with the paper. */
  function alignSelection(edge: AlignEdge): void {
    const elements = movableElements.value;
    if (elements.length === 0) return;

    const bounds = elements.map((element) => elementBounds(element, layoutChildren, content.value));
    moveElements(elements, alignOffsets(bounds, edge, alignReference(bounds, content.value)));
    editor.history.commit();
  }

  /** Spaces the selected, unlocked elements evenly along an axis. */
  function distributeSelection(axis: DistributeAxis): void {
    const elements = movableElements.value;
    const bounds = elements.map((element) => elementBounds(element, layoutChildren, content.value));
    moveElements(elements, distributeOffsets(bounds, axis));
    editor.history.commit();
  }

  /** Moves each element by its own shift in millimeters, kept on the paper. */
  function moveElements(elements: LayoutElementRequest[], offsetsMm: Point[]): void {
    const paper = sizeBounds(content.value);
    elements.forEach((element, position) => {
      const bounds = boxesBounds([element], layoutChildren, content.value);
      if (!bounds) return;
      const offset = clampOffset(bounds, paper, offsetsMm[position]!);
      moveElement(element, layoutChildren, offset.x, offset.y, content.value);
    });
  }

  /** Keeps the selected elements for pasting. */
  function copyElements(): void {
    clipboard.value = selectedElements.value.map((element) => structuredClone(toRaw(element)));
  }

  /**
   * Adds the copied elements to the active page, shifted a little, and selects them.
   * Pasting again shifts the next copies further.
   */
  function pasteElements(): void {
    if (clipboard.value.length === 0) return;
    clipboard.value = addCopies(clipboard.value).map((copy) => structuredClone(toRaw(copy)));
  }

  /** Adds shifted copies of the selected elements to the active page and selects them. */
  function duplicateElements(): void {
    addCopies(selectedElements.value);
  }

  /**
   * Adds unlocked copies of elements on top of the active page, shifted by PASTE_OFFSET_MM and kept on the paper,
   * with the next photo numbers for their slots, selects them, and returns them.
   */
  function addCopies(elements: LayoutElementRequest[]): LayoutElementRequest[] {
    if (elements.length === 0 || !fitsCopies(elements)) return [];

    const paper = sizeBounds(content.value);
    const copies = elements.map((element) => {
      const copy = copyElement(toRaw(element), layoutChildren);
      numberCopiedSlots(copy);
      const bounds = boxesBounds([copy], layoutChildren, content.value);
      if (bounds) {
        const offset = clampOffset(bounds, paper, {
          x: PASTE_OFFSET_MM,
          y: PASTE_OFFSET_MM,
        });
        moveElement(copy, layoutChildren, offset.x, offset.y, content.value);
      }
      state.pages[activePageIndex.value]?.elements.push(copy);
      return copy;
    });

    enteredGroup.value = null;
    selection.set(copies.map((copy) => copy.id));
    editor.history.commit();
    return copies;
  }

  /** Reports whether copies of elements fit on the active page, or tells why they do not. */
  function fitsCopies(elements: LayoutElementRequest[]): boolean {
    let slots = 0;
    walkElements(elements, layoutChildren, (element) => {
      if (element.slot) slots++;
    });
    if (canAddElement(LAYOUT_KINDS.slot, pageSlotCount.value, slots)) return true;

    toast.add({
      title: t('pages.editor.slotLimit', {
        max: LAYOUT_KINDS.slot.count?.max ?? 0,
      }),
      icon: 'i-lucide-circle-alert',
      color: 'warning',
    });
    return false;
  }

  /** Gives the slots of a copy the next photo numbers of the layout, in their order. */
  function numberCopiedSlots(copy: LayoutElementRequest): void {
    let next = nextPhotoIndex(state);
    walkElements([copy], layoutChildren, (element) => {
      if (element.slot) element.slot.photoIndex = next++;
    });
  }

  // The selection holds elements of the active page, so every change of the active page clears it

  /** Shows another page. */
  function setActivePage(index: number): void {
    if (index === activePageIndex.value) return;
    activePageIndex.value = index;
    clearSelection();
    editor.visibility.showAll();
  }

  // Undo and redo restore the pages without the active one, so a page they take away shows the last one left
  watch(
    () => state.pages.length,
    (count) => {
      if (activePageIndex.value >= count) setActivePage(Math.max(count - 1, 0));
    },
  );

  /** Adds a page with a slot for the next photo and shows it. */
  function addPage(): void {
    if (!canAddPage.value) return;
    state.pages.push({
      elements: [newSlotElement(nextPhotoIndex(state))],
    });
    activePageIndex.value = state.pages.length - 1;
    clearSelection();
    editor.history.commit();
  }

  /** Removes the shown page, unless it is the only one, and numbers the remaining slots without gaps. */
  function removeActivePage(): void {
    if (state.pages.length <= 1) return;
    const index = activePageIndex.value;
    state.pages.splice(index, 1);
    renumberSlots(state);
    activePageIndex.value = Math.min(index, state.pages.length - 1);
    clearSelection();
    editor.history.commit();
  }

  // The rules repeat the required fields and maximum lengths the server checks, with its tags
  const { validate } = useFormValidation<LayoutDetailResponse>(
    (): FormRules<LayoutDetailResponse> => ({
      name: {
        required: 'required',
        max: LAYOUT_LIMITS.name,
      },
      description: {
        max: LAYOUT_LIMITS.description,
      },
    }),
  );

  // The elements of the active page as boxes in millimeters, which the canvas moves and resizes
  const boxModel: BoxDragModel<LayoutElementRequest> = {
    childrenOf: layoutChildren,
    content: () => content.value,
    minSizeFraction: MIN_SIZE_FRACTION,
    snapElements: () => levelElements.value.filter((element) => !isHidden(element.id)),
    movable: () => movableElements.value,
    press: pressElement,
    isSelected: (id) => selection.has(id),
    duplicate: duplicateInPlace,
    lockedRatio: () => (editor.ratioLock.locked.value ? editor.ratioLock.ratio.value : null),
    dragging: editor.dragging,
    commit: () => editor.history.commit(),
  };

  return {
    boxModel,
    content,
    state,
    editor,
    isDirty: dirtyForm.isDirty,
    fieldProps: dirtyForm.fieldProps,
    resetChanges: dirtyForm.reset,
    confirmDiscard,
    layouts,
    loadingList,
    openCount,
    savedName,
    isDraft,
    activePageIndex,
    pageElements,
    enteredGroup,
    levelElements,
    selectedElements,
    selectedKind,
    selectedElement,
    documentSetupOpen,
    movableElements,
    selectionBounds,
    movableBounds,
    hasEmptyPage,
    applyLayout,
    openImported,
    startNewLayout,
    loadLayouts,
    selectLayout,
    showFirstLayout,
    newLayout,
    newLayoutOpen,
    createLayout,
    importLayout,
    applySaved,
    setSampleImage,
    saveRequest,
    downloadLayout,
    saveLayout,
    saving,
    deleteLayout,
    deleting,
    locate,
    isLocked,
    isHidden,
    canAddSlot,
    addSlot,
    removeElementsById,
    removeSelected,
    toggleLock,
    setLocked,
    rename,
    changePhotoIndex,
    reverseNumbers,
    selectAllOfKind,
    restack,
    moveLayer,
    groupSelection,
    ungroupSelection,
    pressElement,
    enterGroupAt,
    selectLayer,
    clearSelection,
    duplicateInPlace,
    transformSelection,
    nudgeElements,
    alignSelection,
    distributeSelection,
    copyElements,
    pasteElements,
    duplicateElements,
    setActivePage,
    canAddPage,
    addPage,
    removeActivePage,
    validate,
  };
}

/** The layout a new one starts from, a page with a slot for the first photo. */
function emptyLayout(): LayoutDetailResponse {
  return {
    name: '',
    description: null,
    paper: {
      widthMM: 100,
      heightMM: 150,
      safeMarginMM: 0,
    },
    pages: [
      {
        elements: [newSlotElement(1)],
      },
    ],
  };
}

/** Reports whether a kept draft holds pages with elements, the shape the editor works on. */
function isLayoutDraft(draft: unknown): boolean {
  if (typeof draft !== 'object' || draft === null || !('pages' in draft)) {
    return false;
  }
  const { pages } = draft;
  return (
    Array.isArray(pages) &&
    pages.every((page: unknown) => typeof page === 'object' && page !== null && 'elements' in page)
  );
}
