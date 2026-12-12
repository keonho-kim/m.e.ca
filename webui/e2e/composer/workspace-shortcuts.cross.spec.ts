// Purpose: Verify keyboard command and skill selection.
// Pattern: Portable interaction checks against isolated workspaces.
// Usage: Playwright runs these in Chromium, Firefox and WebKit.
// Related: webui/src/pages/workspace/ui/composer/composer-palette.tsx.
import { expect } from '@playwright/test';
import { connectBrowser, create, input, test } from '#e2e/fixture';

test.use({ bundledSkills: true });

test('command palette filters commands and inserts skills without submitting the draft', async ({
  page,
  server,
}) => {
  await connectBrowser(page, server);
  await create(page);
  const draft = input(page);
  await draft.fill('Keep this draft ');
  await draft.press('Control+k');
  const palette = page.getByRole('dialog', { name: '명령 및 스킬' });
  const query = palette.getByRole('combobox');
  await expect(query).toBeFocused();
  await query.fill('!');
  await expect(palette.getByRole('option')).toHaveCount(6);
  await query.fill('!dir');
  await expect(palette.getByRole('option')).toHaveCount(1);
  await query.press('ArrowDown');
  await query.press('Enter');
  await expect(page.getByRole('tab', { name: '파일', exact: true })).toHaveAttribute(
    'aria-selected',
    'true'
  );
  await expect(draft).toContainText('Keep this draft');
  await page.getByRole('button', { name: '첨부 및 스킬', exact: true }).click();
  await page.getByRole('menuitem', { name: '명령 및 스킬' }).click();
  await query.fill('#dev');
  await palette.getByRole('option').filter({ hasText: '#development' }).click();
  await expect(draft).toBeFocused();
  await expect(draft).toContainText('Keep this draft');
  await expect(draft.locator('[data-astryx-token]')).toHaveCount(1);
  await draft.press('Meta+k');
  await expect(query).toBeFocused();
  await query.press('Escape');
  await expect(draft).toBeFocused();
  await expect(draft.locator('[data-astryx-token]')).toHaveCount(1);
});

test('inline commands and skill mentions keep keyboard focus and surrounding text', async ({
  page,
  server,
}) => {
  await connectBrowser(page, server);
  await create(page);
  const draft = input(page);
  await draft.fill('!');
  const commands = page.getByRole('listbox', { name: '명령' });
  await expect(commands.getByRole('option')).toHaveCount(6);
  await expect(draft).toBeFocused();
  await draft.press('Escape');
  await expect(commands).toBeHidden();
  await draft.fill('Use #dev');
  const skills = page.getByRole('listbox', { name: '스킬' });
  await expect(skills.getByRole('option').filter({ hasText: '#development' })).toBeVisible();
  await draft.press('Tab');
  await expect(draft.locator('[data-astryx-token]')).toHaveCount(1);
  await expect(draft).toContainText('Use ');
  await expect(draft).toBeFocused();
});

test('palette sends only settled skill prefixes and reuses exact results until dismissed', async ({
  page,
  server,
}) => {
  await connectBrowser(page, server);
  await create(page);
  const prefixes: string[] = [];
  page.on('request', (request) => {
    if (!request.url().endsWith('/v1/command')) return;
    const search = request.postDataJSON()?.suggestSkills;
    if (search) prefixes.push(search.prefix ?? '');
  });
  await input(page).press('Control+k');
  const palette = page.getByRole('dialog', { name: '명령 및 스킬' });
  const query = palette.getByRole('combobox');
  const skill = palette.getByRole('option').filter({ hasText: '#development' });
  await expect(skill).toBeVisible();
  await query.pressSequentially('#devel');
  await expect.poll(() => prefixes).toContain('devel');
  await expect(skill).toBeVisible();
  await query.fill('!dir');
  await expect(skill).toHaveCount(0);
  await query.fill('#devel');
  await expect(skill).toBeVisible();
  expect(prefixes).toEqual(['', 'devel']);
  await query.press('Escape');
  await input(page).press('Control+k');
  await expect(skill).toBeVisible();
  expect(prefixes).toEqual(['', 'devel', '']);
});
