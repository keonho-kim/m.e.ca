// Purpose: Keep settings, confirmations, workspace selection and image viewers opaque.
// Pattern: Rendered material contracts across native Astryx modal primitives.
// Usage: Run through the Playwright browser suite.
// Related: webui/src/app/styles/theme.ts, webui/src/pages/workspace/ui/inspection/conversation-inspector.tsx.

import { expect, type Locator } from '@playwright/test';
import { connectBrowser, historyPage, test } from '#e2e/fixture';

async function opaque(layer: Locator) {
  await expect(layer).toBeVisible();
  const material = await layer.evaluate((node) => {
    const style = getComputedStyle(node);
    return {
      background: style.backgroundColor,
      opacity: style.opacity,
      filter: style.backdropFilter,
    };
  });
  expect(material.background).toMatch(/^rgb\(/);
  expect(material.opacity).toBe('1');
  expect(material.filter).toBe('none');
}
test('service modals keep solid surfaces rather than revealing the underlying page', async ({
  server: fixture,
  page,
}) => {
  const image = Buffer.from(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR4nGMQMgn7DwAClAGcHVtGXwAAAABJRU5ErkJggg==',
    'base64'
  );
  await page.route('**/v1/command', async (route) => {
    if (route.request().postDataJSON().history)
      await route.fulfill({
        json: {
          history: historyPage([
            {
              sequence: '1',
              message: { role: 'user', text: 'Image sample.', images: [{ index: 0 }] },
            },
          ]),
        },
      });
    else await route.continue();
  });
  await page.route('**/images/1/0*', (route) =>
    route.fulfill({ body: image, contentType: 'image/png' })
  );
  await connectBrowser(page, fixture);
  await page
    .locator('[data-testid="workspace-group"]')
    .filter({ has: page.locator('[data-testid="workspace-name"]', { hasText: 'alpha' }) })
    .getByRole('button', { name: '새 대화', exact: true })
    .click();
  await expect(page.getByText('Image sample.', { exact: true })).toBeVisible();
  await page.getByRole('button', { name: '설정', exact: true }).click();
  const settings = page.getByRole('dialog', { name: '설정', exact: true });
  await opaque(settings);
  await settings.getByRole('textbox', { name: /^Base URL/ }).fill(`${fixture.provider}/v1`);
  await settings.getByRole('combobox', { name: /^모델 ID/ }).click();
  await page.getByRole('option', { name: 'fixture-model', exact: true }).click();
  await settings.getByRole('button', { name: '저장', exact: true }).click();
  const confirmation = page.getByRole('alertdialog');
  await opaque(confirmation);
  await confirmation.getByRole('button', { name: '아니오', exact: true }).click();
  await settings.getByRole('button', { name: '저장', exact: true }).click();
  await confirmation.getByRole('button', { name: '네', exact: true }).click();
  await expect(settings).toHaveCount(0);
  await page.getByRole('button', { name: '워크스페이스 추가', exact: true }).click();
  await opaque(page.getByRole('dialog', { name: '워크스페이스 추가', exact: true }));
  await page.keyboard.press('Escape');
  await page.locator('[data-testid="history-row"] .astryx-thumbnail').click();
  await opaque(page.getByRole('dialog'));
});
