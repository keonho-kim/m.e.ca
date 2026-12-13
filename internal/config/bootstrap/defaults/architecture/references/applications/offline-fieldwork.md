# Offline fieldwork and synchronization
<!-- uses: offline sync mobile workflow -->

- Use this when a person must capture or edit records without a reliable connection. Decide what can be completed locally, what must reach a service, and how the person knows the difference.

## Main flow

1. Prepare the device with the permitted form, records or map data needed offline. Track which version and workspace the device has.
2. Capture data and attachments with stable local identities. Acknowledge local persistence and show which records are still unsent.
3. Retry queued work on reconnection, binding it to the original actor, scope and attempt. Acknowledge accepted records individually and keep errors or eligible conflicts actionable.
4. Refresh the relevant views and remove local data according to the product's retention and resumption rules.

## Implementation boundaries

- Give local draft, finalized queue entry and accepted server record distinct outcomes. Preserve a stable identity through retries and mapping to the server's record.
- Re-evaluate authorization, version and required files at acceptance. Plan for an expired session, removed assignment or invalidated local schema.
- Keep queues and caches scoped by account and workspace. Define handling of unsent work when users switch accounts or a device cannot retain the data.
- Choose a conflict policy from the affected fields and their risks. Keep a route to inspect unresolved changes before retrying or discarding.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Status | Label local save, queued send, acknowledged sync and conflict by their actual state. | Call a locally finalized record synced. |
| Intent identity | Reuse the original operation identity and map the accepted record durably. | Create a new remote record for each reconnect. |
| Scope | Bind local records, cached data and sync requests to their actor and workspace. | Replay one account's queue under another account after login changes. |
| Verification | Apply current server authorization, schema and required-file checks on acceptance. | Trust an old local permission or form version to bypass current acceptance rules. |
| Conflict | Keep the useful local work and expose the actual cause and recovery path. | Overwrite conflicting changes based only on the device clock. |
| Storage | Bound local retention and cleanup according to the feature and data's sensitivity. | Leave sensitive drafts on a shared device without an explicit ownership and retention policy. |

## Tradeoffs

### Should a disconnected user be able to submit?

- If the feature supports offline capture, allow a locally finalized outcome and queue the durable attempt. Reserve the confirmed submission label for acceptance by the service. Show any field or attachment the user must supply before the record can be sent.

### How can a reconnect avoid duplicate records?

- Persist a stable operation identity, scoped to the actor and intended work. Keep or recover the service acknowledgement when a request times out. Resume after the last known outcome and retain the same identity when retrying eligible work.

### What if a device recorded more than one version of a form?

- Pin the capture to the version used. Choose which older versions the service accepts. For obsolete ones, preserve values that retain meaning and offer review or migration where supported. Keep unresolved records visible with their recovery path.

### What happens if two offline edits conflict?

- Decide what the product can merge safely. An append-only observation may coexist with others. A change to the same authoritative field can require review or a version check. Preserve both relevant values until the accepted result and any rejected work are understood.

## Related workflows

- Use [Forms](forms.md) for captured schema version and branch rules. Use [File sharing](file-sharing.md) for retryable media and [Reporting](reporting.md) for counting records after acceptance.

- ODK Docs “Helping data collectors take the right next step after filling a form” describes draft, finalized and sent forms in ODK Collect.

## Acceptance cases

- Restart the device after local save and retry during interrupted sync. The record remains recoverable and is accepted once.
- Change accounts with unsent work. A later sync uses the intended scope and a current authorization check.
- Submit a record with one failed required attachment and verify the visible server result follows the chosen completion rule.
