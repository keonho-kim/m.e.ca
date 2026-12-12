// Purpose: Keep real team contributions and public speech out of measurement and notice surfaces.
// Pattern: Browser-to-engine contract regression through native tools and persisted history.
// Usage: Run through the Playwright browser suite.
// Related: cmd/meca/ui_team_provider_test.go, webui/src/pages/workspace/ui/chat/team-work-row.tsx.
import { expect } from '@playwright/test';
import { connectBrowser, create, send, test } from '#e2e/fixture';

test('team work and final speech retain their own rows through persistence and reconnect', {
  tag: '@smoke',
}, async ({ server: fixture, page }) => {
  await connectBrowser(page, fixture);
  await create(page);
  const team = page.getByRole('button', { name: '팀 모드', exact: true });
  await team.click();
  await expect(team).toHaveAttribute('aria-pressed', 'true');
  await send(page, 'TEAM_PRESENTATION_FIXTURE: verify the API together and report.');
  await expect(page.locator('[data-testid="completion-row"]')).toHaveCount(1);
  const contributions = page
    .locator('[data-testid="team-contribution"]')
    .filter({ hasText: 'TEAM_WORK_PROSE_CANARY' });
  await expect(contributions).toHaveCount(2);
  await expect(page.locator('[data-testid="chat-content"]')).toContainText(
    'TEAM_FINAL_RESPONSE_CANARY'
  );
  await expect(page.locator('[data-testid="completion-row"]')).not.toContainText(
    /CANARY|TEAM_PRESENTATION/
  );
  await expect(
    page.locator('[data-testid="chat-notice"]').filter({ hasText: /CANARY|TEAM_PRESENTATION/ })
  ).toHaveCount(0);
  await expect(
    page.locator('[data-testid="live-output"] [data-testid="team-contribution"]')
  ).toHaveCount(0);
  await page.reload();
  await expect(contributions).toHaveCount(2);
  await expect(page.locator('[data-testid="completion-row"]')).toHaveCount(1);
  await expect(page.locator('[data-testid="completion-row"]')).not.toContainText(
    /CANARY|TEAM_PRESENTATION/
  );
});
