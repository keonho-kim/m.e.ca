# Release safety and rollback
<!-- keywords: rolling canary blue green feature flags SLO SLI error budget SBOM provenance signing -->
<!-- uses: releases deployment incident response -->

Choose the rollout by the cost of running two versions and the time required to reverse a failure.

- Rolling replacement limits spare capacity requirements. Check mixed-version reads, writes and queue formats.
- Blue-green delivery keeps a second environment ready for traffic switching. Reconcile writes and fence background jobs across both pools.
- A [canary](https://sre.google/workbook/canarying-releases/) exposes a small representative cohort. Compare with a concurrent control on similar traffic. Require enough observations to judge rare failures.
- A feature flag can separate activation from deployment. Give it an owner, safe default and removal condition. Verify both states while live.

## Set a stop rule before release

Define a service level indicator (SLI) such as successful checkouts divided by eligible attempts. A 99.9% objective (SLO) permits 100 failures per 100,000 eligible attempts over its window. Compare error budget consumption, tail latency, memory and backlog to the baseline. Pause expansion on missing telemetry or unexplained divergence. Roll back only when the recovery path is safe. If writes are incompatible, isolate the affected cohort and repair forward. Track delayed failures after an apparently successful response.

Build once and promote the same immutable digest. Associate a software bill of materials (SBOM) with that artifact. Verify the signature, expected builder, source revision and [provenance](https://slsa.dev/spec/v1.2/provenance) against release policy before promotion.

## Rehearse recovery

Before a destructive schema change, demonstrate that the recovery binary can read data written during rollout. If it cannot, delay removal or plan forward repair. Stop admission, drain in-flight work and verify resumed jobs keep their operation keys. Use [telemetry](operations/telemetry.md) and [recovery](operations/recovery.md) to confirm service health.
