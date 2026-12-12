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

MECA is a workspace for reading and execution: select a project/conversation, compose, and read answers, Thinking and tool progress. Wide reading areas and compact navigation/settings establish hierarchy; color conveys state.

## Overview

- Applies to `full` through `meca [path] --server --ui`. TUI and API contracts live in [SYSTEM.md](../SYSTEM.md).
- Extend official Astryx Neutral and the ai-chat/ai-chat-landing composition language. Use no decorative imagery or external fonts.
- Product behavior: [WebUI guide](../docs/usage.md#web-interface). Visual values/extensions: [theme.ts](src/app/styles/theme.ts). Style composition: [base.css](src/app/styles/base.css). Theme application: [main.tsx](src/app/main.tsx).
- The monochrome ME/CA geometric monogram shares `public/favicon.svg` between favicon and sidebar Icon. Login/startup uses the horizontal `shared/ui/wordmark`, current text color and an accessible MECA heading.
- Default light theme; saved light/dark/system choices. OS fonts, functional glass, reduced motion and Astryx-owned interaction lifetimes.

## Colors

- Frontmatter mirrors generated `light-dark()` values: light first, dark second.
- MECA extends accent, surfaces and body/supporting ink. Neutral owns semantic state, borders and neutral controls.
- Color custom properties use `--color-`; sidebar is an official SideNav extension. Source values remain in theme.ts and inherited Neutral.

### Primary

- `accent`/`on-accent`: primary actions, send, foregrounds and focus outlines.

### Secondary

- Success: connected/completed status with official muted foreground/background pairs.
- Warning: interruption with matching semantic pairs. Error: failures and destructive controls.
- Combine state color with text, icons and accessibility state. Primary actions/team selection remain neutral.

### Neutral

- Body/surface/card/muted distinguish content layers. Menus are opaque; navigation may be translucent.
- Primary/secondary text separates answers from metadata and Thinking.
- Neutral controls, borders and emphasis follow official tokens; fields inherit border-control, hover and press overlays.
- Syntax colors come from Core/Neutral and never become team or decorative chrome colors.

## Typography

- Display: system heading font, official display-2 for the empty-conversation prompt.
- Body/labels: system-ui and OS fallbacks, including Korean. Code/paths/numbers use the official code font.

### Hierarchy

- display-2: one empty-state task heading. heading-2: dialog/drawer titles.
- body: answers, input and forms; Markdown owns its own heading/list/code hierarchy.
- label: controls/navigation/form names, with official weight when needed.
- supporting: authors, Thinking triggers and recovery guidance.
- Completion/composer metrics: base-size 14px captions with tabular numerals, grouped counts and accessible scope distinguishing response/session totals.
- Code: official CodeBlock, editor, paths and numeric data. Preserve rem sizing, dynamic type and input adaptation; do not force one size over Markdown/editors.
- Reading and controls use distinct density. Thinking body/title share secondary ink.

## Layout

- Unselected workspace, uncreated session and empty conversation share one landing state. Without a workspace, show guidance and disabled input; first send creates a session and transfers drafts/attachments. Search appears only for saved content.
- AppShell combines SideNav and fluid Layout. Header TabList selects chat/files/skills and exposes collapsed navigation. Long names must not displace controls; tooltips retain full identity. Settings/theme sit at the bottom of navigation.
- Chat/composer width: 80% of their container. ChatMessageList alone owns horizontal padding; vertical padding spacing.4, message gap spacing.5. Composer outer spacing.4 and inner spacing.3.
- Empty state groups heading, supporting copy and composer. Populated state combines virtual history/live output in ChatMessageList with composer below.
- Request start moves to the bottom; ChatLayout owns later height changes, follow behavior and the reader's scrolled position.
- Navigation becomes an AppShell drawer below 768px; preserve selection and task state when shortening labels.
- Settings request 1040px width and 224px desktop navigation; at 900px use a top Selector, and at 480px use a theme Selector. Wrap enlarged labels and preserve the same editing form.
- Files keep the document in the middle, a virtualized current-folder list on the right and project navigation on the left. The list header offers parent navigation, Folder tree and Refresh. The file view owns the active dialog across responsive layout changes.
- Folder navigation and move destinations share a lazy TreeList dialog. Show the current folder, up to four ancestors and up to 50 child folders. Filter each 200-entry directory page before dividing it into visible groups. Reuse a matching fresh page from the active list and check revisions across pages. The main list retains drag, drop and file actions.
- Selecting a file opens Raw editing. Preview uses the draft; clicking ordinary preview content returns to Raw without intercepting links, copy or selection. Preserve editor lifetime/undo; wrap long preview tokens.
- Skills use list/document columns. At 1024px or below, files/skills switch list/body views. Original-content drawers request 760px, bounded by Astryx to the viewport.
- Use the official rem-based 4px rhythm. Preserve meaning, focus and information order on narrow screens.

## Elevation & Depth

- Reading/files use opaque neutral surfaces. SideNav, fixed header and composer use functional glass with 18px blur, restrained inner highlights and shadows.
- Popover/DropdownMenu/Selector/Typeahead and Dialog/AlertDialog/Drawer/Lightbox bodies are always opaque, with no backdrop blur or opacity arrival animation. Scrim dimming is separate from body opacity.
- Unsupported blur, reduced-transparency and forced-colors use opaque fallbacks.

### Shadow Vocabulary

- Low: default raised surfaces/composer. Medium: composer hover/focus and higher emphasis. High: official overlays/dialogs, inherited from Neutral.
- Light uses cool neutral surfaces and clear edges; dark uses neutral darkness and thin reflections.
- Official fast/medium/slow timing and crisp, non-overshooting motion remain authoritative. Astryx owns buttons, tabs, switches, tooltips, drawers, skeletons and spinners.
- App motion: plus rotates 90 degrees; tabs enter 8px, dialogs 12px, detail content 4px. Use decelerating ease-entrance, 220ms dialogs and fast-max tabs/details.
- Keep modal/tool bodies opaque during motion; avoid clipping queue controls. Session entry uses useEntryAnimation slideDown; menus own arrival/close.
- Never restart entrance on response tokens or add arbitrary list staggering. Reduced motion removes added spatial transitions immediately.

## Shapes

- inner: reference tokens; element: controls/navigation; container: small surfaces; page: large official surfaces; full: circles/pills.
- Message/composer use the extended chat radius; inner composer buttons retain official concentric calculations. Borders use the official 1px token.

## Components

### Buttons

- Use official primary/secondary/ghost/destructive Button, IconButton and ChatSendButton.
- Preserve hover, press, loading, disabled and 2px focus outline with 3px offset. Sizes/radii/padding follow tokens.

### Chips

- File/folder/skill references use ChatComposerTokenElement/ChatTokenizedText with icons, wrapping and full-path tooltips.
- Adding references retains the current file/skill view; sending moves to chat.
- Images use one Astryx Carousel row with 64px Thumbnail. Overlay reveals the circular removal control on hover or keyboard focus and keeps it visible on coarse or non-hovering pointers.
- Commands/skills use official typeahead; stored thumbnails open Lightbox. Badge/StatusDot combine semantic tokens and labels; team uses pressed ToggleButton state.

### Cards / Containers

- Users use filled ChatMessageBubble; answers use ghost bubbles and Markdown. Answer/Thinking/tools fill their allocated chat column regardless of content length; text/code/tables wrap internally.
- Completion uses body-free RunCompletion and CompletionRow inside ChatSystemMessage after output. Show measured tokens/TPS/time/cost and fixed failure/interruption text; omit prose, Thinking, free-form reasons, success labels and green dots. Failure originals open separately.
- Team contributions retain author/summary/paths/contracts. Retry/compaction/skill notices use fixed codes and left-aligned supporting copy, separate from completion rendering.
- Confirm durable history boundary and revision before retiring live output. Do not wrap the entire transcript in decorative cards.
- Drawers own original details; inline Collapsible owns tool requests/results; Dialog owns settings; AlertDialog owns discard/save confirmation and focus/Escape lifetime.

### Tool disclosures and long responses

- Tools use background/border/card-free Collapsible with an underlined tool name and status icon.
- Expanded tools show a default-collapsed FileText request disclosure above results. Both fill the same column; request fetch is lazy.
- Request ScrollableArea is opaque and capped at the smaller of 40vh and ten spacing.8 units. Short requests shrink to content; long requests page by original/code range. Copy applies to the displayed segment.
- Triggers have no extra top margin. Results expose stdout, body or diff first. Keep technical identifiers in a collapsed MetadataList and retain the bounded code viewer for large field sets.
- Answers/Thinking have no full-text popover or original-view button. Read longer saved bodies inline by source ranges; dense trees use bounded pages without deleting the tail.
- Request/result queries belong to the open disclosure and release browser page caches on collapse.
- Virtual rows use normal document flow and segment spacers, so growing async content immediately pushes later rows. Retain focused/dragged rows while bounding mounted DOM.

### Inputs / Fields

- Use FormLayout, TextInput, Selector, Switch and CheckboxInput. Keep labels, descriptions, errors and save status in one form context.
- Save opens confirmation; successful confirmation closes settings. Failure retains edits/error. Focus, inset feedback, disabled behavior and mobile typography follow Astryx.
- Model-ID Typeahead keeps committed selection separate from its search-query reset. Preserve direct identifiers, explicit clearing and pointer/keyboard selection; validate the required value on submit.
- The editor is the documented react-simple-code-editor exception using public Core tokenizer/syntax tokens. Other UI uses Astryx.

### Navigation

- Projects are collapsible SideNavItem groups; conversations are indented selected links. Collapse/expand is at the rail top; settings/theme below.
- Header TabList selects panels in the same workspace. The toolbar reserves space for conversation search and language selection outside the scrolling transcript. Chat owns the search action and renders it only for saved content. AppShell owns mobile navigation.
- ToastViewport belongs to the file view and shows one deduplicated save confirmation after a clean revision acknowledgement. Keep actionable errors visible in Banner or Dialog.
- Inherit shared Neutral icons, pass Lucide app icons through public Icon props, and use MUI Material glyph assets from the shared file-type catalog.
- Breadcrumbs occupy 80% of the location row, show at most three trailing levels and collapse leading entries into an overflow menu as needed.
- Theme palettes switch foreground/background together to preserve contrast. Astryx owns sidebar width animation; reduced motion removes extra transitions.

### Composer and Thinking

- Send tooltip separates idle send, active steering and follow-up queue into rows. Kbd renders Enter/mod+enter with platform Control/Command labels; composer owns key handling. Derive keycap colors from tooltip foreground for both themes.
- Startup uses one glass surface, Spinner, MECA name and actual connection/workspace status; no invented progress, decorative skeleton or minimum wait.
- Composer groups input, references, team toggle, queue and send. Model selection is Settings/!model; there is no voice/dictation control.
- Plus opens the image chooser, skill browser or CommandPalette. The palette also opens with Ctrl/Cmd+K in the composer. Commands execute through the shared parser and skills insert canonical mentions. The palette and inline triggers own separate cancellable searches.
- Inline `!` and `#` use ChatComposerInput suggestions so typing, IME and selection stay in the draft. Both surfaces use the same catalog, localized command descriptions and skill metadata. Drops, paste and shortcuts share attachment limits.
- Thinking is initially expanded Collapsible plus streaming Markdown: muted background, container radius, spacing.4 padding, spacing.6 before the answer and spacing.8 after each stored response group.
- Theme data-tone=thinking uses light #606774 / dark #b4bac5 supporting ink. Live/saved hierarchy is identical; answers use default body ink and 1.7 line-height.
- Triggers have at least 32px desktop / 48px coarse-pointer targets.
- Composer footer contains memory, input/output, elapsed time and TPS; wrap on narrow screens. Do not add execution-phase or observer controls there.

### Recovery and bounded content

- Authentication expiry clears sensitive forms/query caches while retaining unsent input/edit drafts.
- Lazy-module failure uses an independent recovery view with unsaved-file download and explicit reload. Required-form failure focuses the first invalid field.
- Hidden bodies freeze; execution and completion continue. Search navigates server-provided source positions without duplicate search DOM.
- Large tool results page independent server-defined fields under their original revision.

## Application rules

- Load the Astryx reset once, followed by Core and the compiled MECA theme. Keep component positioning in the theme's layout slots and reserve the final utilities layer for app-specific CSS.
- Shared semantic tokens connect both themes; verify foreground/background/icon contrast together.
- Astryx owns interaction, focus, selection and layer lifetimes; the editor follows its explicit adapter contract.
- Preserve selected identity, primary actions and full-name tooltips when shortening navigation.
- Live and saved output share answer/Thinking/tool hierarchy.
- Narrow settings use top navigation and sufficient form width. Model settings remain available through `!model`.
- Pair color with text/shape; reduce added motion according to user preferences.
- Reading/input stay central. Copy/status follows real user actions and server results.
