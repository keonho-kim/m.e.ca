# Forms, surveys and intake
<!-- uses: registration validation intake workflow -->

- Use this when the outcome is a structured response or request. Identify who fills it, the version they saw and the operation that confirms submission.

## Main flow

1. Load a form version and any resumable draft. Keep labels, required conditions and format information available during entry.
2. Apply branching and dependencies from the current answers. Explain what changed when a path hides an answer or makes prior input ineligible.
3. Validate at relevant field interactions and final submit. On failure, preserve valid input and lead the person to the applicable error or missing step.
4. Acknowledge the accepted response. Show its reference, edit policy or next step where the person needs it.

## Implementation boundaries

- Bind a response to the schema and branching rules under which it was entered. Decide how new versions affect open drafts and prior responses.
- Validate applicable-field and permission requirements at submission. Define whether a hidden answer may survive for resumption or should be excluded from accepted results.
- Choose identity for public, invited and signed-in submissions. Define repeatability, idempotency and who can see or export responses.
- Keep submission, optional notifications and follow-up processing identifiable. A failed follow-up can leave a valid accepted response.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Branching | Use the same applicable-field rules at entry and final submission. Explain meaningful changes to prior input. | Accept hidden values or demand answers from a section that does not apply. |
| Validation | Associate errors with their fields and reveal the relevant section after a failed submit. | Clear valid values or hide errors in collapsed sections. |
| Form version | Keep enough question and answer metadata to interpret older submissions. | Explain all historical answers using only the latest question text and options. |
| Submission identity | Define the permitted response count and retry identity for the actual actor or invitation. | Treat every repeat click as a fresh response. |
| Confidentiality | Define the audiences for viewing individual answers and aggregate results. | Expose a private answer through an unscoped results or export action. |
| Follow-up | Show the recorded submission and any pending processing distinctly. | Require a resubmission just because a confirmation message was not delivered. |

## Tradeoffs

### What happens to answers in a section that becomes hidden?

- Choose whether to retain them in the draft for returning to that branch. On submission, evaluate the active path for the version and include only the data defined for that outcome. Tell people when a change removes already-entered values that cannot be recovered.

### What should happen when the form changes mid-draft?

- Use a version-specific policy. Accept a supported older version, or explain the changed fields and allow review against the new version. Keep values that retain their meaning. A renamed choice or changed consent text may require a new explicit answer.

### How should duplicate submissions be handled?

- Separate rules for one response per person or invitation from technical retries of one attempt. Carry a stable request identity across retries where the service supports it. If acceptance is uncertain, let the user recover the accepted result before sending again.

### When should an error summary appear?

- Use inline explanations for local correction. After a failed final submit, a summary can link to applicable fields when there are several issues or sections. Keep the field-level cause visible and preserve valid input, branching and draft position.

## Related workflows

- Use [Offline fieldwork](offline-fieldwork.md) for queued submissions, [File sharing](file-sharing.md) for attachments and [Reporting](reporting.md) for interpreting results across form versions.

- Google Docs Editors Help “Show questions based on answers” describes conditional section routing in Google Forms.

## Acceptance cases

- Change an earlier answer so a later section becomes inapplicable. Confirm the accepted response contains only the answers defined by the form contract.
- Submit after a form change or response timeout. The user retains their work and can establish the accepted version and outcome.
- Show or export results with a mix of form versions. Labels and meanings remain traceable.
