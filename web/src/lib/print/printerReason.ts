/** The suffixes IPP adds to a printer-state-reason for its severity. */
const SEVERITY_SUFFIX = /-(error|warning|report)$/;

/**
 * Returns the translation key of an IPP printer-state-reason, the reason without its severity in camel case,
 * so media-empty-error becomes mediaEmpty.
 */
export function printerReasonKey(reason: string): string {
  return reason
    .replace(SEVERITY_SUFFIX, '')
    .replace(/-([a-z0-9])/g, (_, letter: string) => letter.toUpperCase());
}
