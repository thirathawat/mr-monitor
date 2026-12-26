import AxeBuilder from '@axe-core/playwright';
import type { Page } from '@playwright/test';
import { expect, test } from '../test';

const PAGES = [
  { name: 'the queue', path: '/', text: 'Waiting for you' },
  { name: 'the flow', path: '/flow', text: 'Slowest merges' },
  { name: 'no page', path: '/nowhere', text: 'There is no page' },
];

const findViolations = async (page: Page) => {
  const { violations } = await new AxeBuilder({ page }).analyze();
  return violations.map(({ id, nodes }) => [id, nodes.map((n) => n.html)]);
};

for (const colorScheme of ['light', 'dark'] as const) {
  test.describe(`${colorScheme} colors`, () => {
    test.use({ colorScheme });

    for (const { name, path, text } of PAGES) {
      test(`${name} breaks no rule`, async ({ page }) => {
        await page.goto(path);
        await expect(page.getByText(text).first()).toBeVisible();
        for (const summary of await page.locator('summary').all()) {
          await summary.click();
        }

        expect(await findViolations(page)).toEqual([]);
      });
    }

    test('a problem breaks no rule', async ({ page }) => {
      await page.route('**/api/**', (route) =>
        route.fulfill({
          status: 502,
          json: { error: { code: 'GITLAB_UNAVAILABLE' } },
        }),
      );
      await page.goto('/');
      await expect(page.getByRole('alert')).toBeVisible();

      expect(await findViolations(page)).toEqual([]);
    });
  });
}
