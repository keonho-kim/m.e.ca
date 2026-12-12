// Purpose: Measure retained browser resources after live output and repeated view lifecycles.
// Pattern: On-demand Chromium profile with explicit GC and native listener counters.
// Usage: bun run test:performance; heap observations are distinct from process RSS.
// Related: webui/src/pages/workspace/model/presentation.ts, webui/src/shared/lib/image-preview/index.ts.
import { readFile, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { type CDPSession, expect, type Page } from '@playwright/test';
import { connectBrowser, create, required, send, test } from '#e2e/fixture';

async function sample(page: Page, protocol: CDPSession, label: string) {
  await page.evaluate(
    () =>
      new Promise<void>((resolve) =>
        requestAnimationFrame(() => requestAnimationFrame(() => resolve()))
      )
  );
  await protocol.send('HeapProfiler.collectGarbage');
  const counters = await protocol.send('Memory.getDOMCounters');
  const metrics = await protocol.send('Performance.getMetrics');
  const listeners = await protocol.send('Runtime.evaluate', {
    expression: 'getEventListeners(document).visibilitychange?.length ?? 0',
    includeCommandLineAPI: true,
    returnByValue: true,
  });
  if (listeners.exceptionDetails || typeof listeners.result.value !== 'number')
    throw new Error('Could not inspect document visibility listeners');
  const dom = await page.evaluate(() => ({
    elements: document.querySelectorAll('*').length,
    historyRows: document.querySelectorAll('[data-testid="history-row"]').length,
    highlightTypes: 'highlights' in CSS ? CSS.highlights.size : 0,
    highlightRanges:
      'highlights' in CSS
        ? [...CSS.highlights.values()].reduce((total, ranges) => total + ranges.size, 0)
        : 0,
    previewURLs: (Reflect.get(window, 'mecaPreviewURLs') as Set<string>).size,
    inputFiles: [...document.querySelectorAll<HTMLInputElement>('input[type=file]')].reduce(
      (count, input) => count + (input.files?.length ?? 0),
      0
    ),
  }));
  return {
    label,
    ...dom,
    retainedHeapBytes: required(metrics.metrics.find((metric) => metric.name === 'JSHeapUsedSize'))
      .value,
    documents: counters.documents,
    domNodes: counters.nodes,
    eventListeners: counters.jsEventListeners,
    visibilityListeners: listeners.result.value,
  };
}

async function snapshot(protocol: CDPSession, path: string) {
  if (process.env.MECA_UI_HEAP_SNAPSHOTS !== '1') return;
  const chunks: string[] = [];
  const collect = ({ chunk }: { chunk: string }) => chunks.push(chunk);
  protocol.on('HeapProfiler.addHeapSnapshotChunk', collect);
  try {
    await protocol.send('HeapProfiler.takeHeapSnapshot');
    await writeFile(path, chunks.join(''));
  } finally {
    protocol.off('HeapProfiler.addHeapSnapshotChunk', collect);
  }
}

test('live output, settings, editor and image previews release their view-owned resources', async ({
  page,
  context,
  server,
}, info) => {
  test.setTimeout(120000);
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.addInitScript(() => {
    const active = new Set<string>();
    const create = URL.createObjectURL.bind(URL);
    const revoke = URL.revokeObjectURL.bind(URL);
    URL.createObjectURL = (value) => {
      const url = create(value);
      active.add(url);
      return url;
    };
    URL.revokeObjectURL = (url) => {
      active.delete(url);
      revoke(url);
    };
    Object.assign(window, { mecaPreviewURLs: active });
  });
  const protocol = await context.newCDPSession(page);
  await protocol.send('Performance.enable');
  try {
    await connectBrowser(page, server);
    await create(page);
    const samples = [await sample(page, protocol, 'empty')];
    await send(page, 'THINKING_FIXTURE resource lifetime');
    await expect(
      page.locator('[data-testid="live-output"] [data-testid="thinking"]')
    ).toContainText('Inspect');
    samples.push(await sample(page, protocol, 'live'));
    expect(required(samples.at(-1)).visibilityListeners).toBe(
      required(samples[0]).visibilityListeners
    );
    await page.request.post(`${server.provider}/test/release-thinking`);
    await expect(page.locator('[data-testid="live-output"]')).toHaveCount(0);
    await expect(page.locator('[data-testid="history-rows"]')).toContainText(
      'Completed: THINKING_FIXTURE resource lifetime'
    );
    samples.push(await sample(page, protocol, 'completed'));

    // Astryx shares named Highlight buckets; DOM ownership belongs to their ranges.
    const ranges = () =>
      page.evaluate(() =>
        [...CSS.highlights.values()].reduce((total, ranges) => total + ranges.size, 0)
      );
    const cycle = async () => {
      await page.getByRole('button', { name: '설정', exact: true }).click();
      const dialog = page.getByRole('dialog', { name: '설정', exact: true });
      await expect(dialog).toBeVisible();
      await dialog.getByRole('button', { name: '닫기', exact: true }).click();
      await expect(dialog).toBeHidden();
      await page.getByRole('tab', { name: '파일', exact: true }).click();
      await page.getByRole('button', { name: 'sample.go', exact: true }).click();
      await expect(page.locator('[data-editor-mode] textarea')).toBeVisible();
      await expect.poll(ranges).toBeGreaterThan(0);
      await page.getByRole('tab', { name: '대화', exact: true }).click();
      await expect(page.locator('[data-editor-mode] textarea')).toHaveCount(0);
      await expect.poll(ranges).toBe(0);
    };
    await cycle();
    await cycle();
    const warm = await sample(page, protocol, 'warmed');
    samples.push(warm);
    await snapshot(protocol, info.outputPath('warmed.heapsnapshot'));
    for (let index = 0; index < 30; index++) {
      await cycle();
      if (index === 4 || index === 9 || index === 29)
        samples.push(await sample(page, protocol, `cycles-${index + 1}`));
    }
    const settled = required(samples.at(-1));
    const steady = required(samples.find((value) => value.label === 'cycles-10'));
    await snapshot(protocol, info.outputPath('cycled.heapsnapshot'));
    expect(settled.visibilityListeners).toBe(warm.visibilityListeners);
    expect(settled.highlightTypes).toBe(warm.highlightTypes);
    expect(settled.highlightRanges).toBe(0);
    expect(settled.elements).toBeLessThanOrEqual(warm.elements + 16);
    expect(settled.documents).toBe(steady.documents);
    expect(settled.domNodes).toBeLessThanOrEqual(steady.domNodes + 64);
    expect(settled.eventListeners).toBeLessThanOrEqual(steady.eventListeners + 16);
    // Initial cycles populate lazy code and browser caches. Compare the later
    // twenty cycles separately, allowing 2MiB of measured runtime variation.
    expect(settled.retainedHeapBytes - steady.retainedHeapBytes).toBeLessThan(2 * 1024 * 1024);
    await expect(page.locator('.astryx-banner[data-status=error]')).toHaveCount(0);

    await page.getByRole('button', { name: '첨부 및 스킬', exact: true }).click();
    const choosing = page.waitForEvent('filechooser');
    await page.getByRole('menuitem', { name: '이미지 첨부', exact: true }).click();
    await (await choosing).setFiles({
      name: 'lifetime.png',
      mimeType: 'image/png',
      buffer: await readFile(join(server.home, 'fixture.png')),
    });
    const preview = page.locator('[data-slot="composer-image"]');
    await expect(preview.locator('img')).toHaveAttribute('src', /^blob:/);
    const attached = await sample(page, protocol, 'image-attached');
    samples.push(attached);
    expect(attached.previewURLs).toBe(1);
    expect(attached.inputFiles).toBe(0);
    await preview.hover();
    await page.getByRole('button', { name: /^lifetime\.png / }).click();
    await expect(preview).toHaveCount(0);
    await expect
      .poll(() => page.evaluate(() => (Reflect.get(window, 'mecaPreviewURLs') as Set<string>).size))
      .toBe(0);
    samples.push(await sample(page, protocol, 'image-removed'));
    const report = info.outputPath('browser-resource-lifetime.json');
    await writeFile(report, JSON.stringify(samples, null, 2));
    await info.attach('browser-resource-lifetime', {
      path: report,
      contentType: 'application/json',
    });
  } finally {
    await protocol.detach();
  }
});
