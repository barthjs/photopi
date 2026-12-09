import { describe, expect, it } from 'vitest';

import { SUBMIT_ANOTHER_ATTRIBUTE, submitsAnother } from '@/lib/form/submit';

/** Returns a submit event sent by a button, which carries the attribute for another record if asked. */
function submitEvent(another: boolean): SubmitEvent {
  const button = document.createElement('button');
  if (another) button.setAttribute(SUBMIT_ANOTHER_ATTRIBUTE, '');
  return new SubmitEvent('submit', {
    submitter: button,
  });
}

describe('submitsAnother', () => {
  it('reports a form sent with the button for another record', () => {
    expect(submitsAnother(submitEvent(true))).toBe(true);
  });

  it('reports a form sent otherwise', () => {
    expect(submitsAnother(submitEvent(false))).toBe(false);
    expect(submitsAnother(new Event('submit'))).toBe(false);
    expect(submitsAnother(undefined)).toBe(false);
  });
});
