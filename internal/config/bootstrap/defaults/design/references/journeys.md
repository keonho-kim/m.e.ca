# Information architecture and recovery flows
<!-- keywords: onboarding navigation empty states errors hierarchy adaptive container -->
<!-- uses: onboarding navigation empty states errors -->

Start with the user's goal and name the objects they recognize. Group destinations by task and keep location, current selection and the next action visible. Separate persistent navigation from actions scoped to a single item.

## Plot the first and returning visits

| Situation | Explain | Offer |
| --- | --- | --- |
| No project yet | What creating one enables | A first action with a concrete example |
| No search results | Which filters narrowed the list | Edit or clear filters without losing the query |
| Access unavailable | Which operation is unavailable | A permitted alternate route |
| Upload interrupted | What was saved and what remains | Resume or retry only incomplete items |
| Outcome uncertain | What is still being checked | Inspect status before repeating an effect |

Let users skip optional onboarding. Put help at the decision it informs. Preserve input on errors and position feedback near its cause. After recovery, return to the affected task and show the result.

## Adapt the hierarchy to space

For a list and detail workspace, preserve selection when a narrow container changes the two panes into a drill-down. Provide a labeled route back to the original list position and restore focus to the selected item. Preserve navigation when animation is disabled or an enhanced transition is unavailable. Keep the primary action and important status together. Check the same component in a wide page and a narrow sidebar. See [responsive reflow](reflow.md).
