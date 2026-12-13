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
  const skill = palette.getByRole('option').filter({ hasText: '#architecture' });
  await query.fill('#arc');
  await expect(skill).toBeVisible();
  await query.fill('!dir');
  await expect(skill).toBeHidden();
  await expect(palette.getByRole('option').filter({ hasText: '!dir' })).toBeVisible();
  await query.press('ArrowDown');
  await query.press('Enter');
  await expect(page.getByRole('tab', { name: '파일', exact: true })).toHaveAttribute(
    'aria-selected',
    'true'
  );
  await expect(draft).toContainText('Keep this draft');
  await page.getByRole('button', { name: '첨부 및 스킬', exact: true }).click();
  await page.getByRole('menuitem', { name: '명령 및 스킬' }).click();
  await query.fill('#arc');
  await skill.click();
  await expect(draft).toBeFocused();
  await expect(draft).toContainText('Keep this draft');
  await expect(draft).toContainText('architecture');
  await draft.press('Meta+k');
  await expect(query).toBeFocused();
  await query.press('Escape');
  await expect(draft).toBeFocused();
  await expect(draft).toContainText('architecture');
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
  await expect(commands.getByRole('option').filter({ hasText: '!dir' })).toBeVisible();
  await expect(draft).toBeFocused();
  await draft.press('Escape');
  await expect(commands).toBeHidden();
  await draft.fill('Use #arc');
  const skills = page.getByRole('listbox', { name: '스킬' });
  await expect(skills.getByRole('option').filter({ hasText: '#architecture' })).toBeVisible();
  await draft.press('Tab');
  await expect(draft).toContainText('architecture');
  await expect(draft).toContainText('Use ');
  await expect(draft).toBeFocused();
});
