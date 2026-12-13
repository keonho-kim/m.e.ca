# Client state and request ownership
<!-- uses: forms editing navigation recovery -->

Give each resource a stable identity and separate the last confirmed value from the user's draft. A request captures the resource key and revision it belongs to. Apply a result only when that identity still matches.

## Save without losing a newer edit

1. Capture the submitted draft and base revision. Preserve a newer draft while the save is pending.
2. On success, update the confirmed revision. Clear dirty state only when the current draft still matches the submission.
3. On conflict, keep local input and offer a comparison or explicit retry. On uncertain delivery, read current state before sending another mutation.
4. Switch resources during a delayed response and verify the old reply cannot overwrite the new view.

## Streams and navigation

- Keep a cursor per resource and reject duplicate or stale events before updating state. Reconnect from the last accepted position. Resolve a gap against authoritative history.
- Batch high-frequency text rendering where it helps. Apply cancellation, errors and completion in order. Keep live content until confirmed history is available.
- Stop automatic following when the reader moves away. Resume on an explicit return or when the reader reaches the end.
- Abort obsolete requests and detach observers on navigation. A late callback still needs an identity check after cancellation.

## Keyboard focus and input recovery

Use native labels, buttons and form submission. Preserve text composition during IME input. Move focus to an actionable validation error and associate the explanation with its field. When a dialog closes, restore focus to its trigger or a logical successor.

Check a rapid double submission, navigation during a slow read or a retry after failure according to the changed behavior. Choose the smallest scenario that exposes the risk.
