import type { Page } from '@playwright/test';
import { expect, test } from '../test';

const expectNoSidewaysScroll = (page: Page) =>
  expect
    .poll(() =>
      page.evaluate(
        () =>
          document.documentElement.scrollWidth -
          document.documentElement.clientWidth,
      ),
    )
    .toBeLessThanOrEqual(0);

for (const { path, text } of [
  { path: '/', text: 'Waiting for you' },
  { path: '/flow?days=90', text: 'Slowest merges' },
]) {
  test(`${path} fits a narrow screen with large text`, async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 640 });
    await page.goto(path);
    await expect(page.getByText(text).first()).toBeVisible();
    await expectNoSidewaysScroll(page);

    // Sizes are in rem, so this is what the text size of the browser does.
    await page.addStyleTag({ content: 'html { font-size: 200% }' });
    await expectNoSidewaysScroll(page);
  });
}

test('the chart keeps its bars in forced colors', async ({
  page,
  browserName,
}) => {
  test.skip(browserName !== 'chromium', 'Only Chromium can force colors here.');
  await page.emulateMedia({ forcedColors: 'active' });
  await page.goto('/flow');
  const bar = page
    .getByRole('region', { name: 'Merges per day' })
    .getByRole('listitem', { includeHidden: true })
    .first()
    .locator('div');

  await expect(bar).toHaveCSS('forced-color-adjust', 'none');
  await expect(bar).not.toHaveCSS('background-color', 'rgba(0, 0, 0, 0)');
});
