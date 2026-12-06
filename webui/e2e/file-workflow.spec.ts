// Purpose: Verify one right-side file list, direct editing and wrapped Markdown code blocks.
// Pattern: Browser-to-engine file workflow contracts.
// Usage: Run through the Playwright browser suite.
// Related: cmd/meca/ui_browser_test.go, webui/src/pages/workspace/ui/files/files.tsx.

import { mkdir, readFile, stat, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { expect } from '@playwright/test';
import { connectBrowser, required, test } from '#e2e/fixture';

const filename = 'inline-edit.md';
const source =
  '# Click to edit\n\nCurrent document.\n\n```text\n' +
  'unbrokenIdentifier_'.repeat(100) +
  '\n```\n';
test.beforeEach(async ({ page, server: fixture }) => {
  await writeFile(join(fixture.projectA, filename), source);
  await connectBrowser(page, fixture);
  await expect(page.getByRole('navigation', { name: '워크스페이스', exact: true })).toBeVisible();
  const previous = page.url();
  await page
    .locator('[data-testid="workspace-group"]')
    .filter({ has: page.locator('[data-testid="workspace-name"]', { hasText: 'alpha' }) })
    .getByRole('button', { name: '새 대화', exact: true })
    .click();
  await page.waitForURL((url) => url.href !== previous && url.pathname.includes('/c/session_'));
  await page.getByRole('tab', { name: '파일', exact: true }).click();
});
test('folder navigation keeps one file list to the right of the document', async ({
  page,
  server: fixture,
}) => {
  await mkdir(join(fixture.projectA, 'files-one', 'nested'), { recursive: true });
  await writeFile(join(fixture.projectA, 'files-one', 'nested', 'inside.txt'), 'Nested file');
  await page.getByRole('button', { name: 'files-one', exact: true }).click();
  await page.getByRole('button', { name: 'nested', exact: true }).click();
  await expect(page.locator('[data-testid="directory-column"]')).toHaveCount(1);
  await page.getByRole('button', { name: 'inside.txt', exact: true }).click();
  await expect(page.getByRole('textbox', { name: /inside\.txt$/ })).toBeVisible();
  const files = await page.locator('[data-testid="directory-column"]').boundingBox().then(required);
  const document = await page.locator('[data-testid="file-document"]').boundingBox().then(required);
  expect(files.x).toBeGreaterThanOrEqual(document.x + document.width - 1);
  await expect(page.getByRole('navigation', { name: '워크스페이스', exact: true })).toBeVisible();
  await expect(
    page
      .locator('[data-testid="files-workspace"]')
      .getByRole('toolbar', { name: '파일', exact: true })
  ).toHaveCount(0);
  const listing = page.locator('[data-testid="directory-column"]');
  const refresh = listing.getByRole('button', { name: '새로고침', exact: true });
  await expect(listing.getByText('작업공간', { exact: true })).toBeVisible();
  await expect(refresh).toBeVisible();
  const bounds = await refresh.boundingBox().then(required);
  expect(files.x + files.width - bounds.x - bounds.width).toBeLessThan(20);
  const refreshed = page.waitForResponse(
    (response) =>
      response.url().endsWith('/v1/command') && !!response.request().postDataJSON()?.directory
  );
  await refresh.click();
  await refreshed;
  await expect(
    page
      .locator('[data-testid="file-document"]')
      .getByRole('button', { name: '상위 폴더', exact: true })
  ).toHaveCount(0);
  await listing.getByRole('button', { name: '상위 폴더', exact: true }).click();
  await expect(listing.getByRole('button', { name: 'nested', exact: true })).toBeVisible();
});
test('selecting a file edits directly and clicking Markdown preview restores focused Raw editing', async ({
  server: fixture,
  page,
}) => {
  await page.getByRole('button', { name: filename, exact: true }).click();
  await expect(page.getByRole('button', { name: '파일 편집', exact: true })).toHaveCount(0);
  const editor = page.getByRole('textbox', { name: /inline-edit\.md$/ });
  await expect(editor).toBeVisible();
  await expect(page.getByRole('radio', { name: 'Raw', exact: true })).toBeChecked();
  await editor.fill('# Click to edit\n\n**Unsaved draft**');
  await page.getByRole('button', { name: filename, exact: true }).click();
  await expect(page.getByRole('alertdialog')).toHaveCount(0);
  await expect(page.getByRole('button', { name: '저장', exact: true })).toBeEnabled();
  await page.getByRole('radio', { name: 'Preview', exact: true }).click();
  await page
    .locator('[data-testid="file-document"]')
    .getByRole('heading', { name: 'Click to edit', exact: true })
    .click();
  await expect(page.getByRole('radio', { name: 'Raw', exact: true })).toBeChecked();
  await expect(editor).toBeFocused();
  await editor.pressSequentially('!');
  expect(await readFile(join(fixture.projectA, filename), 'utf8')).toBe(source);
  await page.getByRole('button', { name: '저장', exact: true }).click();
  await expect
    .poll(() => readFile(join(fixture.projectA, filename), 'utf8'))
    .toContain('Unsaved draft');
  await writeFile(join(fixture.projectA, filename), source);
});
test('a long unbroken code token wraps inside the Markdown preview', async ({ page }) => {
  await page.getByRole('button', { name: filename, exact: true }).click();
  await page.getByRole('radio', { name: 'Preview', exact: true }).click();
  const code = page.locator('[data-testid="file-document"] pre code').first();
  await expect(code).toBeVisible();
  const measure = await code.evaluate((element) => {
    const walker = document.createTreeWalker(element, NodeFilter.SHOW_TEXT);
    const rects: DOMRect[] = [];
    for (let node = walker.nextNode(); node; node = walker.nextNode()) {
      const range = document.createRange();
      range.selectNodeContents(node);
      rects.push(...range.getClientRects());
    }
    return {
      lines: new Set(rects.filter((r) => r.width > 0).map((r) => Math.round(r.y))).size,
      right: Math.max(...rects.map((r) => r.right)),
      width: window.innerWidth,
    };
  });
  expect(measure.lines).toBeGreaterThan(1);
  expect(measure.right).toBeLessThanOrEqual(measure.width);
});
test('oversized files retain bounded read-only viewing without an edit action', async ({
  server: fixture,
  page,
}) => {
  await writeFile(join(fixture.projectA, 'large-readonly.txt'), 'bounded text\n'.repeat(200000));
  await page.getByRole('button', { name: 'large-readonly.txt', exact: true }).click();
  await expect(
    page.locator('[data-testid="file-document"]').getByText('읽기 전용', { exact: true })
  ).toBeVisible();
  await expect(page.getByRole('textbox', { name: /large-readonly\.txt$/ })).toHaveCount(0);
  await expect(page.getByRole('button', { name: '파일 편집', exact: true })).toHaveCount(0);
  await expect(page.locator('[data-testid="file-document"] pre code').first()).toContainText(
    'bounded text'
  );
  await writeFile(
    join(fixture.projectA, 'large-readonly.txt'),
    `Changed read-only page\n${'bounded text\n'.repeat(200000)}`
  );
  await page
    .locator('[data-testid="file-document"]')
    .getByRole('button', { name: '새로고침', exact: true })
    .click();
  await expect(page.locator('[data-testid="file-document"] pre code').first()).toContainText(
    'Changed read-only page'
  );
});

test('entry menus add references, rename, drag into a folder and delete', async ({
  page,
  server: fixture,
}) => {
  const directory = 'drag-destination';
  const source = 'drag-source.txt';
  const renamed = 'drag-renamed.txt';
  await mkdir(join(fixture.projectA, directory), { recursive: true });
  await writeFile(join(fixture.projectA, source), 'Move this file\n');
  const listing = page.locator('[data-testid="directory-column"]');
  const menu = (name: string) =>
    listing.getByRole('button', { name: `파일 작업 · ${name}`, exact: true });
  await menu(source).click();
  await page.getByRole('menuitem', { name: '추가하기', exact: true }).click();
  await expect(page.locator('[data-testid="composer"]')).toContainText(source);
  await menu(source).click();
  await page.getByRole('menuitem', { name: '이름 바꾸기', exact: true }).click();
  const rename = page.getByRole('dialog', { name: '이름 바꾸기', exact: true });
  await rename.getByRole('textbox', { name: '이름', exact: true }).fill(renamed);
  await rename.getByRole('button', { name: '저장', exact: true }).click();
  await expect(menu(renamed)).toBeVisible();
  await expect(page.locator('[data-testid="composer"]')).toContainText(renamed);
  const from = await listing
    .getByRole('button', { name: renamed, exact: true })
    .boundingBox()
    .then(required);
  const to = await listing
    .getByRole('button', { name: directory, exact: true })
    .boundingBox()
    .then(required);
  await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2);
  await page.mouse.down();
  await page.mouse.move(to.x + to.width / 2, to.y + to.height / 2, { steps: 15 });
  await page.mouse.up();
  const moved = join(fixture.projectA, directory, renamed);
  await expect.poll(() => readFile(moved, 'utf8').catch(() => '')).toBe('Move this file\n');
  await listing.getByRole('button', { name: directory, exact: true }).click();
  await menu(renamed).click();
  await page.getByRole('menuitem', { name: '삭제하기', exact: true }).click();
  await page
    .getByRole('alertdialog')
    .getByRole('button', { name: '삭제하기', exact: true })
    .click();
  await expect
    .poll(() =>
      stat(moved).then(
        () => true,
        () => false
      )
    )
    .toBe(false);
  await expect(page.locator('[data-testid="composer"]')).not.toContainText(renamed);
});
