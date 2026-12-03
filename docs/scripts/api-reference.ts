import { execFile } from 'node:child_process';
import { mkdtemp, readdir, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { promisify } from 'node:util';

/** Runs a program with arguments in a directory and fails if it fails. */
export type CommandRunner = (command: string, args: string[], cwd: string) => Promise<void>;

/**
 * Gives the generic types of an OpenAPI document the names of their type arguments,
 * which swag prefixes with the package path of the API even with --useStructName.
 */
export function renameGenericTypes(spec: string): string {
  return spec.replaceAll('-internal_api_', '-');
}

/**
 * Generates the OpenAPI document of the API reference from the annotations of the handlers in the module at root
 * and writes it to output. swag runs as a tool of the module, so it needs Go but no installation of its own.
 */
export async function generateApiReference(
  root: string,
  output: string,
  run: CommandRunner = runCommand,
): Promise<void> {
  const commands = await readdir(path.join(root, 'cmd'));
  const [command] = commands;
  if (commands.length !== 1 || command === undefined) {
    throw new Error(
      `expected one entry point in ${path.join(root, 'cmd')}, found ${commands.length}`,
    );
  }

  const dir = await mkdtemp(path.join(tmpdir(), 'api-reference-'));
  try {
    await run(
      'go',
      [
        'tool',
        'swag',
        'init',
        '--generalInfo',
        `cmd/${command}/main.go`,
        '--parseInternal',
        '--parseDependency',
        '--useStructName',
        '--outputTypes',
        'json',
        '--output',
        dir,
      ],
      root,
    );
    const spec = await readFile(path.join(dir, 'swagger.json'), 'utf8');
    await writeFile(output, renameGenericTypes(spec));
  } finally {
    await rm(dir, {
      recursive: true,
      force: true,
    });
  }
}

/** Runs a program, whose failure carries the error output of the program in its message. */
async function runCommand(command: string, args: string[], cwd: string): Promise<void> {
  await promisify(execFile)(command, args, {
    cwd,
  });
}

if (import.meta.main) {
  await generateApiReference(path.resolve('..'), path.resolve('public/api.json'));
}
