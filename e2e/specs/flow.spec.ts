import { expect, test } from '../test';

test('the flow remembers its period in the address', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('link', { name: 'Flow' }).click();
  const summary = page.getByRole('region', { name: 'Summary' });
  await expect(summary).toContainText('The 30 days before');

  await page.getByRole('combobox', { name: 'Period' }).selectOption('90');
  await expect(summary).toContainText('The 90 days before');

  await page.reload();
  await expect(summary).toContainText('The 90 days before');
});

test('the chart tells the number of the day under the pointer', async ({
  page,
}) => {
  await page.goto('/flow?days=7');
  const chart = page.getByRole('region', { name: 'Merges per day' });
  await expect(chart).toContainText('Most in a day');

  // The chart is hidden from a screen reader, which gets the table instead.
  await chart.getByRole('listitem', { includeHidden: true }).last().hover();

  await expect(chart).toContainText(/\d merged/);
});
