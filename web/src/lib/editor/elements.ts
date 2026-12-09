/** An element of an editor with the ID that selection, history, and clipboard refer to it by. */
export type EditorElement = {
  id: string;
};

/** Returns a new random ID of 16 hex characters, which also browsers outside a secure context can create. */
export function newElementId(): string {
  const bytes = new Uint8Array(8);
  crypto.getRandomValues(bytes);
  return Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('');
}
