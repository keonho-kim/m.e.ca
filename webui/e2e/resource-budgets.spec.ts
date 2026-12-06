// Purpose: Verify bounded conversation DOM and scoped data refreshes during real browser use.
// Pattern: Functional resource budget checks.
// Usage: Run through the Playwright browser suite.
// Related: cmd/meca/ui_browser_test.go, webui/src/pages/workspace/ui/navigation/session-list.tsx.

import { expect, type Page, type Response } from '@playwright/test';
import { connectBrowser, required, rpc, test, workspaceButton } from '#e2e/fixture';

const archiveTest = test.extend({ archive: true });

test.beforeEach(async ({ page, server: fixture }) => {
  await connectBrowser(page, fixture);
  await workspaceButton(page, 'alpha').waitFor();
});
const operation = (response: Response, key: string) =>
  response.url().endsWith('/v1/command') && !!response.request().postDataJSON()?.[key];
async function create(page: Page) {
  await workspaceButton(page, 'alpha').click();
  const usage = page.waitForResponse((response) => operation(response, 'sessionUsage'));
  const sessions = page.waitForResponse((response) => operation(response, 'listSessions'));
  const workspaces = page.waitForResponse((response) => operation(response, 'listWorkspaces'));
  await page
    .locator('[data-testid="workspace-group"]')
    .filter({ has: page.locator('[data-testid="workspace-name"]', { hasText: 'alpha' }) })
    .getByRole('button', { name: '새 대화', exact: true })
    .click();
  await expect(
    page.getByRole('heading', { name: '어떤 작업을 시작할까요?', exact: true })
  ).toBeVisible();
  await Promise.all([
    (await sessions).finished(),
    (await workspaces).finished(),
    (await usage).finished(),
  ]);
}

test('conversation paging bounds DOM and evicted conversations retain their default model', async ({
  page,
}) => {
  await create(page);
  const cold = page.url();
  await page.evaluate(async () => {
    const invoke = async (operation: object) => {
      const response = await fetch('/v1/command', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Meca-UI': '1' },
        body: JSON.stringify(operation),
      });
      const reply = await response.json();
      if (reply.error) throw Error(reply.error.code);
      return reply;
    };
    const workspaceId = (await invoke({ listWorkspaces: {} })).workspaces.items.find(
      (value: { name: string }) => value.name === 'alpha'
    ).id;
    for (let index = 0; index < 90; index++)
      await invoke({ workspaceId, selectSession: { create: true } });
  });
  const group = page
    .locator('[data-testid="workspace-group"]')
    .filter({ has: page.locator('[data-testid="workspace-name"]', { hasText: 'alpha' }) });
  await group.getByRole('button', { name: '이전 이력 더 보기', exact: true }).waitFor();
  expect(await page.locator('[data-testid="session-row"]').count()).toBeLessThan(25);
  const next = page.waitForResponse(
    (response) =>
      operation(response, 'listSessions') &&
      !!response.request().postDataJSON()?.listSessions.cursor
  );
  await group.getByRole('button', { name: '이전 이력 더 보기', exact: true }).click();
  expect((await (await next).json()).error).toBeUndefined();
  expect(await page.locator('[data-testid="session-row"]').count()).toBeLessThan(25);
  const list = group.getByRole('group', { name: '대화 목록', exact: true });
  const first = list.getByRole('link').first();
  const href = await first.evaluate((node) => {
    if (!(node instanceof HTMLAnchorElement)) throw new Error('Expected a conversation link');
    node.focus();
    return node.getAttribute('href');
  });
  expect(href).toBeTruthy();
  const added = await rpc(
    page,
    { selectSession: { create: true } },
    new URL(cold).pathname.split('/')[3]
  );
  expect(added.state?.session?.id).toBeTruthy();
  await expect(list.locator(`a[href$="/${added.state?.session?.id}"]`)).toBeAttached();
  await list.evaluate((node) => {
    node.scrollTop = node.scrollHeight;
  });
  await expect.poll(() => list.evaluate((node) => node.scrollTop)).toBeGreaterThan(100);
  const retained = list.locator(`a[href=${JSON.stringify(href)}]`);
  await expect(retained).toBeFocused();
  expect(await list.locator('[data-testid="session-row"]').count()).toBeLessThan(25);
  await list.evaluate((node) => {
    node.scrollTop = 0;
  });
  await expect(retained).toBeInViewport();
  await page.goto(cold);
  await page.getByLabel('작업 입력', { exact: true }).fill('Reopened after runtime eviction');
  await page.getByRole('button', { name: /^(전송|보내기)$/, exact: true }).click();
  await expect(page.locator('[data-testid="history-rows"]')).toContainText(
    'Completed: Reopened after runtime eviction'
  );
});

test('a short task avoids repeated state and metadata refreshes', async ({ page }) => {
  await create(page);
  const counts: Record<string, number> = {};
  page.on('request', (request) => {
    if (!request.url().endsWith('/v1/command')) return;
    const key = Object.keys(request.postDataJSON()).find(
      (value) => !['id', 'workspaceId'].includes(value)
    );
    if (key) counts[key] = (counts[key] ?? 0) + 1;
  });
  const sessions = page.waitForResponse((response) => operation(response, 'listSessions'));
  const workspaces = page.waitForResponse((response) => operation(response, 'listWorkspaces'));
  await page.getByLabel('작업 입력', { exact: true }).fill('Performance burst contract');
  await page.getByRole('button', { name: /^(전송|보내기)$/, exact: true }).click();
  await expect(page.locator('[data-testid="history-rows"]')).toContainText(
    'Completed: Performance burst contract'
  );
  await Promise.all([(await sessions).finished(), (await workspaces).finished()]);
  expect(counts.start).toBe(1);
  // Preparing the model can refresh its state and capabilities once.
  for (const operation of ['state', 'capabilities']) {
    expect(counts[operation] ?? 0, operation).toBeLessThanOrEqual(1);
  }
  // Starting and finishing a request can refresh metadata in separate batches.
  for (const operation of ['listSessions', 'listWorkspaces', 'sessionUsage']) {
    expect(counts[operation] ?? 0, operation).toBeLessThanOrEqual(2);
  }
});

