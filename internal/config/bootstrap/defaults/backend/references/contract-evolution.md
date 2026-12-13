# API contract evolution and versioning
<!-- keywords: compatibility deprecation breaking changes pagination -->
<!-- uses: public API integration upgrades -->

Start with a real consumer request, its decoded response and the next action it takes. Include generated clients, background jobs and stored messages. A change can preserve JSON types while changing meaning.

## Classify the change

| Proposed change | Check before shipping |
| --- | --- |
| Optional field | Can readers tolerate unknown fields? Does omission preserve the current default? |
| Extra enum value | Does an exhaustive client reject it or silently choose the wrong branch? |
| New default ordering or filter | Do existing cursors still represent the same query and stable tie-breaker? |
| Amounts changing from dollars to cents | Introduce an explicit unit or version. A successful integer parse can hide an incorrect charge. |

Follow the actual support contract. For controlled callers, update both sides together and remove obsolete formats. When independent consumers must coexist, publish the new contract, define a retirement date and identify active callers before withdrawing the old one. Keep one canonical business rule behind the supported representations.

## Exercise the cutover

- Replay representative input through each supported client. Compare defaults, authorization, errors and retry behavior as well as serialized data.
- Bind cursors and request fingerprints to their semantics. Reject an incompatible token explicitly. Preserve operation identity across retries during an upgrade.
- Measure failures by supported version. Verify retirement with caller evidence and document the replacement action in the error.

Use [API contracts](api/contracts.md) for request design and [AIP-180](https://google.aip.dev/180) for examples of source, wire and semantic compatibility.
