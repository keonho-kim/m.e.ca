// Purpose: Verify the inspector preserves the server response across display pages.
// Pattern: Response projection test.
// Usage: bun test src/pages/workspace/model/mcp.test.ts.
// Related: webui/src/pages/workspace/model/mcp.ts.
import { expect, test } from 'bun:test';
import { resultPage } from '@/pages/workspace/model/mcp';

test('MCP inspection preserves large integers and Unicode across pages', () => {
  const raw = `${'{"id":9007199254740993,"text":"'.padEnd(16383, 'x')}😀한글"}`;
  const first = resultPage(raw, 0);
  const last = resultPage(raw, first.count - 1);
  expect(last.text.startsWith('😀')).toBe(true);
  expect(first.text + last.text).toBe(raw);
});
