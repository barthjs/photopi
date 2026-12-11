import { readFile } from 'node:fs/promises';
import { createRequire } from 'node:module';

import type { Plugin } from 'vite';

/** Options that name the files a build copies from installed packages. */
export type BundledFilesOptions = {
  // The folder of the build the files are copied into
  dir: string;
  // The files by their name in the folder, each a path into a package resolved like an import
  files: Record<string, string>;
};

/** Copies files of installed packages into a folder of a build, unchanged and under the given names. */
export function bundledFiles(options: BundledFilesOptions): Plugin {
  const require = createRequire(import.meta.url);

  return {
    name: 'bundled-files',
    apply: 'build',
    async generateBundle() {
      for (const [name, file] of Object.entries(options.files)) {
        this.emitFile({
          type: 'asset',
          fileName: `${options.dir}/${name}`,
          source: await readFile(require.resolve(file)),
        });
      }
    },
  };
}
