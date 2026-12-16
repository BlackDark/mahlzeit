import { crc32, deflateSync } from "node:zlib";
import { expect, type Locator, type Page } from "@playwright/test";

/** A small synthetic receipt PNG; n varies the bytes. */
export function receiptPng(n: number): Buffer {
  const w = 60;
  const h = 90;
  const raw = Buffer.alloc((w * 3 + 1) * h, 255);
  for (let y = 0; y < h; y++) raw[y * (w * 3 + 1)] = 0; // filter type "none" per row
  for (let y = 10; y < h - 10; y += 8) {
    const len = 20 + ((n * 7 + y) % 30);
    for (let x = 6; x < 6 + len; x++)
      raw.fill(40, y * (w * 3 + 1) + 1 + x * 3, y * (w * 3 + 1) + 1 + x * 3 + 3);
  }
  const chunk = (type: string, data: Buffer) => {
    const len = Buffer.alloc(4);
    len.writeUInt32BE(data.length);
    const td = Buffer.concat([Buffer.from(type), data]);
    const crc = Buffer.alloc(4);
    crc.writeUInt32BE(crc32(td));
    return Buffer.concat([len, td, crc]);
  };
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(w, 0);
  ihdr.writeUInt32BE(h, 4);
  ihdr[8] = 8;
  ihdr[9] = 2;
  return Buffer.concat([
    Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
    chunk("IHDR", ihdr),
    chunk("IDAT", deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0)),
  ]);
}

/** Logs in as the account the desktop flow creates. */
export async function login(page: Page) {
  await page.goto("/login");
  await page.fill("#username", "max");
  await page.fill("#password", "a-long-password");
  await page.getByRole("button", { name: "Anmelden" }).click();
  await expect(page).toHaveURL(/\/$/);
}

/** Uploads a synthetic receipt on the current page, which then opens its check screen. */
export async function uploadReceipt(page: Page, name: string, n: number) {
  await page
    .getByTestId("receipt-input")
    .first()
    .setInputFiles({ name, mimeType: "image/png", buffer: receiptPng(n) });
}

export async function saveCompanySettings(page: Page) {
  await page
    .locator("form")
    .filter({ has: page.locator("#company") })
    .getByRole("button", { name: "Speichern" })
    .click();
  await expect(page.getByText("Gespeichert").first()).toBeVisible();
}

/** Serves n pending receipts from the list endpoint; the rest of the API stays real. */
export async function mockPendingReceipts(page: Page, n: number) {
  const receipts = Array.from({ length: n }, (_, i) => ({
    id: 5000 + i,
    status: "pending",
    source: "upload",
    number: "",
    archived: false,
    filename: `bulk-${i}.png`,
    mime: "image/png",
    pages: 1,
    date: "",
    total: 0,
    mealPrice: 0,
    merchant: `Bäckerei Nr. ${i + 1}`,
    note: "",
    mailFrom: "",
    extraction: "done",
    extracted: {},
    createdAt: new Date().toISOString(),
    checkedAt: "",
    warnings: [],
  }));
  await page.route("**/api/receipts**", async (route) => {
    const url = new URL(route.request().url());
    if (url.pathname === "/api/receipts" && route.request().method() === "GET")
      return route.fulfill({ json: receipts });
    if (/^\/api\/receipts\/\d+\/preview$/.test(url.pathname))
      return route.fulfill({ contentType: "image/png", body: receiptPng(1) });
    return route.fallback();
  });
}

/** Document height, list scroll state and whether the list can be reached by keyboard. */
export async function listMetrics(page: Page, list: Locator) {
  await list.waitFor();
  const box = await list.evaluate((el) => ({
    scrollable: el.scrollHeight > el.clientHeight,
    focusable: (el as HTMLElement).tabIndex >= 0,
    overflowY: getComputedStyle(el).overflowY,
  }));
  const doc = await page.evaluate(() => ({
    height: document.documentElement.scrollHeight,
    viewport: window.innerHeight,
    overflowX: document.documentElement.scrollWidth - window.innerWidth,
  }));
  return { ...box, ...doc };
}
