# AI streaming and long conversations
<!-- keywords: LLM Markdown replay citations cancellation -->
<!-- uses: AI chat citations Markdown -->

Separate transport events from the rendered message. Give each attempt a conversation ID, response ID and sequence. Retain the last accepted cursor. Reconnect from it, ignore duplicates and fetch authoritative history on a gap.

1. Append ordered deltas to the active draft. Coalesce visible updates while preserving cancellation, tool outcomes and terminal events. Stop accumulating hidden render work.
2. Parse only changed blocks when safe. An unfinished code fence or later link definition can change interpretation. Fall back to a full parse when dependencies are unclear. Apply [content safety](content-safety.md) on every path.
3. Keep completed text until durable history confirms the same response. Replace the draft once. After cancellation, distinguish partial output from a completed answer and reconcile outstanding external effects.
4. Preserve the reader's anchor when older messages load. Pause automatic following after manual scroll. Offer return to latest. Announce meaningful status changes instead of every token.

## Exercise a reconnect

Disconnect during a code block, resume with one duplicated event, then switch conversations before completion. Check a single final block, stable citation targets, no cross-conversation content and released readers. Profile a long thread using [interaction latency](performance.md) before adding virtualization.
