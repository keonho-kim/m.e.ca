# Browser caching and offline delivery
<!-- keywords: HTTP cache ETag Cache Control service worker offline network first stale while revalidate -->
<!-- uses: offline assets static content deployment -->

Name each copy of a response and its owner. The HTTP cache follows response directives. A service worker can implement an explicit storage policy. The application query cache manages current UI data. Invalidation at one layer may leave another copy intact.

## Start with HTTP semantics

- Use long-lived immutable caching for fingerprinted static assets that never change at an existing URL. Keep the HTML entry point revalidatable so it can discover the current asset set.
- Use validators such as ETag for revalidation of mutable representations. [HTTP caching](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Caching) distinguishes revalidation before reuse with `no-cache` from preventing storage with `no-store`. Mark viewer-specific responses private as required. Treat authentication and authorization separately.
- Include representation dimensions in the cache key and set appropriate Vary headers. Verify that a shared intermediary cannot serve one account's result to another.

## Add offline storage only for a defined task

A cache-first strategy fits versioned assets. Network-first with a bounded timeout fits a public catalog with a clearly labeled offline copy. Stale-while-revalidate fits data that may be briefly old. Keep access decisions, checkout and private responses out of general offline caches.

A service worker must explicitly manage eligible requests, capacity, expiry, version cleanup and sign-out. Preserve assets required by still-open clients during upgrades. Expect eviction or denied storage and retain an online path. Queue a mutation only with a durable identity and reconciliation contract.

Load a stale tab after deployment, go offline during refresh and sign in as a different account. Verify asset compatibility, visible freshness, no stale private data and no repeated write. See [query caching](cache.md).
