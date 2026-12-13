# Reporting, dashboards and analysis
<!-- uses: analytics charts reporting workflow -->

- Use this when people inspect metrics, change scope, drill into records and share a result. Start from the decision and the data needed to support it.

## Main flow

1. Open a view and show the metric, time range, unit, source scope and applicable freshness. Explain the comparison period or grouping where needed.
2. Change filters and render results for the accepted query. Keep retained results associated with the query that produced them while an update is pending.
3. Inspect records or export using the declared scope. Distinguish a displayed page, all matches and a snapshot used for reconciliation.
4. Handle no matches, unavailable data and failures. Offer the next supported action and preserve the meaning of an unknown measurement.

## Implementation boundaries

- Define metrics from actual dimensions, units, aggregation and denominator. Bind intervals to the relevant time zone and boundary semantics.
- Apply row and column access in the underlying query, drill-down and export. Account for the exposure of derived results when access is restricted.
- For consistent comparisons, name the dataset or revision and define acceptable staleness across cards. Measure costly reads before adding preaggregation or caching.
- Keep applied scope, pending query and results correlated. Reject stale results after a scope, unit or date range change.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Metric definition | Preserve units, period, aggregation and denominator with the view. | Make similarly named cards silently measure different populations. |
| Query state | Show applied scope and retain it with any data still displayed during refresh. | Relabel old results with pending filters. |
| Missing data | Explain partial, delayed, unavailable, no matches and actual zero as applicable. | Fill every absence with a zero or misleading trend. |
| Drill-down | Apply actual permissions and show the scope of underlying records. | Expose restricted detail through a graph click or export. |
| Export | Use the requested scope and explain snapshot or freshness where needed. | Export only the current page when the action promises all matches. |
| Optimization | Measure the expensive path and define what invalidates reused results. | Cache sensitive totals across user, scope or definition changes without a current access check. |

## Tradeoffs

### What should happen when cards update separately?

- Show meaningful card-level status. If the task needs a consistent comparison, use a shared dataset snapshot or wait for results that correspond to the same accepted scope. For retained values, show the query or freshness that produced them.

### Which time zone governs a period?

- Choose the organization's reporting zone, the viewer's zone or another explicit definition according to the metric. Use the same boundary for cards, drill-down and export. Exercise the end of a day and offset changes for relevant reports.

### What does export include?

- State whether the action exports visible rows, selected IDs or all matches. Capture its scope and revision when needed. Recheck authorization before generating or delivering it and expose a supported state for long-running exports.

### When is a rollup worth adding?

- Establish the cost of the actual query and the acceptable delay for the decision. A rollup earns its place when repeated work is expensive and the team can explain freshness, scope, repair and removal. Verify the aggregate against representative underlying records.

## Related workflows

- Use [Forms](forms.md) for versioned responses, [Administrative workspace](admin-workspace.md) for permission and bulk scope, and [Offline fieldwork](offline-fieldwork.md) for queued and accepted records.

- Metabase Documentation “Dashboard filters” describes connecting filters to dashboard cards.

## Acceptance cases

- Change the report range twice while a slow query runs. The final view and export use the intended scope.
- Compare an actual zero with empty, missing and delayed data. The displayed states preserve their meaning.
- Remove access and verify dashboard cards, drill-down and requested exports against current permissions.
