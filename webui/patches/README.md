# Runtime patches

Bun applies the exact versions in `package.json` → `patchedDependencies` during frozen installs, including installs with lifecycle scripts disabled. The application adapters and tests own the consumer contracts; the patches cover the required package behavior.

## Code editor

- `react-simple-code-editor@0.14.1.patch` selects the published TSX as its ESM entry. It admits text before recording changes, groups IME composition into one undo operation, exposes an explicit history-group boundary and provides a fixed-height native textarea without a duplicate `pre` for large documents. Typing and Enter inspect the current line; bulk beforeinput and paste use one selection replacement. Undo metadata is capped at 100 records.

- The application owns UTF-8 admission, undo-text budgets and deferred Astryx highlighting. Preview reads leave undo history intact. Constant CSS is a style text child and source highlighting is React text; edited document content does not enter an HTML sink.

- Contracts: `e2e/files/editor.spec.ts`, `e2e/files/editor-boundaries.spec.ts` and `e2e/access/browser-policy.cross.spec.ts`.

## Streaming Markdown

- `@astryxdesign%2Fcore@0.7.23.patch` separates Astryx incremental parsing (`isStreaming`) from character reveal (`isRevealing`). The animation frame stops when text catches up. Resuming reveal after an instant catch-up or a reduced-motion change preserves the displayed prefix. `onRevealComplete(text)` reports when character reveal catches up with the current source, including instant and reduced-motion presentation; incremental Markdown syntax still needs finalization. Source, published runtime and declarations carry the same contract.

- The application uses Astryx's parser and AST transform plugin. Once meaningful answer content arrives and reasoning reveal catches up, the message row finalizes reasoning parsing and releases the answer in the same commit. Manually closed reasoning releases the wait; once an answer has started it reopens as finalized Markdown. Covered-content projection belongs to the workspace presentation model; a second parser or an unsupported AST-input prop is not part of this adapter.

- The parser builder is created only for live content. Finalization reuses settled built-in nodes and parses the raw tail without streaming-only structural trimming, preserving empty list items, literal table candidates and source positions. Syntax extensions receive a full final parse because their settled nodes can depend on the final flag. Completion releases the builder and keeps the immutable result; parser-affecting option changes invalidate document-global state. Canonical parsing does not eagerly build the separate legacy node projection.

- Contracts: `src/shared/ui/markdown/parser-finalization.test.ts`, `e2e/chat/thinking-presentation.cross.spec.ts`, `e2e/chat/resource-budgets.cross.spec.ts` and `e2e/appearance/presentation-budget.spec.ts`.

## Chat scroll ownership

- The Astryx patch keeps the jump button hidden while automatic following is locked. Stream growth, virtual-history measurement and programmatic position changes do not imply reader intent. Upward wheel/keyboard input, touch movement and scrollbar dragging can release the lock; nested scrolling keeps its own input. An explicit `unlock()` pauses following through a late scrollend until downward input or a navigation action resumes it. The public layout context exposes the imperative follow state and navigation actions so the virtualizer disables competing corrections while following. Returning to the bottom clears the affordance, and unmount cancels pending animation frames and input listeners.

- The app's transcript focus handler calls `unlock()` through that context. Core knows no application classes or focus policy. Composer focus and portalled inspection dialogs do not trigger the transcript handler.

- While paused, the existing content resize notification updates the jump button when the current message grows; it does not create another observer or move the reader's position.

- Contracts: `e2e/chat/chat-stream-order.cross.spec.ts` and `e2e/chat/chat-focus-follow.cross.spec.ts`, including normal motion, focus, late scroll events and history handoff in Chromium, Firefox and WebKit.

## Maintenance boundaries

- Core, Neutral and CLI use the matching versions pinned in `package.json`. The Core patch supplies the streaming and scroll contracts above and preserves the upstream list bounds, table layout, link handling and prop diagnostics. The installed packages supply the remaining component behavior.

- Review and rebase each patch when changing its pinned package, then run the corresponding browser contracts. Preserve upstream licenses and include package source, runtime and declaration changes required by the published entry points.

- Keep the patch grouped by streaming-hook correctness, Markdown parsing/lifetime and scroll cooperation. Product decisions (reasoning/answer ordering, burst catch-up, page budgets and conversation navigation) belong to the application adapters. Preserve upstream grapheme handling and theme-aware reduced motion when rebasing hooks. Use the matching upstream TypeScript-to-JavaScript transform for their runtime: first verify that transforming pristine source reproduces the published file exactly, then transform the changed source. Avoid unrelated comment removal or reformatting in the distributed JavaScript.

- These are diffs against third-party files. Repository authored-file size and header rules apply to the adapters and tests; upstream files retain their package structure. Unified-diff blank context lines require a leading space, which `.gitattributes` preserves during Git whitespace checks.
