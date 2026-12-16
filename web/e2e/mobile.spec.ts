import { expect, test } from "@playwright/test";
import { login, uploadReceipt } from "./helpers";

// Runs after the desktop flow, so the account and a closed month exist.
test("every screen fits 360 px without horizontal scrolling", async ({ page }) => {
  await login(page);
  // An undated receipt row must fit too, not just the empty state.
  await uploadReceipt(page, "mobile-undated-with-a-rather-long-file-name.png", 91);
  await expect(page).toHaveURL(/\/receipts\/\d+/);
  // Each screen proves it rendered before its width is measured.
  const screens: [string, RegExp][] = [
    ["/", /Dein Essenszuschuss in diesem Monat/],
    ["/receipts", /Keine Belege|zu prüfen|geprüft/],
    ["/receipts?status=undated", /mobile-undated-with-a-rather-long-file-name/],
    ["/month", /Zusammenfassung/],
    ["/month/2026-06", /Als ausgezahlt markieren/],
    ["/reports", /Monatsberichte zum Archivieren/],
    ["/settings", /Firma und Versteuerung/],
    ["/settings?section=account", /^Profil$/],
    ["/settings?section=integrations", /^Mail-Eingang$/],
    ["/settings?section=imports", /^Import-Protokoll$/],
    ["/receipts/1", /Geprüft am/],
  ];
  for (const [path, marker] of screens) {
    await page.goto(path);
    await expect(page.locator("main").getByText(marker).first()).toBeVisible();
    await page.waitForLoadState("networkidle");
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    expect(overflow, path).toBeLessThanOrEqual(0);
    // Cards hide their overflow, so cut-off content does not widen the page.
    const clipped = await page
      .locator("[data-slot=card]")
      .evaluateAll((cards) => cards.filter((c) => c.scrollWidth > c.clientWidth).length);
    expect(clipped, `${path}: cards with cut-off content`).toBe(0);
  }
  await expect(page.getByRole("navigation", { name: "Hauptnavigation" }).last()).toBeVisible();
});

test("the receipt filters fit 360 px with every filter active", async ({ page }) => {
  await login(page);
  for (const path of [
    "/receipts?status=pending&reading=active&source=folder&warnings=true",
    "/receipts?status=undated&reading=active&source=folder&warnings=true",
    "/receipts?status=undated&source=upload&warnings=true",
  ]) {
    await page.goto(path);
    await expect(page.getByRole("combobox", { name: "Quelle" })).toHaveValue(/folder|upload/);
    await page.waitForLoadState("networkidle");
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    expect(overflow, path).toBeLessThanOrEqual(0);
  }
});
