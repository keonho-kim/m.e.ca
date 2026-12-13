# Design tokens and theme roles
<!-- keywords: semantic primitive component alias density variants OKLCH dark mode high contrast -->
<!-- uses: design systems themes components -->

Build a small vocabulary around repeated decisions. Start with one component in two states and trace how its values should change across themes.

| Level | Example | Responsibility |
| --- | --- | --- |
| Primitive | blue.700, space.3 | A raw palette step or dimension |
| Semantic | action.primary.surface, text.onAction | A reusable purpose with a foreground and background pair |
| Component | button.primary.background | A component alias only where variants must evolve independently |

Map the button to the action role and the role to a primitive. Change the semantic mapping for dark mode. Keep interaction state, intent and density as separate axes so a compact destructive button still communicates risk and has a usable hit area. Check [token resolution](https://www.designtokens.org/tr/2025.10/resolver/) for combinations of theme and size.

## Check the rendered pairs

- Use OKLCH to explore consistent lightness and chroma steps. Inspect the actual output on supported displays and provide a usable fallback when needed. Compute contrast from rendered colors after alpha blending.
- Check aliases at the scope where a local theme overrides their inputs. A custom property resolved on an ancestor may retain its old value in a nested theme.
- Test default, hover, pressed, disabled, error and keyboard focus on both page and overlay surfaces. In forced colors, preserve meaningful boundaries through system colors, text and visible outlines.
- Remove aliases with no independent consumer. When two visually identical values have different purposes, keep their semantic names distinct.

See [color systems](ui/color-systems.md) for palette and contrast decisions.
