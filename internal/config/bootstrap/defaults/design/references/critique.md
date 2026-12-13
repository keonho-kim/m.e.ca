# Design critique and accessibility review
<!-- keywords: WCAG zoom keyboard reduced motion accessibility audit -->
<!-- uses: accessibility audit design review -->

Review a real task in the rendered interface. Capture one observation, its consequence, the smallest correction and how to verify it. Fix blocked actions and lost information before visual polish.

1. Read the screen briefly. Identify its purpose, current state, main action and consequence. Compare the visual sequence with reading and keyboard order.
2. Use keyboard navigation through the primary path, error recovery and dismissal. Check focus visibility around sticky regions and overlays. Test long translations and a missing image.
3. Enlarge text to 200% and check reflow at a width equivalent to 320 CSS pixels for ordinary vertical content. Keep genuinely two-dimensional content locally navigable. Check real text and control contrast against [WCAG 2.2](https://www.w3.org/TR/WCAG22/).
4. Enable reduced motion. Replace spatial movement with a stable state change where appropriate. Preserve status, focus and final position. Check high contrast and color-independent meaning.

Example — At increased zoom a fixed footer hides the field with an error. The user hears the error but cannot see the field. Reserve space for the footer or let it join normal flow. Retry the invalid submission by keyboard and verify the field, message and corrective action remain reachable.

See [quality](ui/quality.md) for broader visual checks and [motion](ui/motion.md) for transition decisions.
