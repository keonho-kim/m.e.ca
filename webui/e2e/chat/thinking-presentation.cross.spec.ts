// Purpose: Verify reasoning finishes visibly before answers and remains manually accessible.
// Pattern: Browser render-order checks with a controlled streaming model.
// Usage: Run the thinking presentation spec against the embedded UI.
// Related: webui/src/pages/workspace/ui/chat/thinking.tsx, cmd/meca/ui_provider_test.go.
import { expect, type Page } from '@playwright/test';
import { connectBrowser, create, send, test } from '#e2e/fixture';

const thinkingTail = 'ORDER_REASONING_END [TODO]';

type RenderTrace = {
  frame: number;
  running: boolean;
  answers: number;
  overlaps: number;
  firstOverlap?: { length: number; start: string; end: string; answer: string };
};

async function watchOrder(page: Page) {
  await page.evaluate((tail) => {
    const trace: RenderTrace = { frame: 0, running: true, answers: 0, overlaps: 0 };
    Object.assign(window, { thinkingRenderTrace: trace });
    const sample = () => {
      const row = [
        ...document.querySelectorAll(
          '[data-testid="live-output"] [data-testid="response-content"]'
        ),
      ].at(-1);
      const thinking = row?.querySelector('[data-testid="thinking"] .astryx-markdown');
      const answer = row?.querySelector(':scope > .astryx-markdown');
      if (answer?.textContent.trim()) {
        trace.answers++;
        if (thinking && !thinking.textContent.includes(tail)) {
          trace.overlaps++;
          trace.firstOverlap ??= {
            length: thinking.textContent.length,
            start: thinking.textContent.slice(0, 80),
            end: thinking.textContent.slice(-80),
            answer: answer.textContent.slice(0, 80),
          };
        }
      }
      if (trace.running) trace.frame = requestAnimationFrame(sample);
    };
    trace.frame = requestAnimationFrame(sample);
  }, thinkingTail);
}

async function stopWatching(page: Page) {
  return page.evaluate(() => {
    const trace = Reflect.get(window, 'thinkingRenderTrace') as RenderTrace | undefined;
    if (!trace) return { answers: 0, overlaps: 0, firstOverlap: undefined };
    trace.running = false;
    cancelAnimationFrame(trace.frame);
    return { answers: trace.answers, overlaps: trace.overlaps, firstOverlap: trace.firstOverlap };
  });
}

for (const motion of ['no-preference', 'reduce'] as const) {
  test(`reasoning completes before the answer with ${motion} motion @smoke`, async ({
    page,
    server,
  }, info) => {
    await page.emulateMedia({ reducedMotion: motion });
    await connectBrowser(page, server);
    await create(page);
    await send(page, 'TOOL_CYCLE_FIXTURE THINKING_ORDER_FIXTURE');
    const initial = page.locator('[data-testid="live-output"] [data-testid="thinking"]');
    await expect(initial).toContainText('Stable initial tool reasoning');
    await page.screenshot({ path: info.outputPath('thinking-initial.png') });
    await watchOrder(page);
    try {
      await page.request.post(`${server.provider}/test/start-tool`);
      const current = page
        .locator('[data-testid="live-output"] [data-testid="response-content"]')
        .last();
      await expect(current.locator(':scope > .astryx-markdown')).toContainText(
        'Intermediate response'
      );
      await expect
        .poll(() =>
          page.evaluate(() => (Reflect.get(window, 'thinkingRenderTrace') as RenderTrace).answers)
        )
        .toBeGreaterThan(0);
      const trace = await stopWatching(page);
      expect(
        trace.overlaps,
        `answer frame preceded reasoning: ${JSON.stringify(trace.firstOverlap)}`
      ).toBe(0);
      await expect(current.locator('[data-testid="thinking"] .astryx-markdown')).toContainText(
        thinkingTail
      );
      await current.locator(':scope > .astryx-markdown').scrollIntoViewIfNeeded();
      await page.screenshot({ path: info.outputPath('thinking-before-answer.png') });
      const toggle = current.getByRole('button', { name: '추론', exact: true });
      await expect(toggle).toHaveAttribute('aria-expanded', 'true');
      await toggle.focus();
      await page.keyboard.press('Space');
      await expect(toggle).toHaveAttribute('aria-expanded', 'false');
      await expect(current.locator('[data-testid="thinking"] .astryx-markdown')).toHaveCount(0);
      await page.keyboard.press('Enter');
      await expect(toggle).toHaveAttribute('aria-expanded', 'true');
      await expect(current.locator('[data-testid="thinking"] .astryx-markdown')).toContainText(
        thinkingTail
      );
      await expect(current.locator(':scope > .astryx-markdown')).toContainText(
        'Intermediate response'
      );
      await page.request.post(`${server.provider}/test/finish-tool`);
      await expect(page.getByRole('button', { name: '작업 중지', exact: true })).toBeHidden();
      await expect(page.locator('[data-testid="history-rows"]')).toContainText(
        'Final tool-cycle answer.'
      );
      await expect(
        page
          .locator('[data-testid="history-rows"] [data-testid="thinking"]')
          .last()
          .getByRole('button')
      ).toHaveAttribute('aria-expanded', 'true');
      await page.reload();
      await expect(page.locator('[data-testid="history-rows"]')).toContainText(
        'Final tool-cycle answer.'
      );
      await expect(
        page.locator('[data-testid="history-rows"] [data-testid="thinking"]').last()
      ).toContainText(thinkingTail);
    } finally {
      await stopWatching(page);
    }
  });
}

test('manually collapsed reasoning stays complete after reopening and reconnecting', async ({
  page,
  server,
}) => {
  await connectBrowser(page, server);
  await create(page);
  await send(page, 'THINKING_FIXTURE HOLD_FIXTURE');
  const current = page.locator('[data-testid="live-output"] [data-testid="response-content"]');
  await expect(current.locator('[data-testid="thinking"] .astryx-markdown')).toContainText(
    'the workspace'
  );
  const toggle = current.getByRole('button', { name: '추론', exact: true });
  await toggle.focus();
  await page.keyboard.press('Space');
  await expect(toggle).toHaveAttribute('aria-expanded', 'false');
  await page.request.post(`${server.provider}/test/release-thinking`);
  await expect(current.locator(':scope > .astryx-markdown')).toContainText('Fixture');
  await expect(current.locator('[data-testid="thinking"] .astryx-markdown')).toHaveCount(0);
  await toggle.focus();
  await page.keyboard.press('Enter');
  await expect(current.locator('[data-testid="thinking"] .astryx-markdown')).toContainText(
    'and verify the result. [TODO]'
  );
  await expect(current.locator(':scope > .astryx-markdown')).toContainText('Fixture');
  await page.reload();
  await expect(current.locator(':scope > .astryx-markdown')).toContainText('Fixture');
  await expect(current.locator('[data-testid="thinking"] .astryx-markdown')).toContainText(
    'and verify the result. [TODO]'
  );
  await page.getByRole('button', { name: '작업 중지', exact: true }).click();
  await expect(page.getByRole('button', { name: '작업 중지', exact: true })).toBeHidden();
  await expect(page.locator('[data-testid="history-rows"]')).toContainText(
    'and verify the result.'
  );
});
