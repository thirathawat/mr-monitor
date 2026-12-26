import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { createInterface } from 'node:readline';
import { test as base } from '@playwright/test';
import { GITLAB_URL } from './environment';

/** Gives each test a server of its own, so that no other one sees its marks. */
export const test = base.extend({
  baseURL: async ({}, use, testInfo) => {
    const server = spawn('./bin/mrmonitor', {
      env: {
        GITLAB_URL,
        GITLAB_TOKEN: 'made-up',
        PORT: '0',
        DATABASE_PATH: testInfo.outputPath('marks.db'),
        WATCHED_BRANCHES: 'beta',
      },
      stdio: ['ignore', 'pipe', 'inherit'],
    });
    const [firstLine] = (await once(
      createInterface({ input: server.stdout }),
      'line',
    )) as [string];
    await use(firstLine.replace(/^.* at /, ''));
    server.kill();
    await once(server, 'exit');
  },
});

export { expect } from '@playwright/test';
