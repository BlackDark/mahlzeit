import { expect, test } from "@playwright/test";
import { login, saveCompanySettings, uploadReceipt } from "./helpers";

// Runs after the desktop flow (file order), so the account exists. A fixed
// month keeps the benefit values stable.
test("deducting the own payment lowers the taxable part, not the payout", async ({ page }) => {
  await login(page);

  await uploadReceipt(page, "own.png", 13);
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
    await page.getByRole("checkbox", { name: "Eigenanteil vom Sachbezugswert abziehen" }).click();
    await saveCompanySettings(page);
    await page.goto("/month/2026-05");
    await expect(page.getByText("7,67 €").first()).toBeVisible();
  };

  await toggleAndOpenMonth();
  await expect(page.getByText("4,57 €")).toBeVisible();
  await toggleAndOpenMonth();
  await expect(page.getByText("3,24 €")).toBeVisible();
});
