import { expect, test } from "@playwright/test";
import { receiptPng } from "./helpers";

// Runs after the desktop flow (file order), so the account exists. A fixed
// month keeps the benefit values stable.
test("deducting the own payment lowers the taxable part, not the payout", async ({ page }) => {
  await page.goto("/login");
  await page.fill("#username", "max");
  await page.fill("#password", "a-long-password");
  await page.getByRole("button", { name: "Anmelden" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page
    .getByTestId("receipt-input")
    .first()
    .setInputFiles({ name: "own.png", mimeType: "image/png", buffer: receiptPng(13) });
  await expect(page.locator("#date")).toBeVisible();
  await expect(page.getByText("Nur die Mahlzeit, ohne andere Artikel")).toBeVisible();
  await page.fill("#date", "2026-05-12");
  await page.fill("#total", "9,00");
  await page.getByRole("button", { name: "Prüfen & weiter" }).click();
  await expect(page.getByText("Beleg geprüft").first()).toBeVisible();

  await page.goto("/month/2026-05");
  await expect(page.getByText("3,24 €")).toBeVisible();

  const toggleAndOpenMonth = async () => {
    await page.goto("/settings");
    await expect(page.getByText("Nur den Preis der Mahlzeit erfassen")).toBeVisible();
    await page.getByLabel("Eigenanteil vom Sachbezugswert abziehen").click();
    await page
      .locator("form")
      .filter({ has: page.locator("#company") })
      .getByRole("button", { name: "Speichern" })
      .click();
    await expect(page.getByText("Gespeichert").first()).toBeVisible();
    await page.goto("/month/2026-05");
    await expect(page.getByText("7,67 €").first()).toBeVisible();
  };

  await toggleAndOpenMonth();
  await expect(page.getByText("4,57 €")).toBeVisible();
  await toggleAndOpenMonth();
  await expect(page.getByText("3,24 €")).toBeVisible();
});
