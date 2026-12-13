# Responsive reflow and visual review
<!-- uses: responsive layout mobile editorial -->

Choose the smallest composition that keeps the primary information and action together. Start with real headings, long values and an empty state.

- For an article, constrain the reading measure and allow the headline to wrap. Move side notes into reading order on narrow screens.
- For a workspace, keep the active document and essential controls visible. Collapse secondary navigation before reducing the reading area below a usable width.
- For dense data, preserve row identity and comparison. Keep horizontal scrolling local to a table when relationships would be lost by stacking.
- For a reusable component, respond to its available width. Use intrinsic sizing and wrapping as the base. Add container queries when the composition must change independently of the viewport.
- Reserve media space with an aspect ratio. Use meaningful crops and alternatives for informative images. Verify enlarged text and keyboard focus stay visible without fixed-height clipping.

## Motion

Tie motion to navigation, hierarchy or feedback. Prefer transform and opacity for brief transitions. Make the destination usable independently of animation completion. Respect reduced motion, and provide a way to pause persistent automatic movement.

Inspect representative wide and narrow layouts. Check that the user can read the main content, reach the primary action, recover from errors and return without losing their place.
