# Feature boundaries and component APIs
<!-- keywords: feature sliced design FSD headless compound components dependency cycles -->
<!-- uses: frontend modules component libraries refactoring -->

Group a change where the user action is owned. For a small form, start with one component and a submit function. A feature-sliced structure earns its cost when several screens reuse actions and independently changing modules would otherwise import each other.

- A page composes features and supplies navigation. A feature owns a user action such as saving a draft. A domain module owns stable entity rules. Shared controls know their interaction contract and visual states.
- Import through the owner's public surface. If Search and Checkout both require each other's state, let their common page orchestrate selection. Move only stable shared rules downward.
- Decode network results at the API boundary. Map service errors to user actions in the feature. Keep transport fields and cache internals out of a reusable input.

For the relationship between primitives, composed controls and complete pages, use [Atomic Design](atomic-design.md).

## Choose a component contract

Use a native control when it satisfies the interaction. Choose a headless controller for shared keyboard, selection and focus behavior across distinct views. Choose compound parts such as Tabs, Tab and Panel when callers control composition while one owner coordinates IDs, active state and keyboard movement.

For an account picker, expose the selected ID, allowed options and change event. Keep popup focus and highlighted option local. Decide whether the caller controls selection or supplies an initial value. Mirroring both creates conflicting sources of truth.

Exercise the same picker in two features. Check independent focus, selection and form submission after rerender. See [interaction contracts](ui/interaction-contracts.md).
