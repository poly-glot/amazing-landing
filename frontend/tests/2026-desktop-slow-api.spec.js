// @ts-check
import { test, expect } from '@playwright/test';

const SURVEY_API = '**/api/v1/survey/**';
const CORS = { 'Access-Control-Allow-Origin': '*' };

test.describe('2026 Desktop slow API', () => {
  test('loader is removed while every boot request is still pending', async ({ page }) => {
    const requested = new Set();
    let released = false;
    let release = () => {};
    const gate = new Promise((resolve) => { release = () => { released = true; resolve(undefined); }; });

    await page.route(SURVEY_API, async (route) => {
      requested.add(new URL(route.request().url()).pathname.split('/')[4]);
      await gate;
      await route.fulfill({ headers: CORS, json: {} });
    });

    await page.goto('/2026/desktop/index.html');

    await expect(page.locator('#main-loader')).toHaveCount(0, { timeout: 4000 });
    expect(released).toBe(false);
    expect([...requested].sort()).toEqual(['products', 'promotion', 'questions', 'stores']);

    release();
  });

  for (const { name, response, destination } of [
    { name: 'missing', response: { json: false }, destination: 'https://uk.azadi.com/' },
    { name: 'unreadable', response: { json: null }, destination: 'https://www.azadi.com/' },
  ]) {
    test(`${name} promotion redirects`, async ({ page }) => {
      await page.route(SURVEY_API, (route) => route.fulfill({ headers: CORS, ...response }));
      await page.route(/azadi\.com/, (route) => route.fulfill({ contentType: 'text/html', body: 'redirected' }));

      await page.goto('/2026/desktop/index.html');

      await page.waitForURL(destination);
    });
  }
});