test('the composer status line reads resources once and displays completed usage', async ({
  page,
}) => {
  let resources = 0;
  page.on('request', (request) => {
    if (request.url().endsWith('/v1/command') && request.postDataJSON()?.resources) resources++;
  });
  await page.reload();
  await expect(page.getByRole('navigation', { name: '워크스페이스', exact: true })).toBeVisible();
  await create(page);
  await expect(page.locator('[data-testid="execution-status"]')).toBeVisible();
  await expect(page.locator('[data-testid="execution-status"]')).toContainText(/입력 0.*출력 0/);
  await expect.poll(() => resources).toBe(1);
  await page.getByLabel('작업 입력', { exact: true }).fill('METRICS_FIXTURE');
  await page.getByRole('button', { name: /^(전송|보내기)$/, exact: true }).click();
  await expect(page.locator('[data-testid="completion-summary"]')).toContainText(
    /소요 시간 \d{2}:\d{2}:\d{2}.*입력 13.*출력 7/
  );
  await expect(page.locator('[data-testid="execution-status"]')).toContainText(/입력 13.*출력 7/);
  expect(resources).toBe(1);
});

archiveTest(
  'long Thinking follows the newest output and respects an upward scroll',
  async ({ page, server: fixture }) => {
    await create(page);
    const active = new URL(page.url());
    const archive = active.pathname.replace(/session_[^/]+$/, required(fixture.archiveSession));
    await page.goto(new URL(archive, active).href);
    await expect(page.locator('[data-testid="history-rows"]')).toContainText('Archive message 299');
    const body = page.locator('[data-testid="workspace-body"]');
    await body.hover();
    await page.mouse.wheel(0, -600);
    await expect
      .poll(() => body.evaluate((node) => node.scrollHeight - node.scrollTop - node.clientHeight))
      .toBeGreaterThan(100);
    await page.getByLabel('작업 입력', { exact: true }).fill('LONG_THINKING_FIXTURE');
    await page.getByRole('button', { name: /^(전송|보내기)$/, exact: true }).click();
    const reasoning = page.locator('[data-testid="live-output"] [data-testid="thinking"]');
    const gap = () =>
      body.evaluate((node) => node.scrollHeight - node.scrollTop - node.clientHeight);
    await expect(reasoning).toContainText('First reasoning tail');
    await expect.poll(gap).toBeLessThan(12);
    await reasoning.evaluate((node) => {
      const state = {
        rewound: false,
        observer: new MutationObserver(() => {
          if (!node.textContent.includes('First reasoning tail')) state.rewound = true;
        }),
      };
      state.observer.observe(node, { childList: true, characterData: true, subtree: true });
      Object.assign(window, { reasoningReveal: state });
    });
    await page.request.post(`${fixture.provider}/test/expand-thinking`);
    await expect(reasoning).toContainText('Second reasoning tail');
    expect(
      await page.evaluate(() => {
        const state = Reflect.get(window, 'reasoningReveal') as {
          rewound: boolean;
          observer: MutationObserver;
        };
        state.observer.disconnect();
        return state.rewound;
      })
    ).toBe(false);
    await expect.poll(gap).toBeLessThan(12);
    await expect(
      reasoning.getByRole('button', { name: '전체 텍스트 보기', exact: true })
    ).toHaveCount(0);
    await body.hover();
    await page.mouse.wheel(0, -600);
    await expect.poll(gap).toBeGreaterThan(100);
    const previous = await body.evaluate((node) => node.scrollTop);
    await page.request.post(`${fixture.provider}/test/finish-thinking`);
    await expect(reasoning).toContainText('Third reasoning tail');
    await expect.poll(() => body.evaluate((node) => node.scrollTop)).toBeCloseTo(previous, 0);
    await page.getByRole('button', { name: '작업 중지', exact: true }).click();
  }
);

test('collapsed reasoning removes its Markdown while the request continues', async ({ page }) => {
  await create(page);
  await page.getByLabel('작업 입력', { exact: true }).fill('THINKING_FIXTURE performance');
  await page.getByRole('button', { name: /^(전송|보내기)$/, exact: true }).click();
  const stop = page.getByRole('button', { name: '작업 중지', exact: true });
  await expect(stop).toBeVisible();
  try {
    const reasoning = page.locator('[data-testid="live-output"] [data-testid="thinking"]');
    const markdown = reasoning.locator('[data-tone=thinking]');
    await expect(markdown).toContainText('workspace');
    const toggle = reasoning.getByRole('button', { name: '추론', exact: true });
    await toggle.click();
    await expect(markdown).toHaveCount(0);
    await toggle.click();
    await expect(markdown).toContainText('workspace');
    await expect(stop).toBeVisible();
  } finally {
    if (await stop.count()) {
      await stop.click();
      await expect(stop).toBeHidden();
    }
  }
});
