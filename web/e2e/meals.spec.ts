import { expect, test } from "@playwright/test";
import { receiptPng } from "./helpers";

// Runs after the desktop flow (file order), so the account exists. A fixed
// month keeps the benefit values stable.
test("the meal per day can be chosen only when the settings allow it", async ({ page }) => {
  await page.goto("/login");
  await page.fill("#username", "max");
  await page.fill("#password", "a-long-password");
  await page.getByRole("button", { name: "Anmelden" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page
    .getByTestId("receipt-input")
    .first()
    .setInputFiles({ name: "meal.png", mimeType: "image/png", buffer: receiptPng(11) });
  await expect(page.locator("#date")).toBeVisible();
  await page.fill("#date", "2026-07-14");
  await page.fill("#total", "8,00");
  await page.getByRole("button", { name: "Prüfen & weiter" }).click();
  await expect(page.getByText("Beleg geprüft").first()).toBeVisible();

  const setMealChoice = async () => {
    await page.goto("/settings");
    await page.getByLabel("Mahlzeit je Tag wählen").click();
    await page
      .locator("form")
      .filter({ has: page.locator("#company") })
      .getByRole("button", { name: "Speichern" })
      .click();
    await expect(page.getByText("Gespeichert").first()).toBeVisible();
    await page.goto("/month/2026-07");
  };
  const meal = page.getByRole("combobox", { name: "Mahlzeit am 14.07.2026" });

  await page.goto("/month/2026-07");
  await expect(page.getByText("7,67 €").first()).toBeVisible();
  await expect(meal).toHaveCount(0);

  await setMealChoice();
  await meal.selectOption("breakfast");
  await expect(page.getByText("5,47 €").first()).toBeVisible();

  await setMealChoice();
  await expect(page.getByText("7,67 €").first()).toBeVisible();
  await expect(meal).toHaveCount(0);
});
