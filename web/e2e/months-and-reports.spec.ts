import { expect, test } from "@playwright/test";
import { login } from "./helpers";

const sampleMonths = [
  {
    month: "2026-04",
    status: "open",
    paidOn: "",
    payout: 6094,
    days: 8,
    dayLimit: 15,
    proveDays: false,
    workingDays: 0,
    pending: 2,
    reports: [],
  },
  {
    month: "2026-03",
    status: "closed",
    paidOn: "",
    payout: 11505,
    days: 15,
    dayLimit: 15,
    proveDays: false,
    workingDays: 0,
    pending: 0,
    reports: [{ id: 10, version: 1, payout: 11505, reopenReason: "", createdAt: "2026-03-31T12:00:00Z" }],
  },
  {
    month: "2026-01",
    status: "paid",
    paidOn: "2026-01-31",
    payout: 11505,
    days: 15,
    dayLimit: 15,
    proveDays: false,
    workingDays: 0,
    pending: 0,
    reports: [{ id: 9, version: 1, payout: 11505, reopenReason: "", createdAt: "2026-01-31T12:00:00Z" }],
  },
  {
    month: "2025-12",
    status: "paid",
    paidOn: "2025-12-31",
    payout: 7670,
    days: 10,
    dayLimit: 15,
    proveDays: false,
    workingDays: 0,
    pending: 0,
    reports: [{ id: 8, version: 1, payout: 7670, reopenReason: "", createdAt: "2025-12-31T12:00:00Z" }],
  },
];

test.beforeEach(async ({ page }) => {
  await login(page);
  await page.route("**/api/months", async (route) => {
    if (route.request().method() === "GET") return route.fulfill({ json: sampleMonths });
    return route.fallback();
  });
});

test("month detail links to year overview and month cards navigate back to detail", async ({ page }) => {
  await page.goto("/month/2026-04");
  await page.getByRole("link", { name: "Jahresübersicht" }).click();
  await expect(page).toHaveURL(/\/month\/overview\?year=2026/);

  await expect(page.getByRole("heading", { name: "Jahresübersicht", level: 1 })).toBeVisible();
  await expect(page.getByText("291,04 €")).toBeVisible();
  await expect(page.getByText("1 ausgezahlt")).toBeVisible();
  await expect(page.getByText("2 prüfen")).toBeVisible();
  await expect(page.getByText("v1 PDF")).toBeVisible();

  await page.getByRole("link", { name: /März/ }).click();
  await expect(page).toHaveURL(/\/month\/2026-03$/);
});

test("reports defaults to unpaid months, filters paid/all and supports year filtering", async ({ page }) => {
  await page.goto("/reports");

  const table = page.getByRole("table");
  await expect(table).toBeVisible();
  await expect(table.getByRole("link", { name: "April 2026" })).toBeVisible();
  await expect(table.getByRole("link", { name: "März 2026" })).toBeVisible();
  await expect(table.getByRole("link", { name: "Januar 2026" })).toHaveCount(0);

  await page.getByRole("button", { name: "Ausgezahlt (2)" }).click();
  await expect(table.getByRole("link", { name: "Januar 2026" })).toBeVisible();
  await expect(table.getByRole("link", { name: "Dezember 2025" })).toBeVisible();
  await expect(table.getByText("31.01.2026", { exact: true })).toBeVisible();

  await page.getByLabel("Jahr").selectOption("2025");
  await expect(table.getByRole("link", { name: "Dezember 2025" })).toBeVisible();
  await expect(table.getByRole("link", { name: "Januar 2026" })).toHaveCount(0);

  await page.getByRole("button", { name: "Unbezahlt (0)" }).click();
  await expect(page.getByText("Alles ausgezahlt")).toBeVisible();
  await page.getByRole("button", { name: "Ausgezahlte anzeigen" }).click();
  await expect(table.getByRole("link", { name: "Dezember 2025" })).toBeVisible();

  // Direct URL navigation parses numeric year search params cleanly.
  await page.goto("/reports?status=paid&year=2025");
  await expect(table.getByRole("link", { name: "Dezember 2025" })).toBeVisible();
  await expect(table.getByRole("link", { name: "Januar 2026" })).toHaveCount(0);
});
