import { expect, test } from "@playwright/test";
import { login, uploadReceipt } from "./helpers";

test.use({ hasTouch: true });

// Runs after the desktop flow (file order), so the account exists.
test("warnings explain themselves on hover and on the opened receipt", async ({ page }) => {
  await login(page);
  await uploadReceipt(page, "warned.png", 201);
  await expect(page).toHaveURL(/\/receipts\/\d+/);

  const why = page.getByText("Ohne Datum gehört der Beleg zu keinem Monat und kann nicht geprüft werden.");
  for (const path of ["/", "/receipts?status=undated"]) {
    await page.goto(path);
    const row = page.getByRole("link", { name: /warned\.png/ });
    await expect(why).toHaveCount(0);
    await row.getByText("Datum fehlt, bitte eintragen").hover();
    await expect(why).toBeVisible();
  }

  await page.getByRole("link", { name: /warned\.png/ }).click();
  await expect(page).toHaveURL(/\/receipts\/\d+/);
  await page.getByRole("button", { name: "zu prüfen", exact: true }).press("Enter");
  await expect(page.getByText(/Zählt noch nicht/)).toBeVisible();
  for (const size of [
    { width: 1280, height: 720 },
    { width: 360, height: 780 },
  ]) {
    await page.setViewportSize(size);
    await page.reload();
    await expect(why).toBeInViewport({ ratio: 1 });
  }
});

test("a meal day's warnings show in the month and on its receipt", async ({ page }) => {
  await login(page);
  await uploadReceipt(page, "saturday.png", 202);
  await expect(page).toHaveURL(/\/receipts\/\d+/);
  const receipt = page.url();
  await page.fill("#date", "2026-08-15");
  await page.fill("#total", "8,00");
  await page.getByRole("button", { name: "Prüfen & weiter" }).click();
  await expect(page.getByText("Beleg geprüft").first()).toBeVisible();

  await page.goto("/month/2026-08");
  const weekendWhy = page.getByText(/Den Zuschuss gibt es nur für Arbeitstage/);
  await page.getByText("Wochenende", { exact: true }).hover();
  await expect(weekendWhy).toBeVisible();

  await page.getByRole("checkbox", { name: "Arbeitstage nachweisen" }).click();
  const notCountedWhy = page.getByText(/im Kalender ist dieser Tag kein Arbeitstag/);
  await page.getByText("nicht angesetzt", { exact: true }).hover();
  await expect(notCountedWhy).toBeVisible();

  // Touch screens have no hover: a tap opens the same explanation.
  await page.reload();
  await page.getByText("nicht angesetzt", { exact: true }).tap();
  await expect(notCountedWhy).toBeVisible();

  await page.goto(receipt);
  await expect(weekendWhy).toBeInViewport({ ratio: 1 });
  await expect(notCountedWhy).toBeInViewport({ ratio: 1 });

  await page.route("**/api/months/2026-08", (route) => route.fulfill({ status: 500 }));
  await page.reload();
  await expect(page.getByText("Die Hinweise zum Essenstag konnten nicht geladen werden.")).toBeVisible();
});
