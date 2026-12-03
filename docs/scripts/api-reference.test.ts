import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';

import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import { type CommandRunner, generateApiReference, renameGenericTypes } from './api-reference.ts';

describe('renameGenericTypes', () => {
  it('drops the package path from the type arguments of generic types', () => {
    const spec = renameGenericTypes(
      '{"$ref":"#/definitions/api.PaginatedResponse-internal_api_UserResponse"}',
    );

    expect(spec).toBe('{"$ref":"#/definitions/api.PaginatedResponse-UserResponse"}');
  });
});

describe('generateApiReference', () => {
  let root = '';

  beforeEach(async () => {
    root = await mkdtemp(path.join(tmpdir(), 'api-reference-'));
    await mkdir(path.join(root, 'cmd', 'app'), {
      recursive: true,
    });
  });

  afterEach(async () => {
    await rm(root, {
      recursive: true,
      force: true,
    });
  });

  it('writes the document that swag generates for the entry point, with the generic types renamed', async () => {
    const output = path.join(root, 'api.json');
    const calls: { args: string[]; cwd: string }[] = [];
    // The fake stands in for swag and writes a document into the folder of --output
    const run: CommandRunner = async (_command, args, cwd) => {
      calls.push({
        args,
        cwd,
      });
      const dir = args[args.indexOf('--output') + 1] ?? '';
      await writeFile(path.join(dir, 'swagger.json'), '{"$ref":"api.Page-internal_api_Item"}');
    };

    await generateApiReference(root, output, run);

    expect(await readFile(output, 'utf8')).toBe('{"$ref":"api.Page-Item"}');
    expect(calls).toHaveLength(1);
    expect(calls[0]?.cwd).toBe(root);
    expect(calls[0]?.args).toContain('cmd/app/main.go');
  });

  it('fails without exactly one entry point', async () => {
    await mkdir(path.join(root, 'cmd', 'other'));

    await expect(
      generateApiReference(root, path.join(root, 'api.json'), async () => {}),
    ).rejects.toThrow('expected one entry point');
  });
});
