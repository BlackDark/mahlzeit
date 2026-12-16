import { expect, test } from "@playwright/test";
import { login } from "./helpers";

// Runs after the desktop flow, so the account exists.
test("sidebar shows version link to GitHub", async ({ page }) => {
  await login(page);

  const link = page.locator("[data-slot=sidebar] a[target='_blank']");
  await expect(link).toBeVisible();
  await expect(link).toHaveAttribute(
    "href",
    /^https:\/\/github\.com\/BlackDark\/mahlzeit(\/releases\/tag\/v.+)?$/,
  );
  await expect(link).toHaveAttribute("rel", /noopener/);
});
