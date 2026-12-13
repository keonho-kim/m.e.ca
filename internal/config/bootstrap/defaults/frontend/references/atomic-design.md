# Atomic Design and composition
<!-- keywords: atomic design pattern atoms molecules organisms templates pages design system -->
<!-- uses: component libraries design systems reuse -->

Use [Atomic Design](https://atomicdesign.bradfrost.com/chapter-2/) to reason about reuse from small controls to real pages. Start from the page's task and work in both directions. Keep the project's existing module organization when it already expresses ownership.

| Level | Video discovery example | Responsibility |
| --- | --- | --- |
| Atom | Button, label or image | Native semantics, focus and visual states |
| Molecule | Search form | Connect a label, input and button with one submission contract |
| Organism | Search results section | Compose repeated results, filters, pending states and recovery |
| Template | Browse layout | Decide where the content and controls fit as available space changes |
| Page | A real query with slow, missing or restricted videos | Bind routing, data and permissions to the composed view |

## Decide what belongs together

- Reuse an existing accessible control before wrapping it. Model states and variants explicitly. Keep product-specific actions such as subscribing and purchasing with the feature that owns the rule.
- Use the smallest public contract. A result item can receive a title, preview, duration and action callback. Keep transport DTOs, cache keys and navigation policy outside the primitive.
- Compose slots or compound parts when callers need different content under one interaction contract. A headless controller can share behavior across layouts. Avoid a directory, wrapper or generic prop for every conceptual level.
- Check the same component in a narrow sidebar and a full page. Use intrinsic layout before container-specific variants. When using style queries for contextual variants, preserve a usable default in browsers that ignore them. Keep its keyboard order, labels and focus behavior stable across layouts.

Verify a real page with long titles, unavailable media, empty results and a failed request. A component gallery alone cannot show whether a task is completable. See [feature boundaries](features.md) and use `meca:design` with `references/tokens.md` for theme roles.
