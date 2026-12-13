# Server rendering, SSR and hydration
<!-- keywords: CSR SSG streaming SSR server components RSC islands hydration mismatch -->
<!-- uses: publishing editorial search SEO -->

Choose delivery per route and interaction. Separate when HTML arrives, when data becomes available and when controls work. Inspect the existing framework before adding another rendering path.

| Route pressure | Candidate | Cost or boundary |
| --- | --- | --- |
| Private editor with most work after sign-in | Client-side rendering (CSR) | First usable view depends on script and data startup |
| Public page that changes at publication | Static generation (SSG) | Define invalidation and freshness for updates |
| Fresh request-specific content | Server-side rendering (SSR) | Isolate personalized responses and budget server work |
| Independent slow panels | Streaming SSR with stable fallbacks | Handle late failures after response headers are committed |
| Mostly static article with a few controls | Interactive islands | Coordinate shared state only where islands actually depend on it |

[Server Components](https://react.dev/reference/rsc/server-components) move eligible work out of the client bundle. They can run at build or request time. Keep browser APIs and interactive state on the client. Anything serialized into client props must be safe to disclose.

## Diagnose a hydration mismatch

1. Compare the delivered HTML with the first client render using the same data revision, locale, time zone and IDs. Check invalid nesting and browser corrections.
2. For a timestamp, render the same explicit zone or preformatted value on both sides. Enhance it with the browser's zone after hydration. Reserve enough space for the new label.
3. Delay scripts and one streamed panel. Confirm the main content remains readable, a pending submit cannot fire twice and a failed panel can recover independently.

Measure first content and first usable interaction together. Compare [rendering approaches](https://web.dev/articles/rendering-on-the-web) and [delivery](ui/loading/delivery.md).
