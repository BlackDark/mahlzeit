import { expect, test } from "@playwright/test";
import { login, mockPendingReceipts, pendingReceipts } from "./helpers";

// Runs after the desktop flow, so the account exists.
test.beforeEach(async ({ page }) => {
  await login(page);
});

test("/receipts: a long receipt list uses document scroll without horizontal overflow", async ({ page }) => {
  await mockPendingReceipts(page, 40);
  await page.goto("/receipts");

  await expect(page.getByText("Bäckerei Nr. 1", { exact: true })).toBeVisible();
  await expect(page.getByText("Bäckerei Nr. 40", { exact: true })).toBeAttached();

  const doc = await page.evaluate(() => ({
    scrollable: document.documentElement.scrollHeight > window.innerHeight,
    overflowX: document.documentElement.scrollWidth - window.innerWidth,
  }));
  expect(doc.scrollable).toBe(true);
  expect(doc.overflowX).toBeLessThanOrEqual(0);
});

test("/: pending list shows at most 6 items with a link to all pending receipts across months", async ({
  page,
}) => {
  await page.route("**/api/receipts**", async (route) => {
    const url = new URL(route.request().url());
    if (url.pathname === "/api/receipts" && route.request().method() === "GET") {
      // Honor month filter like the backend: undated receipts are excluded when a month is passed.
      const month = url.searchParams.get("month");
      return route.fulfill({ json: month ? [] : pendingReceipts(12) });
    }
    return route.fallback();
  });
  await page.goto("/");

  const list = page.getByRole("list", { name: "Zu prüfen (12)" });
  await expect(list.locator("li")).toHaveCount(6);
  const showAll = page.getByRole("link", { name: "Alle 12 anzeigen" });
  await expect(showAll).toBeVisible();

  await showAll.click();
  await expect(page).toHaveURL(
    /\/receipts\?.*month=all.*status=pending|\/receipts\?.*status=pending.*month=all/,
  );
  await expect(page.getByText("Bäckerei Nr. 12", { exact: true })).toBeVisible();
});

test("/: few pending receipts show no show-all link", async ({ page }) => {
  await mockPendingReceipts(page, 3);
  await page.goto("/");

  const list = page.getByRole("list", { name: "Zu prüfen (3)" });
  await expect(list.locator("li")).toHaveCount(3);
  await expect(page.getByRole("link", { name: /Alle \d+ anzeigen/ })).toHaveCount(0);
});
