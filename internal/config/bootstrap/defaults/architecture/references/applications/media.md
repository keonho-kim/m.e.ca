# Media upload, processing and playback
<!-- uses: media playback publishing workflow -->

- Use this when people publish, play or resume audio or video, or when a shared file needs renditions. Identify which variant is usable at each point in processing.

## Main flow

1. Load media metadata and allowed actions. For upload, verify the authorized source and expose transfer status and required fields.
2. Process the accepted source and report rendition or preview readiness. Where playback begins before all variants exist, show the supported quality or processing state.
3. Play, seek or resume under the applicable access and media version. Preserve a useful position across buffering, reconnect or recoverable failures.
4. Publish, replace or remove the media according to its lifecycle and visibility. Update playable and derived outputs according to the actual outcome.

## Implementation boundaries

- Separate upload, validation, processing, renditions, publication visibility and playback availability. Abort or retry the actual phase when supported.
- Use stable media and source revision identities. Scope progress and saved positions to the version and viewer where needed.
- Match authorization for manifests, captions, thumbnails, previews and playable segments to the promised access. Document lifetimes for already issued references.
- Budget processing and delivery from actual media volume. Choose cleanup, unsupported-input handling and per-rendition retry appropriate to the workflow.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Playback readiness | Use a playable rendition's state and expose meaningful processing status. | Promise playback or quality from upload progress alone. |
| Rendition lifetime | Bind outputs, captions and previews to their source revision. | Attach late processing results from a previous upload to its replacement. |
| Visibility | Apply current audience policy to playable and derived resources. | Protect the page while serving its manifest or thumbnails outside the access contract. |
| Resume | Preserve a useful, valid position for the specific version. | Count buffering or seeking as watched time without a defined rule. |
| Retry | Retry the relevant upstream or derived phase and retain usable outputs where safe. | Transcode every variant again to retry one failed caption or quality. |
| Control | Keep playback, pause, seek and relevant captions operable in actual states. | Use a decorative playback state to hide a stalled or unsupported stream. |

## Tradeoffs

### Can media be public while some renditions process?

- Decide from the minimum playback and publication contract. If a suitable rendition is ready and partial quality is permitted, show the ready options and what is pending. If publication requires checks or a rendition, keep release gated until its accepted outcome.

### What should a saved playback position mean?

- Bind it to the media version and the viewer where required. Choose when a position is saved and whether a replaced source resets or maps it. A learning workflow can require stronger completion evidence than the last seek position.

### How should buffering and reconnect affect the experience?

- Keep the intent to play or pause and the last meaningful position. Display buffering or failure from observed playback signals. Reauthorize and reload the necessary source when required, and allow recovery without restarting unrelated media work.

### What is the effect of withdrawing media?

- Define access to playback, previews, captions and share links once withdrawal takes effect. Check the lifetime for previously issued references and already delivered bytes. Identify what editorial or processing state remains visible to authorized operators.

## Related workflows

- Use [File sharing](file-sharing.md) for transfer and protected access, [Content publishing](content-publishing.md) for release visibility and [Learning](learning.md) when playback contributes to a separate completion rule.

- YouTube Help “Upload YouTube videos” and “Low video quality after upload” describe upload visibility and the availability of higher qualities during processing.

## Acceptance cases

- An upload finishes while higher-quality processing continues. Show playable renditions and the actual pending work.
- Replace a source during processing. Late results cannot supply variants for the new revision.
- Revoke a viewer's access and check playback requests, previews and issued references against the agreed rule.
