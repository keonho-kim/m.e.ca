# Customer support and ticket queues
<!-- uses: support tickets communication workflow -->

- Use this when a request needs intake, assignment, communication and a recorded outcome. Trace a request from the originating channel to the customer-facing and operator-facing views.

## Main flow

1. Receive a request, confirm the requester and create or identify the ticket. Show receipt according to the channel and known outcome.
2. Assign an eligible operator or group and show the current status. Keep ownership and queue filters understandable during reassignment.
3. Select the response audience before sending. A public reply reaches the requester according to the channel. An internal note remains available to eligible staff.
4. Resolve the ticket with a meaningful outcome. Handle follow-up and reopen according to the product's rule for the ticket's state and originating channel.

## Implementation boundaries

- Keep ticket identity, requester, assignee or queue, status and message visibility explicit. Use the current access policy when accepting a send or assignment.
- Version assignment and status updates or apply a documented conflict rule. Track duplicate inbound events with stable channel identities where a retrying channel exists.
- Keep message persistence, external delivery and ticket resolution observable as separate outcomes when the channel can fail.
- Scope attachments, searches, exports, notifications and threaded history to the message's audience. If the workflow has deadlines, define the clock and which transitions affect it.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Reply visibility | Label the audience before sending and carry it through attachments, search, exports and delivery. | Treat a staff-only note as public because it shares the ticket's composer. |
| Intake | Record stable inbound identity and verify which ticket and requester it belongs to. | Merge requests solely by a similar title or unverified sender text. |
| Assignment | Validate eligibility and handle concurrent reassignment with a visible result. | Show the queue operator a previous assignee as confirmed after a conflict. |
| Send failure | Preserve the draft or accepted reply and identify whether sending can be retried safely. | Resend a customer-facing message and close the ticket on every timeout. |
| Resolution | Use an explicit status transition and provide a usable route for the permitted follow-up. | Infer resolution from a sent message or a read receipt. |
| Metrics | Use an agreed clock and define pauses, owner and eligible states when reporting service deadlines. | Present an unsupported deadline as a guarantee. |

## Tradeoffs

### What should an outbound timeout show?

- First establish whether the reply was saved, whether delivery was acknowledged, and whether the ticket's status changed. If saved with uncertain delivery, expose that state and reconcile with the channel's operation identity before attempting another send. Keep the ticket status aligned with the acknowledged transition.

### When should a reply reopen a resolved ticket?

- Choose the rule according to the product's retention and support workflow. A valid follow-up may reopen the existing ticket or create a linked one. Match incoming replies using verified channel correspondence and current permissions. Tell the requester where continued work will appear.

### Who should see a note's attachment?

- Use the audience of the specific message. Resolve authorization when listing, rendering previews, downloading and exporting. If a moderator changes visibility, make the effect on earlier links and delivered previews explicit in the product's supported scope.

### How should two operators claim one request?

- Make the accepted claim conditional on the current assignment or version. Return the current owner to the losing operator and preserve their draft or work context. A routing or reassignment rule can supersede a claim only through the same ownership contract.

## Related workflows

- Use [Messenger](messenger.md) for reply ordering and retry handling. Use [File sharing](file-sharing.md) for protected attachments and [Project work](project-management.md) for an issue handed to another team.

- Zendesk Help “Adding comments to tickets” describes choosing between Public reply and Internal note.

## Acceptance cases

- A staff member adds an internal note with an attachment. The requester cannot read it through exports, email previews or download routes.
- The same inbound event arrives twice during reassignment. The ticket records one event and a permitted assignee.
- A customer replies to a resolved ticket. The selected reopen or follow-up rule is applied and visible.
