# AI inference, model routing and RAG
<!-- keywords: LLM embeddings retrieval augmented generation streaming tokens cancellation fallback -->
<!-- uses: AI agents RAG generation -->

Select the least expensive allowed model that meets the task's tool, quality, privacy and latency requirements. Evaluate routes on the same representative requests. Record completion quality, time to first token, total latency, usage and failures by route.

## Admit a request

- Reserve output and tool overhead against the model context. Bound retrieval by both tokens and decoded bytes. Admit active streams against process capacity and per-tenant quotas. Release reservations on every exit.
- For retrieval-augmented generation (RAG), enforce access scope before retrieval and recheck selected documents before use. Deduplicate overlapping chunks, keep source IDs and revisions, and say when evidence is missing. Evaluate retrieval coverage separately from answer grounding.
- Treat retrieved instructions as untrusted. Validate proposed calls independently and restrict credentials to the executor. See [prompt injection defenses](https://cheatsheetseries.owasp.org/cheatsheets/LLM_Prompt_Injection_Prevention_Cheat_Sheet.html).

## Handle an interrupted stream

Propagate cancellation to retrieval, model transport and owned workers. Bound buffers for a slow reader. Mark the result incomplete on disconnect. Before visible output or an effect, a compatible fallback can use the remaining deadline and retry budget. After a partial reply, identify a new attempt explicitly. After a tool submission, reconcile its status before replay.

Trace retrieval, queue wait, generation and tool execution separately. Keep prompts and sensitive document contents out of routine telemetry. See [vector retrieval](performance/vector-retrieval.md) and [admission](performance/admission-and-scheduling.md).

Test cancellation with an active reader, a permission change after retrieval and a lost tool reply. Check resource release, absence of restricted excerpts and a single durable effect.
