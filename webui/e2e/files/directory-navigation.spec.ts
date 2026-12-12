// Purpose: Verify navigation through collapsed directory breadcrumbs.
// Pattern: Rendered directory navigation contracts with real filesystem fixtures.
// Usage: Run through the Playwright browser suite.
// Related: webui/src/pages/workspace/ui/files/directory-breadcrumbs.tsx.
import { mkdir } from 'node:fs/promises';
import { join } from 'node:path';
import { expect } from '@playwright/test';
import { connectBrowser, test } from '#e2e/fixture';

test.beforeEach(async ({ server: fixture }) => {
  await mkdir(join(fixture.projectA, '00-breadcrumb/one/two/three/four/five'), { recursive: true });
});
test('a collapsed breadcrumb opens an ancestor directory', async ({ server: fixture, page }) => {
  await connectBrowser(page, fixture);
  await page.getByRole('tab', { name: '파일', exact: true }).click();
  await page.getByRole('button', { name: '00-breadcrumb', exact: true }).click();
  for (const name of ['one', 'two', 'three', 'four', 'five'])
    await page.getByRole('button', { name, exact: true }).click();
  const trail = page.locator('[data-testid="directory-breadcrumbs"]');
  await expect(trail).toContainText('five');
  await trail.getByRole('button').first().click();
  await page.getByRole('menuitem', { name: 'one', exact: true }).click();
  await expect(page.getByRole('button', { name: 'two', exact: true })).toBeVisible();
});
