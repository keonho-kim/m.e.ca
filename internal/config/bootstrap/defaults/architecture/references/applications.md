# Workflow examples for technical decisions
<!-- uses: workflow examples -->

Use these examples to check an existing design against a concrete user action. For a product analogy, identify the technical constraint first. Read only the relevant example when it helps verify that constraint.

| Constraint | Technical guide |
| --- | --- |
| One recipient, independent consumers or durable replay | [Messaging](messaging.md) |
| Incremental delivery, variable payloads or slow readers | [Streaming](streaming.md) |
| Many recipients, aggregation or hot keys | [Fan-out](fan-out.md) |
| Disconnected changes and conflicts | [Local-first sync](local-first.md) |
| Shared work, algorithm cost or reuse | [Execution](execution.md), [algorithms](algorithms.md), [caching](caching.md) |

## Examples by user action

| User task | Observable service element to study | App guide |
| --- | --- | --- |
| Exchange messages and reply in context | Slack groups replies into threads around messages | [Messenger](applications/messenger.md) |
| Publish a topic, discuss it or answer a question | GitHub Discussions offers Q&A categories with accepted answers | [Forum and Q&A](applications/forum.md) |
| Follow people and publish to an audience | Mastodon lets authors choose a post's visibility | [Social feed](applications/social-feed.md) |
| Track, assign and move work through stages | Trello cards can move within and between lists | [Project and Kanban](applications/project-management.md) |
| Receive, resolve and follow up on a support request | Zendesk tickets expose public replies and internal notes as distinct actions | [Customer support](applications/customer-support.md) |
| Edit, review and recover a shared document | Google Docs exposes version history and restoration | [Collaborative documents](applications/collaborative-docs.md) |
| Organize files and grant access to other people | Google Drive exposes file access roles such as Viewer and Editor | [File sharing](applications/file-sharing.md) |
| Collect structured responses with conditional questions | Google Forms can route respondents to a section based on an answer | [Forms and intake](applications/forms.md) |
| Arrange repeated events and invite participants | Google Calendar supports updating one occurrence of a repeating event | [Calendar and events](applications/calendar.md) |
| Study material, submit attempts and view progress | Moodle Quiz exposes attempt limits and grading choices | [Learning and quizzes](applications/learning.md) |
| Buy, fulfill, cancel or return specific goods | Shopify supports partial fulfillment of an order | [Commerce and marketplace](applications/commerce.md) |
| Explore indicators and export a scoped result | Metabase dashboard filters connect to selected cards | [Reporting and dashboards](applications/reporting.md) |
| Upload, process, publish and play media | YouTube exposes processing and visibility during the upload workflow | [Media](applications/media.md) |
| Capture observations and send them after reconnection | ODK Collect distinguishes drafts, finalized forms and sent submissions | [Offline fieldwork](applications/offline-fieldwork.md) |
| Converse with an assistant and supervise work | MECA presents streamed responses, tool execution and request cancellation | [AI conversation and tasks](applications/ai-workspace.md) |
| Operate records, member roles and approvals within an organization | GitHub organizations and repositories expose different access roles | [Administrative workspace](applications/admin-workspace.md) |
| Select and confirm a scarce appointment | Google Calendar appointment schedules expose a shareable booking page | [Booking](applications/booking.md) |
| Prepare drafts, publish revisions and restore earlier content | WordPress exposes post revision comparison and restoration | [Content publishing](applications/content-publishing.md) |

## Combining responsibilities

- **Slack connects conversation and work tracking.** Messages can become Lists items, and each item can have its own thread. Give the linked work item its own completion state and permissions.
- **GitHub Discussions can create an issue from a discussion.** Track the issue independently and retain the connection for users with access to both records.
- **Processing and publication have separate lifecycles.** Model playable renditions and publication visibility explicitly. Preserve both decisions through retries.
- **ODK Collect combines structured intake with offline submission.** Bind answers to the form version and track which records were finalized locally or sent.

## Worked use cases

- **Community events.** Use the [Forum guide](applications/forum.md) for the discussion, [Calendar](applications/calendar.md) for occurrence times, and [Booking](applications/booking.md) for capacity. Point the discussion at the occurrence and keep the reservation as the authority for a seat. Verify simultaneous requests for the last seat and cancellation of the shared occurrence.

- **Support portal with attachments.** Use [Customer support](applications/customer-support.md) for ticket visibility, [Messenger](applications/messenger.md) for pending and retried delivery where relevant, and [File sharing](applications/file-sharing.md) for protected files. Bind each attachment to the reply or note it belongs to. After permission changes, verify both direct downloads and previously generated previews.

- **Offline inspection and reporting.** Use [Offline fieldwork](applications/offline-fieldwork.md) for the local queue, [Forms](applications/forms.md) for validation, and [Reporting](applications/reporting.md) for the accepted dataset. Show queued capture on the device. Count the accepted revision once when a reconnect or retry repeats the submission.

## Verify the requested workflow

- Record the relevant actors, affected records, accepted outcome, visible feedback and recovery. Derive acceptance cases from the applicable boundaries and run the checks available in the target project. For design or review work, describe the proposed verification and keep the findings within the requested scope.
