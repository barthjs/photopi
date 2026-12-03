import { describe, expect, it } from 'vitest';

import { parseVersionIndex, versionLabel, versionUrl } from './versions.ts';

const index = {
  latest: 'v1.2.0',
  versions: ['v1.3.0-rc.1', 'v1.2.0', 'v1.1.0'],
};

describe('parseVersionIndex', () => {
  it('returns the latest version and the versions', () => {
    const parsed = parseVersionIndex(index);

    expect(parsed).toEqual(index);
  });

  it('accepts an index without a stable release', () => {
    const parsed = parseVersionIndex({
      latest: null,
      versions: ['v1.0.0-rc.1'],
    });

    expect(parsed?.latest).toBeNull();
  });

  it('rejects anything that is not a version index', () => {
    const values = [
      null,
      'v1.0.0',
      {
        latest: 1,
        versions: [],
      },
      {
        latest: 'v1.0.0',
        versions: ['v1.0.0', 2],
      },
    ];

    const parsed = values.map((value) => parseVersionIndex(value));

    expect(parsed).toEqual([undefined, undefined, undefined, undefined]);
  });
});

describe('versionLabel', () => {
  it('marks the latest release with the translated label', () => {
    const names = index.versions.map((version) => versionLabel(version, index, 'aktuell'));

    expect(names).toEqual(['v1.3.0-rc.1', 'v1.2.0 (aktuell)', 'v1.1.0']);
  });
});

describe('versionUrl', () => {
  it('returns the same page in another version', () => {
    const page = new URL('https://example.com/docs/v1.2.0/guides/setup/#install');
    const root = new URL('https://example.com/docs/v1.2.0/');

    const url = versionUrl(page, root, 'v1.1.0');

    expect(url.href).toBe('https://example.com/docs/v1.1.0/guides/setup/#install');
  });

  it('returns the start page of the version for a page outside the root', () => {
    const page = new URL('https://example.com/other/');
    const root = new URL('https://example.com/docs/v1.2.0/');

    const url = versionUrl(page, root, 'v1.1.0');

    expect(url.href).toBe('https://example.com/docs/v1.1.0/');
  });
});
