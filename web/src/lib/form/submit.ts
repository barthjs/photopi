/** The attribute of the submit button that saves a new record and starts a blank form for the next one. */
export const SUBMIT_ANOTHER_ATTRIBUTE = 'data-submit-another';

/** Reports whether a form was sent with the submit button for another record. */
export function submitsAnother(event: Event | undefined): boolean {
  return (
    event instanceof SubmitEvent && event.submitter?.hasAttribute(SUBMIT_ANOTHER_ATTRIBUTE) === true
  );
}
