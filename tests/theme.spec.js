const { test, expect } = require('@playwright/test');

// Route a fake http:// URL so the page has a real origin.
// This enables localStorage and window.matchMedia in headless Chromium.
const TEST_URL = 'http://mediplan.test/';

function buildPage() {
    const initScript = `(function() {
      var saved = localStorage.getItem('theme');
      var prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
      if (saved === 'dark' || (!saved && prefersDark)) {
        document.documentElement.setAttribute('data-theme', 'dark');
      } else {
        document.documentElement.setAttribute('data-theme', 'light');
      }
    })();`;

    const toggleScript = `function toggleTheme() {
      var isDark = document.documentElement.getAttribute('data-theme') === 'dark';
      var next = isDark ? 'light' : 'dark';
      document.documentElement.setAttribute('data-theme', next);
      localStorage.setItem('theme', next);
    }`;

    return `<!DOCTYPE html>
<html>
<head><script>${initScript}</script></head>
<body>
  <button id="toggle" onclick="toggleTheme()">Toggle</button>
  <script>${toggleScript}</script>
</body>
</html>`;
}

test.beforeEach(async ({ page }) => {
    await page.route(TEST_URL, route => route.fulfill({
        status: 200,
        contentType: 'text/html',
        body: buildPage(),
    }));
});

test.describe('theme initialisation', () => {
    test('defaults to light when system prefers light and no preference stored', async ({ page }) => {
        await page.emulateMedia({ colorScheme: 'light' });
        await page.goto(TEST_URL);
        await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
    });

    test('defaults to dark when system prefers dark and no preference stored', async ({ page }) => {
        await page.emulateMedia({ colorScheme: 'dark' });
        await page.goto(TEST_URL);
        await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
    });
});

test.describe('theme toggle', () => {
    test('switches from light to dark', async ({ page }) => {
        await page.emulateMedia({ colorScheme: 'light' });
        await page.goto(TEST_URL);
        await page.click('#toggle');
        await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
    });

    test('switches from dark to light', async ({ page }) => {
        await page.emulateMedia({ colorScheme: 'dark' });
        await page.goto(TEST_URL);
        await page.click('#toggle');
        await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
    });
});

test.describe('theme persistence', () => {
    test('stores preference in localStorage after toggle', async ({ page }) => {
        await page.emulateMedia({ colorScheme: 'light' });
        await page.goto(TEST_URL);
        await page.click('#toggle');
        const stored = await page.evaluate(() => localStorage.getItem('theme'));
        expect(stored).toBe('dark');
    });

    test('restores dark preference on reload', async ({ page }) => {
        await page.emulateMedia({ colorScheme: 'light' });
        await page.goto(TEST_URL);
        await page.click('#toggle'); // saves 'dark' to localStorage
        await page.goto(TEST_URL);  // reload — init script reads localStorage
        await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark');
    });

    test('restores light preference on reload', async ({ page }) => {
        await page.emulateMedia({ colorScheme: 'dark' });
        await page.goto(TEST_URL);
        await page.click('#toggle'); // saves 'light' to localStorage
        await page.goto(TEST_URL);  // reload — init script reads localStorage
        await expect(page.locator('html')).toHaveAttribute('data-theme', 'light');
    });
});
