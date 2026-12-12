// Purpose: Verify persisted themes and reduced-motion transitions.
// Pattern: Real browser appearance contracts.
// Usage: Run through the Playwright browser suite.
// Related: webui/src/shared/config/index.ts, webui/src/app/styles/motion.css.

import { expect } from '@playwright/test';
import { connectBrowser, test } from '#e2e/fixture';

test.beforeEach(async ({ page, server: fixture }) => {
  await connectBrowser(page, fixture);
});
test('light is the default and theme changes preserve opacity and the saved preference', async ({
  page,
}) => {
  await page.emulateMedia({ colorScheme: 'dark', reducedMotion: 'no-preference' });
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
  const theme = page.getByRole('button', { name: '화면 테마', exact: true });
  for (const mode of ['dark', 'light']) {
    await theme.click();
    await expect(page.locator('html')).toHaveAttribute('data-theme', mode);
    expect(
      await page.locator('.astryx-app-shell').evaluate((node) => getComputedStyle(node).opacity)
    ).toBe('1');
  }
  await theme.click();
  await page.reload();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.getByRole('button', { name: '화면 테마', exact: true }).click();
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
  await page.getByRole('button', { name: '설정', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: '설정', exact: true });
  expect(await dialog.evaluate((node) => getComputedStyle(node).animationName)).toBe('none');
});
test('sidebar collapse and expansion animate their clipped edge without per-frame width layout', async ({
  page,
}) => {
  await page.emulateMedia({ reducedMotion: 'no-preference' });
  const nav = page.getByRole('navigation', { name: '워크스페이스', exact: true });
  const cdp = await page.context().newCDPSession(page);
  await cdp.send('Animation.enable');
  try {
    for (const label of ['사이드바 접기', '사이드바 펼치기']) {
      // A slow driver can miss the entire transition between click and the first sample.
      await cdp.send('Animation.setPlaybackRate', { playbackRate: 0 });
      await nav.getByRole('button', { name: label, exact: true }).click();
      await page.waitForFunction(() =>
        document
          .getAnimations()
          .some(
            ({ effect }) =>
              effect instanceof KeyframeEffect &&
              effect.target?.matches('.astryx-app-shell-sidenav') &&
              effect.getKeyframes().some((frame) => frame.clipPath)
          )
      );
      const frames = await nav.evaluate((node) => {
        const animations = document
          .getAnimations()
          .filter((a) => a.effect && Number.isFinite(a.effect.getComputedTiming().endTime));
        return Array.from({ length: 30 }, (_, index) => {
          for (const animation of animations) {
            const end = animation.effect?.getComputedTiming().endTime;
            if (typeof end === 'number') animation.currentTime = (end * index) / 29;
          }
          return {
            width: Math.round(node.getBoundingClientRect().width),
            clip: [...document.querySelectorAll('.astryx-app-shell-sidenav')]
              .map((rail) => getComputedStyle(rail).clipPath)
              .join('|'),
          };
        });
      });
      expect(new Set(frames.map((frame) => frame.width)).size).toBeLessThanOrEqual(2);
      expect(new Set(frames.map((frame) => frame.clip)).size).toBeGreaterThan(2);
      await cdp.send('Animation.setPlaybackRate', { playbackRate: 1 });
      await page.evaluate(() =>
        Promise.all(
          document
            .getAnimations()
            .filter((a) => a.effect && Number.isFinite(a.effect.getComputedTiming().endTime))
            .map((a) => a.finished.catch(() => {}))
        )
      );
    }
  } finally {
    await cdp.send('Animation.setPlaybackRate', { playbackRate: 1 });
    await cdp.detach();
  }
});
