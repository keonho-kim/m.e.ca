// Purpose: Verify the default theme and a saved change across reloads.
// Pattern: Browser preference round trip.
// Usage: Run through the Playwright browser suite.
// Related: webui/src/shared/config/index.ts.

import { expect } from '@playwright/test';
import { connectBrowser, test } from '#e2e/fixture';

test('the light default can be changed and the saved theme survives reload', async ({
  page,
  server,
}) => {
  await connectBrowser(page, server);
  const root = page.locator('html');
  const theme = page.getByRole('button', { name: '화면 테마', exact: true });
  await expect(root).toHaveAttribute('data-theme', 'light');
  await theme.click();
  await expect(root).toHaveAttribute('data-theme', 'dark');
  await page.reload();
  await expect(root).toHaveAttribute('data-theme', 'dark');
  await theme.click();
  await expect(root).toHaveAttribute('data-theme', 'light');
});
