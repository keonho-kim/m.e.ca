# Circuit breaker and graceful degradation
<!-- keywords: resilience circuit breaker half open bulkhead fallback outage recovery retry -->
<!-- uses: outages payments recommendations external API -->

Use a [circuit breaker](https://learn.microsoft.com/en-us/azure/architecture/patterns/circuit-breaker) for a dependency that repeatedly fails or exceeds a deadline and would otherwise exhaust capacity. A timeout bounds one call, a retry budget bounds extra attempts, and a bulkhead limits occupied resources. Each addresses a separate failure mode.

## Define the state transitions

| State | Admission | Transition |
| --- | --- | --- |
| Closed | Allow calls within the dependency limit | Open after sufficient observations and a sustained eligible failure or slow-call rate |
| Open | Fail fast or use a specified safe fallback | After a cooldown admit a limited number of probes |
| Half-open | Reserve probe slots atomically and reject excess traffic | Reopen on probe failure or close after the required successful sample |

Confirm shared pool saturation, queue delay or a synchronous call chain with traces before claiming a root cause. Key state by a bounded failure domain, such as service and operation. A failing recommendation endpoint should not disable billing. Count transport faults, relevant server errors and dependency timeouts according to the failure contract. Exclude local validation, caller cancellation and ordinary business declines. Specify how throttling affects admission.

## Make recovery safe

- Bound the rolling window. Set a minimum sample size and tune limits against traffic and the service objective. Use a monotonic clock for local elapsed time. Jitter probes across replicas.
- Protect state transitions briefly. Perform network I/O outside locks. Tag admitted work with a generation so an old completion cannot close a newer open circuit. Release probe capacity on every exit.
- Keep retries inside the original deadline. Stop on an open circuit. An uncertain payment requires reconciliation before retry.
- If a ranking dependency fails, serve an authorized chronological list. When access checks fail, withhold restricted items. Ensure the fallback has its own capacity ceiling.

Use an injected clock and a controlled dependency to exercise opening, fast rejection without a call, concurrent probes, failed recovery, a late result and successful recovery. Record state transitions, rejected work, fallback use and latency. See [resource budgets](operations/resilience.md).
