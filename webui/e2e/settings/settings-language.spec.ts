// Purpose: Keep retained model feedback in the active interface language.
// Pattern: Browser regression for presentation state and global settings events.
// Usage: Chromium checks language changes received while the model dialog remains open.
// Related: webui/src/pages/workspace/ui/settings/model-form.tsx, webui/src/entities/server-session/model/session.ts.
import { expect } from '@playwright/test';
import { connectBrowser, create, rpc, test } from '#e2e/fixture';

test('model diagnostic feedback follows a language change without reopening the form', async ({
  page,
  server,
}) => {
  await connectBrowser(page, server);
  await create(page);
  await page.getByRole('button', { name: '설정', exact: true }).click();
  const form = page.getByRole('dialog');
  await form.getByRole('button', { name: '연결 진단', exact: true }).click();
  await expect(form).toContainText('응답과 추론 진단을 완료했습니다.');
  await rpc(page, { setSettings: { language: 'fr' } });
  await expect(page.locator('html')).toHaveAttribute('lang', 'fr-FR');
  await expect(form).toContainText('Diagnostic de la réponse et du raisonnement terminé.');
  await expect(form).not.toContainText('응답과 추론 진단을 완료했습니다.');
  await form.locator('.astryx-input-clear-button').hover();
  await expect(page.getByRole('tooltip')).toHaveText('Effacer');
});
