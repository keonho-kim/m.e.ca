---
name: MECA Embedded WebUI
description: A reading and execution workspace with Astryx Neutral surfaces and functional glass.
colors:
  accent: "light-dark(#191d24, #eef0f5)"
  on-accent: "light-dark(#ffffff, #191d24)"
  background-body: "light-dark(#f2f4f7, #0d0f13)"
  background-surface: "light-dark(#fcfdff, #121419)"
  background-card: "light-dark(#ffffff, #1a1d23)"
  background-popover: "light-dark(#ffffff, #1a1d23)"
  background-muted: "light-dark(#edf0f4, #1e2128)"
  sidebar: "light-dark(rgb(255 255 255 / 78%), rgb(23 25 31 / 84%))"
  text-primary: "light-dark(#191d24, #eef0f5)"
  text-secondary: "light-dark(#616876, #adb3bf)"
  accent-muted: "light-dark(rgb(0 0 0 / 6%), rgb(255 255 255 / 10%))"
  neutral: "light-dark(#0000000F, #ffffff1A)"
  border: "light-dark(#00000014, #ffffff1A)"
  border-emphasized: "light-dark(#d4d4d4, #525252)"
  border-control: "light-dark(#848484, #777777)"
  overlay-hover: "light-dark(#0000000D, #ffffff0D)"
  overlay-pressed: "light-dark(#0000001A, #ffffff1A)"
  success: "light-dark(#198100, #64af4c)"
  success-muted: "light-dark(#bce0bb, #90ca903D)"
  on-success-muted: "light-dark(#00490b, #90ca90)"
  warning: "#ffce2f"
  warning-muted: "light-dark(#fae19e, #e2b6233D)"
  on-warning-muted: "light-dark(#4b3900, #eec448)"
  error: "light-dark(#c9303a, #ff705d)"
  error-muted: "light-dark(#ffc4be, #ff98903D)"
  on-error-muted: "light-dark(#76000c, #ffaea7)"
typography:
  display-2: {"fontFamily": "system-ui, -apple-system, BlinkMacSystemFont, sans-serif", "fontSize": "2.1875rem", "fontWeight": 400, "lineHeight": 1.2571}
  heading-2: {"fontFamily": "system-ui, -apple-system, BlinkMacSystemFont, sans-serif", "fontSize": "1.25rem", "fontWeight": 600, "lineHeight": 1.4}
  body: {"fontFamily": "system-ui, -apple-system, BlinkMacSystemFont, sans-serif", "fontSize": "0.875rem", "fontWeight": 400, "lineHeight": 1.4286}
  label: {"fontFamily": "system-ui, -apple-system, BlinkMacSystemFont, sans-serif", "fontSize": "0.875rem", "fontWeight": 500, "lineHeight": 1.4286}
  supporting: {"fontFamily": "system-ui, -apple-system, BlinkMacSystemFont, sans-serif", "fontSize": "0.75rem", "fontWeight": 400, "lineHeight": 1.6667}
  code: {"fontFamily": "ui-monospace, \"SF Mono\", Monaco, Consolas, \"Liberation Mono\", \"Courier New\", monospace", "fontSize": "0.875rem", "fontWeight": 400, "lineHeight": 1.4286}
rounded:
  inner: "0.375rem"
  element: "0.625rem"
  container: "0.75rem"
  page: "1.75rem"
  chat: "24px"
  full: "9999px"
spacing:
  "1": "0.25rem"
  "2": "0.5rem"
  "3": "0.75rem"
  "4": "1rem"
  "5": "1.25rem"
  "6": "1.5rem"
  "8": "2rem"
components:
  button-primary: {"backgroundColor": "{colors.accent}", "textColor": "{colors.on-accent}", "typography": "{typography.label}", "rounded": "{rounded.element}", "padding": "0.5rem 0.75rem", "height": "32px"}
  button-secondary: {"backgroundColor": "{colors.neutral}", "textColor": "{colors.text-primary}", "typography": "{typography.label}", "rounded": "{rounded.element}", "padding": "0.5rem 0.75rem", "height": "32px"}
  button-ghost: {"backgroundColor": "transparent", "textColor": "{colors.text-primary}", "typography": "{typography.label}", "rounded": "{rounded.element}", "padding": "0.5rem 0.75rem", "height": "32px"}
  button-destructive: {"backgroundColor": "{colors.error-muted}", "textColor": "{colors.on-error-muted}", "typography": "{typography.label}", "rounded": "{rounded.element}", "padding": "0.5rem 0.75rem", "height": "32px"}
  input: {"backgroundColor": "{colors.background-surface}", "textColor": "{colors.text-primary}", "typography": "{typography.body}", "rounded": "{rounded.element}", "padding": "0.25rem 0.5rem"}
  conversation-nav: {"backgroundColor": "{colors.neutral}", "textColor": "{colors.text-primary}", "typography": "{typography.label}", "rounded": "{rounded.element}", "padding": "0 0.5rem", "height": "32px"}
  reference-token: {"backgroundColor": "{colors.neutral}", "textColor": "{colors.text-primary}", "typography": "{typography.supporting}", "rounded": "{rounded.inner}", "padding": "0 0.5rem", "height": "24px"}
  message-filled: {"backgroundColor": "{colors.neutral}", "textColor": "{colors.text-primary}", "typography": "{typography.body}", "rounded": "{rounded.chat}", "padding": "0.75rem 1rem"}
  composer: {"backgroundColor": "{colors.background-popover}", "textColor": "{colors.text-primary}", "typography": "{typography.body}", "rounded": "{rounded.chat}", "padding": "0.75rem"}
  thinking: {"backgroundColor": "light-dark(rgb(235 238 242 / 70%), rgb(31 34 41 / 84%))", "textColor": "light-dark(#606774, #b4bac5)", "typography": "{typography.body}"}
