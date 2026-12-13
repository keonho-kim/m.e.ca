# Algorithmic optimization under a memory limit
<!-- keywords: computational complexity algorithm optimization top K heap prefix sums two pointers k way merge -->
<!-- uses: ranking analytics pagination reporting feeds -->

Write down the dominant operation, input distribution and correctness constraints. Count comparisons, bytes touched, temporary allocations and I/O per request. Include index construction and maintenance when comparing alternatives.

| Repeated work | Candidate and cost | Check |
| --- | --- | --- |
| Find the best K of N candidates | Keep a min-heap of size K in O(N log K) time and O(K) extra space, then sort the winners | Use a total order including a stable tie-breaker. Full sort may be simpler when K approaches N. |
| Merge F sorted author timelines | Hold one head per stream in a heap, then advance only the winner. Heapify in O(F), emit K in O(K log F) | Bound source reads and open cursors. Deleted or duplicate items increase candidates examined. |
| Join two sorted lists | Advance two pointers in O(N + M) plus emitted pairs | Define duplicate multiplicity. Include sorting costs for unsorted inputs. |
| Sum many immutable ranges | Build N + 1 prefix sums in O(N). Compute each half-open range as prefix[end] minus prefix[start] | Check accumulator overflow, empty ranges and update frequency. For frequent updates compare a Fenwick tree. |
| Recompute a trailing time window | Advance a queue and subtract expired values, amortized O(1) per ordered event for sums | Bound retained events by rate and window. Specify handling of late input. |

## Work one example through

To show the top 20 of a million scored items under a tight memory limit, stream bounded batches. Put the worst retained item at the heap root. Replace it only when the next eligible candidate ranks higher. Sort the final 20 with the identical comparator. Apply authorization before selection. A database with a matching ordering index may already return the required 20 with less data transfer.

Compare to a simple reference implementation on empty data, repeated scores, K larger than the input and skewed keys. Measure cold builds and steady updates separately. Include peak retained buffers and downstream fetches. Stop when the actual bottleneck moves elsewhere.

See [scheduling and streams](scheduling-and-streams.md), [range structures](ranges-and-edits.md) and [measurement](optimization.md).
