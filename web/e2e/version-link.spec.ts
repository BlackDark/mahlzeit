import { expect, test } from "@playwright/test";

// Runs after the desktop flow, so the account exists.
test("sidebar shows version link to GitHub", async ({ page }) => {
  await page.goto("/login");
  await page.fill("#username", "max");
  await page.fill("#password", "a-long-password");
  await page.getByRole("button", { name: "Anmelden" }).click();
  await expect(page).toHaveURL(/\/$/);

  const link = page.locator("aside a[target='_blank']");
  await expect(link).toBeVisible();
  await expect(link).toHaveAttribute(
    "href",
    /^https:\/\/github\.com\/BlackDark\/mahlzeit(\/releases\/tag\/v.+)?$/,
  );
  await expect(link).toHaveAttribute("rel", /noopener/);
});
