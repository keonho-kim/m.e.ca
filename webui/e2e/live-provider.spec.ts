// Purpose: Verify model discovery, saving and streamed Markdown against an explicit LM Studio model.
// Pattern: On-demand browser integration with an external model endpoint.
// Usage: Set MECA_LMSTUDIO_URL and MECA_LMSTUDIO_MODEL, then run bun run test:live-provider.
// Related: webui/playwright.probes.config.ts, webui/e2e/fixture.ts.
import { expect } from '@playwright/test';
import { connectBrowser, create, rpc, send, test } from '#e2e/fixture';

test('a discovered LM Studio model can be saved and render streamed Markdown', async ({
  page,
  server,
}, info) => {
  const endpoint = process.env.MECA_LMSTUDIO_URL;
  const model = process.env.MECA_LMSTUDIO_MODEL;
  if (!endpoint || !model) throw new Error('Set MECA_LMSTUDIO_URL and MECA_LMSTUDIO_MODEL');
  test.setTimeout(120000);
  await connectBrowser(page, server);
  const conversation = new URL(await create(page));
  await page.getByRole('button', { name: '설정', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: '설정', exact: true });
  await dialog.getByRole('combobox', { name: 'Provider', exact: true }).click();
  await page.getByRole('option', { name: 'LM Studio', exact: true }).click();
  await dialog.getByRole('textbox', { name: /^Base URL/ }).fill(endpoint);
  await dialog.getByRole('combobox', { name: /^모델 ID/ }).click();
  const candidate = page.getByRole('option', { name: model, exact: true });
  await candidate.click({ timeout: 15000 });
  await dialog.getByRole('button', { name: '저장', exact: true }).click();
  await page.getByRole('alertdialog').getByRole('button', { name: '네', exact: true }).click();
  await expect(dialog).toBeHidden({ timeout: 30000 });
  const workspace = conversation.pathname.split('/')[3];
  async function answer(prompt: string) {
    const started = page.waitForResponse(
      (response) =>
        response.url().endsWith('/v1/command') && !!response.request().postDataJSON()?.start
    );
    await send(page, prompt);
    const task = (await (await started).json()).task;
    expect(task?.id).toBeTruthy();
    await expect
      .poll(
        async () => (await rpc(page, { taskStatus: { taskId: task.id } }, workspace)).task?.status,
        { timeout: 90000 }
      )
      .toBe('answered');
  }
  await answer('Reply with only OK. Do not use tools.');
  await expect(page.locator('[data-testid="history-rows"]')).toContainText('OK');
  await answer(
    'Do not use tools. Return only Markdown with an H1 titled "Astryx integration", ' +
      'a two-item unordered list (first, second), a table with columns Check and Result ' +
      'and one row (upgrade, OK), and a fenced text block containing "MECA integration". ' +
      'Put each list item, table row and fence delimiter on its own line.'
  );
  // Reasoning can quote the same table/code; inspect the final answer's Markdown only.
  const history = page.locator(
    '[data-testid="history-rows"] [data-testid="response-content"] > .astryx-markdown'
  );
  await expect(
    history.getByRole('heading', { name: 'Astryx integration', exact: true })
  ).toBeVisible();
  await expect(history.getByRole('listitem')).toHaveText(['first', 'second']);
  await expect(history.getByRole('cell', { name: 'upgrade', exact: true })).toBeVisible();
  await expect(history.getByText('MECA integration', { exact: true })).toBeVisible();
  await page.screenshot({ path: info.outputPath('model-markdown.png') });
});
