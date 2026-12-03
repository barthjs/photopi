/** Lists the versions of the public documentation, newest first, and the latest stable release. */
export type VersionIndex = {
  latest: string | null;
  versions: string[];
};

/** Returns the version index of a parsed versions.json, or undefined for anything else. */
export function parseVersionIndex(data: unknown): VersionIndex | undefined {
  if (typeof data !== 'object' || data === null || !('latest' in data) || !('versions' in data)) {
    return undefined;
  }

  const { latest, versions } = data;
  if (latest !== null && typeof latest !== 'string') {
    return undefined;
  }
  if (!Array.isArray(versions) || !versions.every((version) => typeof version === 'string')) {
    return undefined;
  }

  return {
    latest,
    versions,
  };
}

/** Returns the name of a version in the version select, with the translated mark of the latest release. */
export function versionLabel(version: string, index: VersionIndex, latestLabel: string): string {
  if (version === index.latest) {
    return `${version} (${latestLabel})`;
  }

  return version;
}

/**
 * Returns the URL of the same page in another version. Every version lies in a folder of its own
 * next to the others, so the path of the page below the root of its version stays the same.
 */
export function versionUrl(page: URL, root: URL, version: string): URL {
  const path = page.pathname.startsWith(root.pathname)
    ? page.pathname.slice(root.pathname.length)
    : '';

  return new URL(`../${version}/${path}${page.hash}`, root);
}
