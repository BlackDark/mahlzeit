import { expect, test } from "@playwright/test";
import { receiptPng } from "./helpers";

// Runs after the desktop flow (file order), so the account exists. A fixed
// month keeps the benefit values and weekdays stable.
test("a month switches between the 15-day limit and proven working days", async ({ page }) => {
  await page.goto("/login");
  await page.fill("#username", "max");
  await page.fill("#password", "a-long-password");
  await page.getByRole("button", { name: "Anmelden" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page
    .getByTestId("receipt-input")
    .first()
    .setInputFiles({ name: "proof.png", mimeType: "image/png", buffer: receiptPng(9) });
  await expect(page.locator("#date")).toBeVisible();
  await page.fill("#date", "2026-09-15");
  await page.fill("#total", "8,00");
  await page.getByRole("button", { name: "Prüfen & weiter" }).click();
  await expect(page.getByText("Beleg geprüft").first()).toBeVisible();

  await page.goto("/month/2026-09");
  await expect(page.getByText("1 / 15")).toBeVisible();
  const toggle = page.getByLabel("Arbeitstage nachweisen");
  await toggle.click();
  await expect(toggle).toBeChecked();
  await expect(page.getByText("1 von 22 Arbeitstagen")).toBeVisible();

  await page.getByRole("button", { name: "15.09.2026: Arbeitstag" }).click();
  await expect(page.getByRole("button", { name: "15.09.2026: Urlaub" })).toBeVisible();
  await expect(page.getByText("Kein Arbeitstag, nicht angesetzt")).toBeVisible();
  await expect(page.getByText("0 von 21 Arbeitstagen")).toBeVisible();

  await page.setViewportSize({ width: 360, height: 780 });
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
  expect(overflow).toBeLessThanOrEqual(0);

  await toggle.click();
  await expect(toggle).not.toBeChecked();
  await expect(page.getByText("1 / 15")).toBeVisible();
});
