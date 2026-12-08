// Purpose: Run browser performance and resource-lifetime measurements on demand.
// Pattern: Composite Playwright configuration sharing isolated server setup.
// Usage: bun run test:performance.
// Related: webui/playwright.config.ts, webui/e2e/web-vitals.spec.ts, webui/e2e/resource-lifetime.spec.ts.
import { defineConfig } from '@playwright/test';
import browserTests from '#e2e/config';

export default defineConfig({
  ...browserTests,
  testIgnore: [],
  reporter: 'line',
  projects: [
    {
      name: 'performance',
      testMatch: ['**/web-vitals.spec.ts', '**/resource-lifetime.spec.ts'],
      use: { browserName: 'chromium', channel: 'chromium' },
    },
  ],
});
