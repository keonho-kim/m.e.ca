# Resumable transfer, transformation and edge delivery
<!-- keywords: streaming multipart upload range requests checksum object storage CDN transcoding segmentation resume -->
<!-- uses: large files upload download video Netflix YouTube streaming exports CDN -->

Treat a large payload as a versioned object. Separate authorization, transfer, transformation and publication. Keep the request path independent of object size where possible.

## Accept bytes without retaining the whole object

1. Resolve scope, size limits and quota before allocation. Reserve for temporary files, decoded data and active buffers. Bound both part size and concurrent parts. Expire abandoned uploads.
2. Assign an upload ID scoped to the owner and expected revision. Record part number, length and digest. Accept duplicate parts only when their identity and bytes agree. Return the authoritative missing parts on resume.
3. Verify the complete size, ordering, integrity and expected format before publishing. Treat declared types and compressed lengths as untrusted. Stream into staging and atomically switch the visible reference when complete.
4. For background transforms, pass immutable references. Deduplicate by source revision, transformation settings and version. Fence expired workers and discard a completion for a superseded source.

## Resume an interrupted response

Use [HTTP ranges](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Range_requests) only with a stable representation. Keep the strong validator with the saved byte count. Request the remaining range with If-Range. Verify a 206 response starts at the expected offset. For a full 200 response restart from zero. On 416 reconcile length and revision before deciding whether the local copy is complete. Never append bytes from a different encoding or revision.

## Publish and distribute

Write immutable output pieces first and publish the versioned manifest last. This works for export shards, model weights, map tiles and encoded renditions. For adaptive media, validate aligned keyframes, timestamps, captions and referenced segments. A live window also needs continuous ingestion, bounded retention, discontinuity handling and origin failover.

Authorize manifest and individual objects independently. Cache immutable representations at the edge only when authorization precedes reuse. Bound mutable pointer staleness. Protect the origin against a burst of identical misses. Account for active readers and outstanding access handles during cleanup.

Interrupt a transfer, retry a part, replace the source during processing and fail publication after the last piece. Verify one visible complete revision and eventual removal of unreferenced data. See [files](api/files-and-integrations.md), [memory](performance/memory-and-io.md) and [cache operations](cache-operations.md).
