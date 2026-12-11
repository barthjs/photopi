import { faker } from '@faker-js/faker';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { ApiError } from '@/api/client/errors';
import type { AssetResponse } from '@/api/types/asset';
import type { FontResponse } from '@/api/types/font';
import { useEditorFiles } from '@/composables/editor/useEditorFiles';
import { withSetup } from '@/test/withSetup';

const mocks = vi.hoisted(() => ({
  toast: {
    add: vi.fn<(toast: { title?: string }) => void>(),
  },
  confirm: vi.fn<() => Promise<boolean>>(async () => true),
  fonts: {
    list: vi.fn<() => Promise<FontResponse[]>>(),
    create: vi.fn<(file: File) => Promise<FontResponse>>(),
    delete: vi.fn<(name: string) => Promise<void>>(),
    fileUrl: (name: string) => `/fonts/${name}`,
  },
  assets: {
    list: vi.fn<() => Promise<AssetResponse[]>>(),
    create: vi.fn<(file: File) => Promise<AssetResponse>>(),
    delete: vi.fn<(name: string) => Promise<void>>(),
    fileUrl: (name: string) => `/assets/${name}`,
  },
}));

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key}:${JSON.stringify(params)}` : key,
    te: () => false,
  }),
}));
vi.mock('@nuxt/ui/composables', () => ({
  useToast: () => mocks.toast,
}));
vi.mock('@/composables/ui/useConfirm', () => ({
  useConfirm: () => ({
    confirm: mocks.confirm,
  }),
}));
vi.mock('@/api/repositories/font', () => ({
  fontRepository: mocks.fonts,
}));
vi.mock('@/api/repositories/asset', () => ({
  assetRepository: mocks.assets,
}));

const family = faker.lorem.word();
const font: FontResponse = {
  name: `${family}.ttf`,
  family,
  style: faker.lorem.word(),
  system: false,
  default: false,
  ascent: 0.9,
  descent: 0.2,
};

const asset: AssetResponse = {
  name: `${faker.lorem.word()}.png`,
  width: 200,
  height: 100,
};

describe('useEditorFiles', () => {
  let unmount = () => {};

  beforeEach(() => {
    vi.clearAllMocks();
    mocks.fonts.list.mockResolvedValue([font]);
    mocks.assets.list.mockResolvedValue([asset]);
  });
  afterEach(() => unmount());

  /** Creates the files inside a mounted component. */
  function mount() {
    const mounted = withSetup(() => useEditorFiles());
    unmount = mounted.unmount;
    return mounted.result;
  }

  describe('load', () => {
    it('reads the fonts and the images', async () => {
      const files = mount();

      await files.load();

      expect(files.fonts.value).toEqual([font]);
      expect(files.assets.value).toEqual([asset]);
    });

    it('reports a failure', async () => {
      const files = mount();
      mocks.fonts.list.mockRejectedValue(new Error('offline'));

      await files.load();

      expect(mocks.toast.add).toHaveBeenCalledOnce();
    });
  });

  describe('fontOf', () => {
    it('returns a font of the list by its name', async () => {
      const files = mount();
      await files.load();

      expect(files.fontOf(font.name)).toEqual(font);
      expect(files.fontOf('missing.ttf')).toBeUndefined();
    });
  });

  describe('uploadFont', () => {
    it('uploads a font and reads the lists again', async () => {
      const files = mount();
      mocks.fonts.create.mockResolvedValue(font);
      const file = new File(['font'], font.name);

      const uploaded = await files.uploadFont(file);

      expect(uploaded).toEqual(font);
      expect(mocks.fonts.create).toHaveBeenCalledWith(file, false);
      expect(mocks.fonts.list).toHaveBeenCalledOnce();
    });
  });

  describe('uploadAsset', () => {
    it('uploads an image and reads the lists again', async () => {
      const files = mount();
      mocks.assets.create.mockResolvedValue(asset);

      const uploaded = await files.uploadAsset(new File(['png'], asset.name));

      expect(uploaded).toEqual(asset);
      expect(mocks.assets.list).toHaveBeenCalledOnce();
    });
  });

  describe('removeFont', () => {
    it('deletes a font after a confirmation', async () => {
      const files = mount();
      mocks.fonts.delete.mockResolvedValue(undefined);

      await files.removeFont(font.name);

      expect(mocks.confirm).toHaveBeenCalledOnce();
      expect(mocks.fonts.delete).toHaveBeenCalledWith(font.name);
    });

    it('names what uses the font', async () => {
      const files = mount();
      const usedBy = [faker.lorem.word(), faker.lorem.word()];
      mocks.fonts.delete.mockRejectedValue(
        new ApiError({
          message: 'in use',
          status: 409,
          code: 'conflict',
          details: {
            usedBy,
          },
        }),
      );

      await files.removeFont(font.name);

      expect(mocks.toast.add).toHaveBeenCalledWith(
        expect.objectContaining({
          title: `editor.files.fontInUse:${JSON.stringify({
            names: usedBy.join(', '),
          })}`,
        }),
      );
    });
  });

  describe('removeAsset', () => {
    it('names what uses the image', async () => {
      const files = mount();
      const usedBy = [faker.lorem.word()];
      mocks.assets.delete.mockRejectedValue(
        new ApiError({
          message: 'in use',
          status: 409,
          code: 'conflict',
          details: {
            usedBy,
          },
        }),
      );

      await files.removeAsset(asset.name);

      expect(mocks.toast.add).toHaveBeenCalledWith(
        expect.objectContaining({
          title: `editor.files.assetInUse:${JSON.stringify({
            names: usedBy.join(', '),
          })}`,
        }),
      );
    });
  });
});
