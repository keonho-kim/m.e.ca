// Purpose: Verify readers can page through dense responses to their final entry.
// Pattern: Browser contract over Astryx's public Markdown extension renderer.
// Usage: Run through the Playwright browser suite.
// Related: webui/src/shared/ui/markdown/pagination.tsx, webui/src/shared/ui/markdown/render-budget.ts.

import { expect } from '@playwright/test';
import { connectBrowser, createInGroup, historyPage, test } from '#e2e/fixture';

test('dense ordered responses expose their last entry inline', async ({
  server: fixture,
  page,
}) => {
  const source = Array.from({ length: 600 }, (_, index) => `${index + 7}. Entry **${index}**`).join(
    '\n'
  );
  const errors: string[] = [];
  page.on('console', (message) => {
    if (message.text().includes('meca-render-pages')) errors.push(message.text());
  });
  await page.route('**/v1/command', async (route) => {
    if (route.request().postDataJSON().history)
      await route.fulfill({
        json: {
          history: historyPage([{ sequence: '1', message: { role: 'assistant', text: source } }]),
        },
      });
    else await route.continue();
  });
  await connectBrowser(page, fixture);
  await createInGroup(page);
  const controls = page.getByRole('group', { name: '본문 페이지', exact: true });
  await expect(controls).toBeVisible();
  const next = controls.getByRole('button', { name: '다음 페이지', exact: true });
  await expect(next).toBeEnabled();
  while (await next.isEnabled()) {
    await next.click();
    await expect(controls).toBeVisible();
    expect(errors).toEqual([]);
  }
  await expect(page.getByText('599', { exact: true })).toBeVisible();
  expect(errors).toEqual([]);
  await expect(page.getByRole('dialog')).toHaveCount(0);
});
