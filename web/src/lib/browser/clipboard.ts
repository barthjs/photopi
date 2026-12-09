/**
 * Copies text to the clipboard and reports whether it worked. Browsers offer the Clipboard API only in a secure context,
 * so it falls back to the copy command of the document elsewhere.
 */
export async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    return copyWithCommand(text);
  }
}

/** Copies text through a hidden text field and the copy command of the document. */
function copyWithCommand(text: string): boolean {
  const field = document.createElement('textarea');
  field.value = text;
  field.setAttribute('readonly', '');
  field.style.position = 'absolute';
  field.style.opacity = '0';
  document.body.append(field);
  field.select();
  try {
    // eslint-disable-next-line @typescript-eslint/no-deprecated -- pages without a secure context have no Clipboard API
    return document.execCommand('copy');
  } catch {
    return false;
  } finally {
    field.remove();
  }
}

/** The part of pasted or dropped data that holds its files. */
export type TransferredFiles = {
  files: ArrayLike<File>;
};

/**
 * Returns the first file of pasted data that accept allows, or undefined without one.
 * Accept takes the form of the attribute of a file input, such as "image/*,.json", and allows every file while empty.
 */
export function pastedFile(data: TransferredFiles | null, accept = ''): File | undefined {
  if (!data) return undefined;
  return Array.from(data.files).find((file) => isAccepted(file, accept));
}

/** Reports whether a file matches one of the types or extensions of accept, like a file input checks it. */
function isAccepted(file: File, accept: string): boolean {
  const tokens = accept
    .split(',')
    .map((token) => token.trim().toLowerCase())
    .filter(Boolean);
  if (tokens.length === 0) return true;
  const name = file.name.toLowerCase();
  const type = file.type.toLowerCase();
  return tokens.some((token) => {
    if (token.startsWith('.')) return name.endsWith(token);
    if (token.endsWith('/*')) return type.startsWith(token.slice(0, -1));
    return type === token;
  });
}
