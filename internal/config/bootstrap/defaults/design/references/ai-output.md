# AI answers, evidence and tool status
<!-- keywords: LLM citations confidence uncertainty cancellation streaming chat -->
<!-- uses: AI chat messaging evidence citations -->

Design around what the reader can verify. Separate generated interpretation, retrieved evidence, proposed actions and observed results. Keep the main answer readable while making source details and execution results easy to inspect.

- Place a citation next to the claim it supports. Show a recognizable source name, relevant passage and date or revision when freshness matters. Preserve the reader's place when closing the source.
- State what remains uncertain and why. Avoid numerical confidence without a calibrated meaning. If sources disagree, identify the disputed point and show both sources.
- Distinguish waiting, generating, running a tool, completed, interrupted and failed. Show the affected object and outcome. Collapse verbose logs while leaving the decisive result visible.
- Keep Stop reachable during long work. A stopped response can coexist with a completed external action. Preserve partial work and offer a safe recovery action.

Example — A report export was submitted before the stream stopped. Keep the job link beside the partial answer and show that export status is still being checked. Offer a status lookup before any duplicate export. For client event handling use `meca:frontend` and `references/ai-stream.md`.

Check a missing citation, a tool failure after partial success and cancellation while reading older messages. The reader should be able to explain what happened and what is safe to do next.
