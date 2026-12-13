# Interaction latency and loading performance
<!-- keywords: INP LCP CLS Core Web Vitals critical rendering path layout thrashing bfcache long tasks -->
<!-- uses: large lists slow pages mobile -->

Identify the slow interaction or unstable region with a browser trace. Compare the same route, device, network and data size. Distinguish a cold visit from a warm return.

## INP and main-thread work

For [Interaction to Next Paint](https://web.dev/articles/optimize-inp), separate time waiting for the main thread, event processing and presentation delay. Find the long task, handler or layout responsible. A fast handler can still wait behind unrelated parsing.

- Acknowledge input immediately. Break up nonurgent parsing and defer unseen work. Move CPU work to a worker only if transfer and synchronization cost less than the saved blocking time.
- Batch geometry reads before writes to avoid forced layouts. Window long lists with stable identities and preserve focus, selection and scroll anchors. Release listeners and observers when the view closes.

## LCP and CLS

Trace the largest contentful element to resource discovery, download and render. Keep the main image discoverable in initial markup with a suitable source size. Avoid lazy loading the likely LCP image. Split optional readers away from the critical rendering path. Check for a new request waterfall.

Reserve media dimensions and match fallback font metrics to reduce cumulative layout shift. Locate the element that first changed geometry. Check loading, error and replacement states under slow delivery.

## Return navigation

Use browser back and forward navigation. On a persisted pageshow from the back/forward cache (bfcache), reconcile stale records and resume suspended resources once. Confirm a single active subscription and a preserved scroll position. Compare the trace after the change with the original interaction.
