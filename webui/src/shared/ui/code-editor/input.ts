// Purpose: Enforce the UTF-8 document limit with verified incremental edits and an exact fallback.
// Pattern: One editor-scoped measurement of the last admitted large value.
// Usage: The editor supplies the native caret as a hint, including after undo or composition.
// Related: webui/src/shared/lib/utf8/index.ts, webui/src/shared/ui/code-editor/index.tsx.
import { editedBytes } from '@/shared/lib/utf8';

export function editorTextAdmission(maxBytes: number) {
  const encoder = new TextEncoder();
  let scratch: Uint8Array | undefined;
  let previous = '',
    previousBytes = 0;
  function measure(text: string) {
    scratch ??= new Uint8Array(64 * 1024);
    let offset = 0,
      bytes = 0;
    while (offset < text.length) {
      // Bound the encoder input too. Never turn a pair across blocks into two replacements.
      let end = Math.min(text.length, offset + scratch.length);
      if (end < text.length && (text.charCodeAt(end - 1) & 0xfc00) === 0xd800) end--;
      const result = encoder.encodeInto(text.slice(offset, end), scratch);
      offset += result.read;
      bytes += result.written;
      if (bytes > maxBytes || result.read === 0) return maxBytes + 1;
    }
    return bytes;
  }
  return (text: string, caret?: number) => {
    if (maxBytes <= 0 || text.length > maxBytes) return false;
    if (text.length * 3 <= maxBytes) {
      previous = '';
      return true;
    }
    const delta = text.length - previous.length;
    let bytes: number | undefined;
    if (
      previous &&
      caret !== undefined &&
      Number.isInteger(caret) &&
      Math.abs(delta) <= 1024 &&
      delta !== 0
    ) {
      const start = caret - Math.max(0, delta);
      const end = caret - Math.min(0, delta);
      // A caret alone cannot distinguish insertion from replacement, IME or redo.
      if (
        start >= 0 &&
        end <= previous.length &&
        text.slice(0, start) === previous.slice(0, start) &&
        text.slice(caret) === previous.slice(end)
      ) {
        bytes = editedBytes(previous, text, previousBytes, {
          start,
          end,
          inserted: text.slice(start, caret),
        });
      }
    }
    bytes ??= measure(text);
    if (bytes > maxBytes) return false;
    previous = text;
    previousBytes = bytes;
    return true;
  };
}
