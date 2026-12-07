/** Splits a comma-separated list of a setting into its values and drops empty ones. */
export function splitList(value: string): string[] {
  return value
    .split(',')
    .map((entry) => entry.trim())
    .filter(Boolean);
}

/** Joins the values of a list into the comma-separated form of a setting. */
export function joinList(values: readonly string[]): string {
  return values.join(',');
}
