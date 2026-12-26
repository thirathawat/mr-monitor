import { GITLAB_URL } from '../environment';
import { expect, test } from '../test';

test.beforeEach(({ page }) => page.goto('/'));

test('a snoozed merge request stays away until it is woken up', async ({
  page,
}) => {
  const yours = page.getByRole('region', { name: /^Waiting for you/ });
  const link = page.getByRole('link', { name: 'Let people search by barcode' });
  await expect(yours.getByRole('link').first()).toBeVisible();

  await page
    .getByRole('button', { name: 'Snooze Let people search by barcode' })
    .press('Enter');
  await expect(
    page.getByText('Snoozed “Let people search by barcode” until it changes.'),
  ).toBeFocused();

  await page.reload();
  await expect(yours.getByRole('link').first()).toBeVisible();
  await expect(link).toBeHidden();

  await page.getByText(/^Snoozed/).click();
  await page
    .getByRole('button', { name: 'Wake up Let people search by barcode' })
    .click();
  await expect(yours.filter({ has: link })).toBeVisible();
});

test('a merge request behind a link can be followed', async ({ page }) => {
  const field = page.getByRole('textbox', { name: 'Link to a merge request' });

  await field.fill('https://git.example.com/platform/gateway');
  await field.press('Enter');
  await expect(page.getByRole('alert')).toHaveText(
    'That is not a link to a merge request of this GitLab.',
  );

  await field.fill(`${GITLAB_URL}/platform/gateway/-/merge_requests/7/diffs`);
  await field.press('Enter');
  await expect(
    page.getByRole('link', { name: 'Limit requests of each client' }),
  ).toBeVisible();
  await expect(field).toHaveValue('');
});

test('fast typing in the search loses no letter', async ({ page }) => {
  const field = page.getByRole('searchbox', { name: 'Search' });

  await field.pressSequentially('barcoe');
  await field.press('ArrowLeft');
  await field.pressSequentially('d');

  await expect(field).toHaveValue('barcode');
  await expect(page).toHaveURL('/?search=barcode');
  await expect(page.getByRole('main').getByRole('listitem')).toHaveCount(1);
});

test('a row tells its base and the watched branches', async ({ page }) => {
  const row = (title: string) =>
    page.getByRole('listitem').filter({ hasText: title });

  await expect(row('Count stock in the time zone of the store')).toContainText(
    'Stacked on !42',
  );
  await expect(row('Count stock in the time zone of the store')).toContainText(
    'On beta',
  );
  await expect(row('Export orders as a spreadsheet')).toContainText(
    'Older version on beta',
  );
  await expect(row('Send receipts from a queue')).toContainText('Not on beta');
});
