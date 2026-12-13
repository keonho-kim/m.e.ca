# Streaming, incremental decoding and adaptive delivery
<!-- keywords: streaming fetch ReadableStream chunks incremental parsing buffering adaptive bitrate ABR HLS DASH -->
<!-- uses: large files video audio streaming Netflix YouTube live playback downloads exports -->

Choose the unit the client can consume independently. A transport chunk can end inside a UTF-8 character, a record or a compressed block. Establish a framing contract and a maximum decoded size before displaying partial data.

## Read a large or continuous response

1. Bind each request to a resource, revision and generation. Check status and expected representation before reading. Combine user cancellation with a deadline where supported. Keep a controller and a cleared timer as a fallback.
2. Consume the [response stream](https://developer.mozilla.org/en-US/docs/Web/API/Streams_API/Using_readable_streams) incrementally. For text, use a streaming decoder and flush at the end. Keep only an incomplete record between chunks. Reject oversized frames and define how a truncated final record is reported.
3. Wait for downstream capacity before reading more. Batch visual updates within a time and byte budget. Bound retained history separately. Give urgent errors and cancellation a prompt path. Avoid repeated concatenation or reparsing of the entire result.
4. On replacement or cancellation, stop the source, release the reader lock and revoke unused object URLs. Reject stale callbacks. For a resumable download validate revision and offset. For discrete events use [connection recovery](realtime.md).

For unsupported streaming paths, request a bounded page or a download link. Avoid silently buffering a multi-gigabyte response.

## Adapt a time-based stream

For audio or video, test actual codecs, manifest support, tracks and device restrictions. Prefer native playback when adequate. Consider an existing player backed by [Media Source Extensions](https://developer.mozilla.org/en-US/docs/Web/API/Media_Source_Extensions_API) when adaptive HLS or DASH support requires it. Offer a supported rendition or an actionable error.

Keep play intent separate from buffering, seeking, paused and ended states. Use throughput and buffer health to step down before stalls and require sustained headroom to step up. Limit retained segments and release the previous player when the source changes. Validate saved positions against the current revision and seekable window.

Reserve dimensions, expose controls and captions, and handle denied autoplay. Use a poster and limited preload for offscreen previews. Keep the primary visible content eager. Verify split characters, a slow sink, interrupted playback and switching resources mid-read. See [bounded rendering](windowed-collections.md).
