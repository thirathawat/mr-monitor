import { defineConfig, devices } from '@playwright/test';
import { GITLAB_PORT, GITLAB_URL } from './e2e/environment';

export default defineConfig({
  testDir: 'e2e/specs',
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  use: { trace: 'retain-on-failure' },
  projects: [
    { name: 'chrome', use: devices['Desktop Chrome'] },
    { name: 'firefox', use: devices['Desktop Firefox'] },
    { name: 'safari', use: devices['Desktop Safari'] },
  ],
  webServer: {
    command:
      'go build -o bin/mrmonitor ./cmd/mrmonitor && go build -o bin/fakegitlab ./e2e/fakegitlab && ./bin/fakegitlab',
    env: { PORT: GITLAB_PORT },
    url: GITLAB_URL,
    reuseExistingServer: false,
  },
});
