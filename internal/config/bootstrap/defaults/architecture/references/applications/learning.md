# Learning, lessons and quizzes
<!-- uses: education courses workflow -->

- Use this when people work through material, submit an attempt and return to feedback or progress. Choose the conditions for completion and the identities that preserve its evidence.

## Main flow

1. Open the course and show available material according to enrollment and prerequisites. Resume at a meaningful recorded position.
2. Start a quiz or assignment under a known version and attempt policy. Save responses as allowed while preserving the actual deadline and eligibility.
3. Submit or end an attempt according to the defined rules. Show accepted, awaiting grading, graded and recoverable failure states.
4. Report progress and feedback from the correct attempts. Keep reattempts, manual grading changes and content revisions intelligible.

## Implementation boundaries

- Bind an attempt to its learner, course version, questions or rubric, and eligibility. Keep accepted answers and grades understandable after content edits.
- Define what counts as completion, passing, and a remaining attempt. Distinguish saved draft answers, final submission and published grade.
- Use an authoritative time policy when deadlines or time limits matter. State what happens when the connection drops or time expires during a submit.
- Scope learner, instructor and reviewer access to responses, answer keys, comments and individual or aggregate grades.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Content versions | Keep the version and relevant answers or rubric for historical results. | Regrade old responses against changed questions without an explicit policy. |
| Progress | Use the agreed evidence for completion and show applicable prerequisites. | Treat opening a lesson or buffering video as course completion. |
| Attempts | Carry one attempt identity through autosave, resume and submit. | Count repeated transport requests as repeat attempts. |
| Timing | State the deadline, grace and expiry outcome where timing applies. | Decide whether an answer arrived on time from the user's local clock alone. |
| Feedback | Distinguish accepted, awaiting grade, graded and published feedback. | Reveal answer keys or another learner's grade through generic result access. |
| Retry | Announce what was saved and offer the allowed next action. | Clear a recoverable attempt when final submission encounters a network error. |

## Tradeoffs

### What happens when a lesson changes after completion?

- Choose whether existing completion applies to the new version or a new requirement is introduced. Preserve the old evidence and show what remains required. Reuse the original question or rubric version when interpreting historical work.

### How do autosave and final submission fit together?

- Store draft progress according to the attempt policy. Finalization pins the accepted response or an equivalent version and produces its own acknowledgement. A late autosave respects the finalized attempt state. Retry the same finalization identity after a lost response.

### What time determines a timed attempt's result?

- Use an agreed start, deadline and authoritative acceptance rule. Decide whether arrival, accepted processing or another event satisfies it. Exercise a slow request around the cutoff and a response lost after an accepted submit.

### How are several grades reduced to a single result?

- Define whether latest, highest, average or another rule applies. Determine which attempts are eligible and when a pending grade contributes. Preserve individual results and show the meaning of the aggregate to the learner or reviewer.

## Related workflows

- Use [Forms](forms.md) for conditional questions and resumable responses. Use [Media](media.md) for playback and [Reporting](reporting.md) for completion denominators and exports.

- MoodleDocs “Quiz settings” describes configurable attempt limits and grading choices.

## Acceptance cases

- An attempt submit is retried across its deadline. Show the accepted outcome associated with that attempt.
- A question or rubric changes. A previous submission and grade retain their meaning.
- Publish a manually scored attempt and verify learner visibility and the corresponding progress record.
