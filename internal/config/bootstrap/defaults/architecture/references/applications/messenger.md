# Messenger and team chat
<!-- uses: messaging chat conversations workflow -->

- Use this when people exchange messages in a direct conversation, group or channel. Begin with the ability to send, find and reply to a message in a conversation the person can access.

## Main flow

1. Open a conversation and load a bounded history around its latest or unread position. Keep earlier messages reachable without moving the person away from what they were reading.
2. Compose a message or a reply to a specific message. Show a pending entry during submission. Attach it to the stored message when the operation acknowledges its ID and ordering position.
3. Apply new, edited and removed messages by ID and revision. Bring the person to incoming messages according to their reading position and notification preferences.
4. Reconnect from the last accepted position. Reconcile pending sends with history and offer a retry when the send failed or its outcome needs checking.

## Implementation boundaries

- Separate message acceptance, delivery and read state when the product exposes all three. Preserve a stable send identity across a resend after a lost response.
- Decide who can read old history after joining and which views remain available after leaving. Apply current membership at send, history, search, attachment and notification delivery.
- Bind reply, edit or removal from a contextual menu to the invoked message ID. Use the same permissions and result semantics as the visible action. If eligibility changes before activation, report the actual result for that message.
- Keep the account or recipient's read position scoped to the correct conversation and thread. Give typing and presence explicit expiry when those signals are part of the task.
- Choose the message retention, edit and removal policy together with quote and reply behavior. Remove derived previews in scope when access or content changes.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Send acknowledgement | Keep the draft and the pending entry until the accepted record or a recoverable failure is known. | Show sent after navigating away or after an animation ends. |
| Retry | Reuse the same send identity for the same attempt and check the recorded outcome. | Insert another visible message after every timeout. |
| Ordering | Use a stable conversation order and a cursor tied to it. Preserve the reading anchor when older messages arrive. | Sort solely by device clocks or jump to the bottom on every update. |
| Read state | Define what advances the cursor and qualify it by account, thread and conversation as applicable. | Mark a hidden page or an unopened thread read just because a frame arrived. |
| Notifications | Resolve the recipient and channel using current membership and notification preferences. | Deliver restricted text in a notification preview after access is removed. |
| Reconnect and edits | Apply each acknowledged revision at most once and reconcile pending data with accepted history. | Allow a late history page to undo a newer edit or put a removed message back. |

## Tradeoffs

### What should happen after a send times out?

- Keep the original text and its send identity. Ask for the outcome or retry through the same idempotent operation when supported. Once a stored message is found, replace the provisional entry with that record. An unknown outcome stays visible until it is resolved or the user leaves that workflow.

### What orders messages across devices?

- Use a service-assigned position scoped to the conversation, or another stable order with a tie breaker. A local timestamp can show when composition occurred. Confirmed history and subscription events use the same logical ordering and deduplication rules. A gap prompts a bounded history fetch when the transport can miss events.

### When should a read cursor advance?

- Choose explicit marking or a reach point in visible content, depending on the experience. Share the cursor across devices when it represents the account. Reject a stale cursor update that would rewind it. Implement an explicit mark-unread action with its own semantics if the product supports reversing the indicator.

### How does an attachment affect completion?

- Choose whether a message can post while its attachment processes. If allowed, expose the attachment's own pending or failed state. If the attachment is required, retain the message draft until upload and eligibility checks finish. In either case, resolve file access through the message's visibility when opening it.

## Related workflows

- Use [File sharing](file-sharing.md) for upload and protected downloads. Use [Project management](project-management.md) when a message can create a work item with its own assignee and completion state.

- Slack Help describes replies grouped around a message in “Use threads to organize discussions”. “Use lists in Slack” describes adding messages to a list and item-specific discussion threads.

## Acceptance cases

- A send succeeds and its response is lost. A retry reconciles with the same message.
- Reconnect returns overlapping history and edits. Each message appears once with current content.
- A former member opens a saved route or attachment reference. Access follows the current membership policy.
- Open actions for one message while new messages arrive. Activation affects the intended message and follows its current edit or removal policy.
