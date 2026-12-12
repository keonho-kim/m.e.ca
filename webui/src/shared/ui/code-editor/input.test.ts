// Purpose: Check exact UTF-8 admission for full-size documents and clipboard replacements.
// Pattern: Editor boundary regression tests.
// Usage: bun test src/shared/ui/code-editor/input.test.ts.
// Related: webui/src/shared/ui/code-editor/input.ts.
import { expect, test } from 'bun:test';
import { editorTextAdmission } from '@/shared/ui/code-editor/input';

test('the complete two-MiB boundary counts UTF-8 rather than JavaScript characters', () => {
  const limit = 2 * 1024 * 1024;
  const fitsEditorText = editorTextAdmission(limit);
  expect(fitsEditorText('x'.repeat(limit))).toBe(true);
  expect(fitsEditorText('x'.repeat(limit + 1))).toBe(false);
  const korean = `${'한'.repeat(Math.floor(limit / 3))}xx`;
  expect(fitsEditorText(korean)).toBe(true);
  expect(fitsEditorText(`${korean}x`)).toBe(false);
  expect(fitsEditorText('😀'.repeat(limit / 4))).toBe(true);
  expect(fitsEditorText(`${'😀'.repeat(limit / 4)}x`)).toBe(false);
  expect(editorTextAdmission(0)('')).toBe(false);
});
test('native chunk boundaries preserve surrogate pairs and replace isolated surrogates consistently', () => {
  const values = [`${'x'.repeat(65535)}😀`, `${'한'.repeat(21845)}😀`, '\ud800'.repeat(30000)];
  for (const text of values) {
    const bytes = new TextEncoder().encode(text).length;
    expect(editorTextAdmission(bytes)(text)).toBe(true);
    expect(editorTextAdmission(bytes - 1)(text)).toBe(false);
  }
});

test('caret hints never admit stale, replaced or split Unicode text above the byte limit', () => {
  const limit = 30;
  const fits = editorTextAdmission(limit);
  const encoder = new TextEncoder();
  const base = 'a'.repeat(24);
  for (const [value, caret] of [
    [base, 0],
    [`${base}😀`, 26],
    [`${base}😀한`, 27],
    [`${base}😀x`, 27],
    [`${base}\ud800`, 25],
    [`${base}\ud800\udc00`, 26],
    [`${base}\udc00`, 24],
    ['한'.repeat(12) + base.slice(12), 2],
    ['한'.repeat(12) + base.slice(13), 0],
    [base, 24],
    [`한한${base}`, 2],
    [`한한x${base}`, 3],
    [base, 100],
    [`${base}한한한`, -1],
    ['a', 1],
    ['한'.repeat(11), 11],
  ] as const)
    expect(fits(value, caret)).toBe(encoder.encode(value).length <= limit);
});
