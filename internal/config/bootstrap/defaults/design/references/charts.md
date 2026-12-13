# Data visualization and accessible charts
<!-- keywords: dashboard axes bar line scatter plot color blindness legend -->
<!-- uses: dashboard analytics reporting metrics realtime monitoring -->

Name the comparison a reader must make and the action it informs. Include the measure, unit, denominator, time range and source. A short table can answer an exact lookup more quickly than a chart.

| Question | Start with | Guard against |
| --- | --- | --- |
| Which categories differ most? | Sorted bars with a common zero baseline | A truncated baseline exaggerating small differences |
| When did the trend change? | Lines over actual time intervals | Connecting missing values or mixing time zones |
| Are two measures related? | Scatter plot with labeled axes | Overlapping marks and implied causation |
| What makes up a total? | Stacked bars with a stable order | Comparing interior segments without a common baseline |

## Design for interpretation

Label series directly where space permits. Pair color with markers, dashes, patterns or labels. Check in grayscale and under color vision deficiencies. Use a distinct representation for missing data and for zero. Label estimates and uncertainty ranges with their meaning.

For a dashboard comparing two services, prefer aligned small multiples with a shared scale over unrelated dual axes. On a narrow panel reduce tick frequency before hiding units or clipping extremes. Keep key observations available without hover. Provide a text summary and an accessible table or [equivalent details](https://www.w3.org/WAI/tutorials/images/complex/).

Ask a reader to identify the largest change, its period and an unavailable value using only the narrow view. Resolve ambiguous labels before adding decoration.
