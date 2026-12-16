// Purpose: Own shared content sizing, text flow and workspace slot constraints.
// Pattern: Public Astryx component theme extensions.
// Usage: The MECA theme merges these rules with its materials and motion.
// Related: webui/src/app/styles/theme.ts, webui/src/app/styles/content.css.
export const layoutComponents = {
  center: { base: { minWidth: '0' } },
  stack: {
    base: {
      minWidth: '0',
      ':is([data-content="inline-value"])': { whiteSpace: 'normal', overflowWrap: 'anywhere' },
      ':is([data-slot="transcript"])': { maxWidth: '100%', overflowWrap: 'anywhere' },
      ':is([data-slot="composer-frame"])': { marginInline: 'auto' },
      ':is([data-slot="swarm-objective"])': { flexGrow: '1', flexBasis: '0' },
      ':is([data-slot="document-title"])': {
        flexGrow: '1',
        flexBasis: 'calc(var(--spacing-12) * 4)',
      },
      ':is([data-slot="actions"])': { marginInlineStart: 'auto' },
      ':is([data-slot="file-suffix"])': { alignSelf: 'center', flexShrink: '0' },
      ':is([data-slot="breadcrumb-trail"])': { position: 'relative' },
      ':is([data-slot="breadcrumb-part"])': { flexShrink: '0' },
      ':is([data-slot="breadcrumb-measure"])': {
        position: 'absolute',
        visibility: 'hidden',
        pointerEvents: 'none',
        height: '0',
        overflow: 'hidden',
        width: 'max-content',
      },
      ':is([data-virtual-spacer])': { flexShrink: '0' },
      ':is([data-inline-contained])': { contain: 'inline-size' },
    },
  },
  text: {
    base: {
      minWidth: '0',
      ':is([data-content="inline-value"])': { whiteSpace: 'normal', overflowWrap: 'anywhere' },
      ':is([data-content="literal"])': { whiteSpace: 'pre-wrap', overflowWrap: 'break-word' },
      ':is([data-content="value"])': { overflowWrap: 'break-word' },
      ':is([data-content="path"])': { wordBreak: 'break-all' },
      ':is([data-content="label"])': {
        whiteSpace: 'normal',
        overflowWrap: 'break-word',
        textAlign: 'start',
      },
      ':is([data-slot="region-title"])': { flexGrow: '1' },
    },
  },
  heading: {
    base: {
      minWidth: '0',
      ':is([data-visibility="accessible"])': {
        position: 'absolute',
        width: '1px',
        height: '1px',
        padding: '0',
        margin: '-1px',
        overflow: 'hidden',
        clip: 'rect(0, 0, 0, 0)',
        whiteSpace: 'nowrap',
        borderWidth: '0',
      },
    },
  },
  layout: { base: { minWidth: '0', ':is([data-surface="document"])': { maxWidth: '100%' } } },
  'layout-content': {
    base: { minWidth: '0', ':is([data-editable-preview="true"])': { cursor: 'text' } },
  },
  toolbar: { base: { minWidth: '0' } },
  breadcrumbs: { base: { minWidth: '0', width: '100%' } },
  'breadcrumb-item': { base: { minWidth: '0' } },
  'chat-message': { base: { minWidth: '0', width: '100%' } },
  'chat-system-message': { base: { minWidth: '0' } },
  'chat-tokenized-text': {
    base: { minWidth: '0', whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' },
  },
  'chat-layout': {
    base: {
      minWidth: '0',
      width: '100%',
      height: '100%',
      ':is([data-landing="true"])': { height: 'auto' },
    },
  },
  list: { base: { ':is([data-virtual-list])': { gap: '0' } } },
  button: {
    base: {
      ':is([data-action="reference"]):not([data-variant="image-remove"])': {
        maxWidth: '100%',
        height: 'auto',
      },
      ':is([data-file-entry])': {
        flexGrow: '1',
        minWidth: '0',
        justifyContent: 'flex-start',
        cursor: 'grab',
      },
      ':is([data-slot="form-action"])': { flexShrink: '0' },
    },
  },
  icon: {
    base: {
      ':is([data-brand="wordmark"])': {
        display: 'block',
        height: 'auto',
        width: '15rem',
        maxWidth: '100%',
      },
    },
  },
};
