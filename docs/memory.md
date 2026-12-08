# Saved memory and working context

MECA keeps selected conversation context in RAM and preserves original records in SQLite. The model can retrieve saved evidence and release completed Code Mode result bodies; the engine enforces admission, compaction, persistence and cleanup.

- [Runtime](runtime.md) · [Compaction settings](configuration.md#prompts-and-compaction) · [Storage and upgrades](configuration.md#session-storage-and-restoration).

## State and ownership

| State | Owner and lifetime |
| --- | --- |
| Original messages, tool results and observations | Session SQLite database; retained after context release and compaction |
| Working context | One execution's selected messages, instructions and immutable projections |
| Compaction summary | Persisted summary with a committed source boundary; combined with newer original history |
| Memory search index | Disposable per-session `.db.memory-index` file; caught up to a frozen committed timeline head |
| Search excerpts and passage reads | Bounded tool results; original source sequence and byte coordinates remain available |
| Context/reply/payload reservations | Process-owned budgets with execution/read-owned release |

Retrieval and compaction have separate projections. Retrieval uses original user, assistant and tool-result text, including tool JSON envelopes. Compaction may select a concise tool excerpt. Event sources use their stored observation projection. Transient observations, Thinking and another participant's private conversation are excluded from search.

Saved records are historical evidence. A search result does not grant approval or establish the current contents of a project file. File browsing and WebUI conversation search have separate APIs and presentation rules.

## Request sequence

1. Restore the committed compaction boundary and successful context-release records.
2. Select required original messages and replace released result bodies before large payload hydration.
3. Reserve context capacity, preserve native call/result groups and build the model request.
4. Execute requested memory or context tools through the ordinary Code Mode validation, policy and persistence path.
5. Commit a successful release before changing the execution's active projection.
6. Recheck context/output budgets at the next model boundary; compact when required.
7. Close execution/read reservations and temporary projections on completion, failure or cancellation.

Search and context release do not generate an additional model decision themselves. They use storage and deterministic transformations inside the requesting model's Code Mode call. Compaction generates a summary and consumes the shared model-call/time budget.

## Search saved evidence

```javascript
return await tools.search_memory({query: "storage decision", limit: 5});
```

| Input or result | Contract |
| --- | --- |
| `query` | UTF-8 input at most 256 bytes, nonempty after trimming |
| `limit` | 1–20 matches; default 10 |
| `cursor` | Omit for newest passages; use the returned value for the next candidate page |
| `matches` | Source `sequence`, original UTF-8 byte `offset`, `role` and redacted `excerpt` |
| `complete` | True only when there is no continuation cursor |

- Candidate passages are ordered newest first. The index uses overlapping 16KiB passages and substring verification; overlapping passages can identify the same source position.
- Queries shorter than three Unicode characters scan bounded metadata pages instead of using the trigram index. An empty page can still have a continuation cursor; continue until `complete`.
- Each call examines at most 64 candidates. It groups candidates from the same large source into one verified stream and returns excerpts of at most 512 original bytes before redaction.
- Coordinates refer to source text after leading/trailing whitespace trimming. Matching retains original byte positions during case-insensitive comparison.
- Index catch-up and reads use the canonical committed timeline. Concurrent indexing cannot introduce records beyond the search's frozen head.
- Syntax, digest, source-coordinate, cancellation or masking failure discards provisional results. Retrying a read does not replay a tool effect.

## Read a source passage

```javascript
return await tools.read_memory({sequence: 42, offset: 1024, limit: 4096});
```

| Input or result | Contract |
| --- | --- |
| `sequence` | Positive source sequence from the current session |
| `offset` | Original UTF-8 byte boundary; default zero |
| `limit` | 1–32768 original bytes; default 4096 |
| Result | `sequence`, `role`, `text`, `offset`, and `next` when more source remains |

Use the match offset to read near a search result and the returned `next` to continue. An offset inside a UTF-8 character or outside the source fails. A limit too small for the next complete character fails with an actionable error. Redaction can change returned text length; never calculate the next source offset from displayed text.

## Inspect current resources

```javascript
return await tools.context_status({});
```

| Observation | Meaning |
| --- | --- |
| `context_bytes` / `context_limit_bytes` | Current projected context accounting and the request's configured byte limit |
| `context_window_tokens` | Effective model context window when known |
| `process_rss_bytes` | Measured MECA process resident memory when supported |
| `elapsed_millis` / `time_remaining_millis` | Request timing snapshot |
| `model_calls_remaining` | Remaining request calls, capped by unspent shared calls in Team mode |
| `team_model_calls_available_now` | Team calls excluding pending reservations |
| `cumulative_usage` | Reported usage/cost when available; missing values remain unknown |
| `releasable` | At most 16 largest eligible Code Mode result IDs and body-byte counts |

These values describe separate resources and can change before another operation is admitted. Model tokens, context bytes, process RSS and logical reservations are not interchangeable.

## Release completed result bodies

```javascript
return await tools.release_context({message_ids: ["message-id-from-context-status"]});
```

- Eligible records are saved `codemode` tool results larger than 4096 bytes, with a valid message ID, no images and no transient-observation flag.
- Submit 1–16 distinct IDs. Preparation rechecks eligibility against active messages; stale or duplicate IDs fail.
- The successful operation and release IDs commit together. Only then does the runtime replace selected bodies with source markers and invalidate their old context projections.
- Native call/result relationships, active instructions and the stored originals remain available. Release affects future model input; it does not rewrite the original transcript.
- Resumption applies releases after the active compaction boundary before restoring large bodies. Failure or cancellation before commit preserves the previous working view; a committed release remains authoritative during later cancellation.

## Large records and small-RAM operation

Eligible local user, assistant and tool messages of at least 1MiB stream from verified stored payloads. Supported direct codecs and bounded same-database compositions retain only requested windows and credential lookaround. Complete JSON grammar, length and digest checks finish before returning a passage; composed sources also verify referenced leaves.

- One source is read once per candidate group, including all bytes needed to authenticate it. Read latency therefore still grows with original size.
- Search/read windows reserve capacity before allocation and return it on all exit paths. Returned excerpts own their bytes instead of retaining a large source buffer.
- Raw JSON validation uses fixed scratch and a nesting limit matching `encoding/json`; a single long string or number does not require materializing that token.
- Large event projections, Team provenance references and unsupported streaming representations retain their admitted restoration path. Insufficient capacity returns an error before large hydration.
- Accepted writes still prepare and pack complete records. Streaming retrieval does not remove write-time transformation costs.

Process admission ceilings are shared across simultaneous requests and peers:

| Ledger | Current ceiling | Owner |
| --- | ---: | --- |
| Retained/projected model context | 1GiB | [Context reservations](../internal/processmemory/context.go) |
| Growing replies | 256MiB | [Reply reservations](../internal/processmemory/reply.go) |
| Payload reads and transformations | 512MiB | [Payload reservations](../internal/processmemory/payload.go) |
| Image/decode work | 768MiB | [Decode admission](../internal/processmemory/transient.go) |

These are logical admission ceilings, allocated on demand. They neither preallocate that memory nor set a total process RSS limit. Releasing a ledger reservation permits reuse; the Go runtime and operating system decide when physical pages leave RSS. Per-request acceptance and token limits remain in [configuration](configuration.md#body-limits).

## Index lifecycle and Team scope

- The private search sidecar is opened for one search, permissioned to `0600`, updated transactionally and closed afterward. Session deletion removes its sidecar too.
- Cache format is independent of the canonical session schema. Unversioned indexes rebuild atomically from saved sources; unknown formats, corrupt offsets and invalid watermarks fail explicitly.
- `meca upgrade` owns canonical session migrations. Ordinary session open preserves unsupported originals and reports the required maintenance; rebuilding a derived index does not migrate the original database.
- Each Team participant has a private index and working context. Received public evidence resolves through shared-room provenance. Participants can contend on that shared database connection and on process admission budgets.
- [Team budgets](team.md#resource-management) · [Storage implementation](optimization-strategies.md#conversation-storage-and-sqlite) · [Verification procedures](development.md#memory-and-storage-verification).
