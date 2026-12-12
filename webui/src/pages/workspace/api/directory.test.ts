// Purpose: Verify that tree navigation borrows only current, revision-matched directory pages.
// Pattern: Active query fixture and controlled HTTP fallback.
// Usage: Bun runs these checks alongside the workspace adapter tests.
// Related: webui/src/pages/workspace/api/directory.ts, webui/src/shared/api/query-client.ts.
import { expect, test } from 'bun:test';
import { QueryObserver } from '@tanstack/react-query';
import { directoryOptions, directoryPageSize, folderPage } from '@/pages/workspace/api/directory';
import { queries } from '@/shared/api';

test('inactive, invalidated, missing and mismatched directory pages require a fresh read', async () => {
  const original = globalThis.fetch;
  const { queryKey } = directoryOptions('one', 'folder');
  const first = { offset: 0, revision: '' };
  const second = { offset: directoryPageSize, revision: 'current' };
  const page = { path: 'folder', revision: 'current', items: [{ name: 'child', directory: true }] };
  const observer = new QueryObserver(queries, {
    queryKey,
    initialData: { pages: [page], pageParams: [second] },
    staleTime: Infinity,
    gcTime: Infinity,
  });
  const release = observer.subscribe(() => {});
  const { signal } = new AbortController();
  let reads = 0;
  try {
    globalThis.fetch = Object.assign(async () => {
      reads++;
      return Response.json({ directory: { path: 'folder', revision: 'fresh' } });
    }, original);
    expect(await folderPage('one', 'folder', second, signal)).toBe(page);
    expect(reads).toBe(0);
    expect((await folderPage('one', 'folder', first, signal)).revision).toBe('fresh');
    expect((await folderPage('two', 'folder', second, signal)).revision).toBe('fresh');
    expect(
      (await folderPage('one', 'folder', { ...second, revision: 'old' }, signal)).revision
    ).toBe('fresh');
    await queries.invalidateQueries({ queryKey, exact: true, refetchType: 'none' });
    expect((await folderPage('one', 'folder', second, signal)).revision).toBe('fresh');
    queries.setQueryData(queryKey, { pages: [page], pageParams: [second] });
    release();
    expect((await folderPage('one', 'folder', second, signal)).revision).toBe('fresh');
    expect(reads).toBe(5);
  } finally {
    observer.destroy();
    queries.removeQueries({ queryKey, exact: true });
    globalThis.fetch = original;
  }
});
