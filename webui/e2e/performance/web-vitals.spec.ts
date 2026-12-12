// Purpose: Measure startup asset costs, interaction and layout performance in isolated Chromium.
// Pattern: On-demand browser performance measurement.
// Usage: bun run test:performance after building the embedded UI.
// Related: webui/playwright.probes.config.ts, webui/e2e/appearance/browser-quality.cross.spec.ts.
import { readFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { expect, type Page } from '@playwright/test';
import type { Metric } from 'web-vitals';
import { connectBrowser, create, input, test } from '#e2e/fixture';

async function startupSample(page: Page) {
  await page.waitForFunction(() => Reflect.has(window, 'mecaReadyMs'));
  return page.evaluate(async () => {
    await new Promise<void>((resolve) =>
      requestAnimationFrame(() => requestAnimationFrame(() => resolve()))
    );
    const resources = performance.getEntriesByType('resource');
    const scripts = resources.filter((entry) => new URL(entry.name).pathname.endsWith('.js'));
    const styles = resources.filter((entry) => new URL(entry.name).pathname.endsWith('.css'));
    return {
      readyMs: Reflect.get(window, 'mecaReadyMs') as number,
      tabsMs: Reflect.get(window, 'mecaTabsMs'),
      loginFocusMs: Reflect.get(window, 'mecaLoginFocusMs'),
      firstPaintMs: performance.getEntriesByName('first-contentful-paint')[0]?.startTime,
      scriptRequests: scripts.length,
      scriptTransferBytes: scripts.reduce((total, entry) => total + entry.transferSize, 0),
      scriptEncodedBytes: scripts.reduce((total, entry) => total + entry.encodedBodySize, 0),
      styleTransferBytes: styles.reduce((total, entry) => total + entry.transferSize, 0),
      scripts: scripts.map((entry) => new URL(entry.name).pathname.split('/').at(-1)),
    };
  });
}

test('cold login, cold restoration and warm restoration record startup costs', async ({
  page,
  context,
  server,
}, info) => {
  await page.addInitScript(() => {
    // Timestamp inside the page. A Playwright assertion may poll well after the first usable frame.
    const ready = () => {
      observer.disconnect();
      requestAnimationFrame(() =>
        requestAnimationFrame(() => {
          Reflect.set(window, 'mecaReadyMs', performance.now());
        })
      );
    };
    const observer = new MutationObserver(() => {
      if (!document.querySelector('[role="tab"]')) return;
      if (!Reflect.has(window, 'mecaTabsMs')) Reflect.set(window, 'mecaTabsMs', performance.now());
      const input = document.querySelector('[data-testid="composer"] [role="combobox"]');
      if (
        input?.getBoundingClientRect().width &&
        input.getAttribute('aria-disabled') !== 'true' &&
        document.querySelector('[data-testid="workspace-group"]')
      )
        ready();
    });
    observer.observe(document, {
      subtree: true,
      childList: true,
      attributes: true,
      attributeFilter: ['aria-disabled'],
    });
    document.addEventListener(
      'focusin',
      (event) => {
        if (
          event.target instanceof HTMLInputElement &&
          event.target.type === 'password' &&
          Reflect.get(window, 'mecaLoginFocusMs') === undefined
        ) {
          Reflect.set(window, 'mecaLoginFocusMs', performance.now());
          ready();
        }
      },
      true
    );
  });
  const protocol = await context.newCDPSession(page);
  await protocol.send('Network.enable');
  await protocol.send('Network.setCacheDisabled', { cacheDisabled: true });
  try {
    await page.goto(`${server.url}/ui/`);
    const token = page.getByRole('textbox', { name: /^서버 토큰/ });
    await expect(token).toBeFocused();
    const coldLogin = await startupSample(page);
    await token.fill((await readFile(server.tokenFile, 'utf8')).trim());
    await page.getByRole('button', { name: '연결', exact: true }).click();
    const chat = page.getByRole('tab', { name: '대화', exact: true });
    await expect(chat).toBeVisible();
    await page.reload();
    await expect(chat).toBeVisible();
    const coldRestored = await startupSample(page);
    await protocol.send('Network.setCacheDisabled', { cacheDisabled: false });
    // Populate the normal HTTP cache before measuring its next navigation.
    await page.reload();
    await expect(chat).toBeVisible();
    await page.reload();
    await expect(chat).toBeVisible();
    const warmRestored = await startupSample(page);
    await info.attach('startup-costs', {
      body: JSON.stringify({ coldLogin, coldRestored, warmRestored }),
      contentType: 'application/json',
    });
    expect(coldLogin.scriptTransferBytes).toBeGreaterThan(0);
    expect(coldRestored.scriptTransferBytes).toBeGreaterThan(0);
    expect(warmRestored.scriptTransferBytes).toBeLessThan(coldRestored.scriptTransferBytes);
  } finally {
    await protocol.detach();
  }
});

test('editing and switching panels produces local Web Vitals measurements', async ({
  page,
  server,
}, info) => {
  const runtime = await readFile(
    join(dirname(fileURLToPath(import.meta.resolve('web-vitals'))), 'web-vitals.iife.js'),
    'utf8'
  );
  await page.addInitScript({
    content: `${runtime}
      window.__mecaVitals = {};
      const record = ({name, value}) => { window.__mecaVitals[name] = value; };
      webVitals.onCLS(record, {reportAllChanges: true});
      webVitals.onINP(record, {reportAllChanges: true, durationThreshold: 16});
      webVitals.onLCP(record, {reportAllChanges: true});
    `,
  });
  const otherOrigins = new Set<string>();
  const origin = new URL(server.url).origin;
  page.on('request', (request) => {
    const url = new URL(request.url());
    if (['http:', 'https:'].includes(url.protocol) && url.origin !== origin)
      otherOrigins.add(url.origin);
  });
  await connectBrowser(page, server);
  await create(page);
  await input(page).fill('Input responsiveness fixture');
  await page.getByRole('tab', { name: '파일', exact: true }).click();
  await page.getByRole('button', { name: 'sample.go', exact: true }).click();
  await page.getByRole('tab', { name: '대화', exact: true }).click();
  await expect(input(page)).toHaveText('Input responsiveness fixture');
  const readMetrics = () =>
    page.evaluate(
      () => Reflect.get(window, '__mecaVitals') as Partial<Record<Metric['name'], number>>
    );
  await expect.poll(readMetrics, { message: 'Chromium reported CLS, INP and LCP' }).toMatchObject({
    CLS: expect.any(Number),
    INP: expect.any(Number),
    LCP: expect.any(Number),
  });
  const metrics = await readMetrics();
  await info.attach('local-web-vitals', {
    body: JSON.stringify(metrics),
    contentType: 'application/json',
  });
  expect(metrics.CLS).toBeLessThan(0.1);
  expect(metrics.INP).toBeLessThan(250);
  expect(metrics.LCP).toBeGreaterThan(0);
  expect([...otherOrigins]).toEqual([]);
});
