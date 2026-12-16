import { expect, type Page, test } from "@playwright/test";
import { receiptPng } from "./helpers";

async function toggleMealPrice(page: Page) {
  await page.goto("/settings");
  await page.getByLabel("Preis der Mahlzeit getrennt erfassen").click();
  await page
    .locator("form")
    .filter({ has: page.locator("#company") })
    .getByRole("button", { name: "Speichern" })
    .click();
  await expect(page.getByText("Gespeichert").first()).toBeVisible();
}

// Runs after the desktop flow (file order), so the account exists. The e2e
// server has no reader; the suggestion is added to the API's answer.
test("a separate meal price counts instead of the receipt total", async ({ page }) => {
  await page.goto("/login");
  await page.fill("#username", "max");
  await page.fill("#password", "a-long-password");
  await page.getByRole("button", { name: "Anmelden" }).click();
  await expect(page).toHaveURL(/\/$/);
  await toggleMealPrice(page);

  await page.route(/\/api\/receipts\/\d+$/, async (route) => {
    if (route.request().method() !== "GET") return route.fallback();
    const receipt = await (await route.fetch()).json();
    if (receipt.status === "checked") return route.fulfill({ json: receipt });
    return route.fulfill({
      json: {
        ...receipt,
        date: "2026-04-14",
        total: 1240,
        mealPrice: 600,
        merchant: "REWE",
        extraction: "done",
        extracted: { excludedItems: ["Spülmittel 2,49", "Batterien 3,91"], uncertain: ["mealPrice"] },
      },
    });
  });
  await page.goto("/");
  await page
    .getByTestId("receipt-input")
    .first()
    .setInputFiles({ name: "mixed.png", mimeType: "image/png", buffer: receiptPng(17) });
  await expect(page.locator("#mealPrice")).toHaveValue("6,00");
  await expect(page.getByText("Spülmittel 2,49")).toBeVisible();
  const check = page.getByRole("button", { name: "Prüfen & weiter" });
  await page.fill("#mealPrice", "12,41");
  await expect(page.getByText("darf nicht über dem Gesamtbetrag liegen")).toBeVisible();
  await expect(check).toBeDisabled();
  await page.fill("#mealPrice", "6,50");
  await check.click();
  await expect(page.getByText("Beleg geprüft").first()).toBeVisible();

  await page.goto("/month/2026-04");
  await expect(page.getByText("6,50 €").first()).toBeVisible();
  await expect(page.getByText("7,67 €")).toHaveCount(0);

  await toggleMealPrice(page);
});
