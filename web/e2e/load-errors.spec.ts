import { expect, test } from "@playwright/test";
import { login } from "./helpers";

// Runs after the desktop flow (file order), so the account exists.
test("a failed request shows an error instead of an empty page", async ({ page }) => {
  await login(page);
  await page.route(/\/api\/(months|receipts)(\/|\?|$)/, (route) =>
    route.fulfill({ status: 500, json: { status: 500, code: "internal", message: "internal error" } }),
  );
  for (const { path, alerts, empty } of [
    { path: "/", alerts: 2, empty: "Alles geprüft" },
    { path: "/receipts", alerts: 1, empty: "Keine Belege" },
    { path: "/reports", alerts: 1, empty: "Noch keine Monate" },
  ]) {
    await page.goto(path);
    await expect(page.getByRole("alert")).toHaveCount(alerts);
    await expect(page.getByText(empty)).toHaveCount(0);
  }
});
