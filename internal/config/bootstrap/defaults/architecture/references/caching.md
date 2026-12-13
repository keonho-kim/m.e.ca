# Cache strategy and patterns
<!-- keywords: cache aside read through write through write behind TTL LRU LFU stampede -->
<!-- uses: catalog recommendations content delivery CDN -->

First remove redundant work, narrow the result and check the index or algorithm. Cache a repeatable result when saved work outweighs lookup, synchronization, invalidation and memory costs. Name the authority and state the maximum tolerated age for each result.

| Pattern | Use when | Failure to design for |
| --- | --- | --- |
| [Cache-aside](https://learn.microsoft.com/en-us/azure/architecture/patterns/cache-aside) | Callers can load and populate on a miss | A late fill can overwrite a newer invalidation |
| Read-through | One adapter can own keys and loads for every caller | Hidden I/O, slow loads and bypass paths |
| Write-through | Writes pass through one owner updating durable state and cache | Partial success across stores needs repair or invalidation |
| Write-behind | Delayed persistence is acceptable and updates can be replayed | Loss of buffered changes, reordering and backlog on shutdown |
| Write-around | Large write-once objects would displace hot reads | Old copies must still be invalidated |
| Stale-while-revalidate | Bounded stale display data is useful during refresh | A missed refresh must not extend the stale limit indefinitely |

## Place each copy deliberately

- Reuse within a request for repeated lookups at one revision. A process-local L1 reduces latency but multiplies memory and invalidation across replicas. Add a shared L2 only for measured reuse that offsets network and serialization costs.
- Compare a simple byte-bounded LRU with frequency-aware admission for scans or skew. Expiration controls freshness. Eviction controls capacity. Budget keys, values, metadata, decoded copies, in-flight loads and invalidation state.
- For 8 replicas with 64 MiB per L1, cached payloads alone can occupy 512 MiB. At 2,000 reads/s and a 95% hit rate the steady miss rate is 100/s. A cold start can send all 2,000/s to the authority. Plan admission for that failure.

Cache immutable video segments by revision at the edge. Apply viewer authorization independently. Give mutable catalog pages a freshness bound. Confirm billing and access revocation with the authority when a stale decision would violate the contract.

For concrete invalidation and overload control use `meca:backend` with `references/cache-operations.md`. For browser reuse use `meca:frontend` with `references/http-cache.md`.