---

# Design System: MECA Embedded WebUI

Keep the conversation, current task and composer in one workspace. Use the same hierarchy for live and saved content. See [WebUI controls](../docs/usage.md#web-interface) for user actions and [development](../docs/development.md#embedded-webui) for build commands.

## Overview

Use public Astryx components, the Neutral theme and the [MECA theme extension](src/app/styles/theme.ts). [Base styles](src/app/styles/base.css) load the reset, Core and compiled theme. [Application startup](src/app/main.tsx) connects appearance and language to the providers. Edit source tokens and component slots, leaving generated assets to the build.

## Colors

Use light, dark or system appearance. Keep the foreground, background and focus ring readable as a group. Reserve semantic colors for state, always paired with text or an icon. Use the MECA monogram for navigation and the wordmark on connection screens.

## Typography

Use system fonts for text and monospace for code, paths and numeric data. Reserve display type for the empty conversation. Use heading type for dialogs and drawers, body for answers and forms, and supporting text for attribution and status. Use tabular numerals for usage. Allow localized labels and large text to wrap.

## Layout

- Keep the selected workspace, conversation and active task visible when navigation collapses. Preserve full names for truncated items.
- Use the AppShell drawer below 768px. Switch Files and Skills between list and detail views at 1024px or below. Keep the document, selection and active dialog alive across a resize.
- Keep chat and composer aligned at 80% of their container. ChatMessageList owns horizontal padding. Keep tool output, Markdown tables and long paths within the reading area.
- Show the empty conversation with a task heading and composer. Disable submission until a workspace is selected. The first send can create the conversation.

## Elevation & Depth

Use translucent surfaces for navigation and the composer where contrast remains sufficient. Keep dialogs, original content and tool output opaque. Show actionable failures at the affected control. Reserve the file view's ToastViewport for a confirmed save.

## Shapes

Use the shared radii for fields, menus and message bubbles. Keep attachment and reference tokens compact, removable and distinguishable from editable text.

## Components

### Navigation and dialogs

Use the header TabList for Chat, Files and Skills. Keep keyboard navigation, focus indication and selection synchronized. Astryx owns focus handling, Escape and focus restoration for dialogs. Use AlertDialog for destructive choices. Keep form labels, validation and save failures together.

### Composer and execution

- Preserve draft text and selection during inline `!` and `#` completion. An Enter key that confirms IME composition must leave the draft unsent.
- The composer menu and Ctrl+K or Cmd+K open the same command palette. Keep command selection, skill insertion, reference previews and MCP discovery distinct. Returning from a preview restores the list.
- Show the current mode as read-only text immediately before memory usage below the composer. Keep the selector in execution settings. The Swarm board uses the page surface with a thin outline. Align both lists by time and assignment number. Show the mode and objective in Assignments. Show the current state or tool only in Activity. Size the status column by available space so label changes keep the progress text in place. Use blue for live work, teal for completed work and warm colors for exceptions, with a text label for every state. Limit each list to five visible rows, wrap rows on narrow screens and leave space between the board and the parent response. Keep automatic scrolling inside activity, group completed assignments and render inline Markdown in list rows. Expand one parent objective at a time.
- Keep settings scoped to the selected conversation where applicable. The model form edits the global default. Place one Save button at the bottom right of each editable settings page. Enable the global concurrency field and its minus and plus buttons only when Swarm is selected. MCP argument rows support keyboard reordering, with JSON available for multiline and bulk input.

### Chat and long responses

- Use filled bubbles for user messages and Markdown for answers. Show Thinking as a separate disclosure. Keep team names and work declarations attached to their contributions.
- ChatLayout owns automatic following and the jump control. Respect a reader who scrolls up or moves focus into the transcript. Preserve their position through history loading and completion.
- Keep tool requests collapsed until opened. Lead results with output, body or diff. Page long fields under the original revision. Copy the displayed segment.
- Show completion once, with available measurements and the final status. Retire live output only after the corresponding saved history is available. See [runtime patches](patches/README.md) for scroll and Markdown ownership.

### Files and skills

Use TreeList for folder navigation and move destinations. Keep Raw editing and Preview on the same draft. Preserve focus, selection and undo history while reading a preview. The editor uses the [code editor adapter](patches/README.md#code-editor). Skills use a searchable list, instructions and linked reference pages.

### Recovery and accessibility

Preserve unsent drafts during reauthentication. Offer a way to download unsaved edits before reloading after a client failure. Keep progress and errors understandable without color or motion. Respect reduced motion, preserve visible focus and keep keyboard navigation available across supported browsers.
