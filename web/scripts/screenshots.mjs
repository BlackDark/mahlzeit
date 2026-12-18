#!/usr/bin/env node
// Generates dark-theme desktop and mobile README screenshots into docs/assets/.
import { execFileSync, spawn } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, statSync } from "node:fs";
import { createRequire } from "node:module";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const root = resolve(here, "../..");
const require = createRequire(resolve(here, "../package.json"));
const { chromium } = require("@playwright/test");

function freePort() {
  return new Promise((res, rej) => {
    const s = createServer();
    s.listen(0, "127.0.0.1", () => {
      const { port } = s.address();
      s.close(() => res(port));
    });
    s.on("error", rej);
  });
}

async function waitHealthy(url) {
  for (let i = 0; i < 60; i++) {
    try {
      const r = await fetch(`${url}/healthz`);
      if (r.ok) return;
    } catch {}
    await new Promise((r) => setTimeout(r, 250));
  }
  throw new Error(`server did not become healthy at ${url}`);
}

const dataDir = mkdtempSync(join(tmpdir(), "mahlzeit-shots-"));
const outDir = join(root, "docs/assets");
mkdirSync(outDir, { recursive: true });

const port = await freePort();
const baseURL = `http://127.0.0.1:${port}`;
const bin = process.env.MAHLZEIT_BIN || join(root, "bin/mahlzeit");
const env = { ...process.env };
for (const k of [
  "MAHLZEIT_SETUP_TOKEN_FILE",
  "MAHLZEIT_OIDC_ISSUER",
  "MAHLZEIT_IMAP_HOST",
  "MAHLZEIT_WEBDAV_URL",
  "MAHLZEIT_EXTRACT_PROVIDER",
  "ANTHROPIC_API_KEY",
  "ANTHROPIC_API_KEY_FILE",
]) {
  delete env[k];
}
Object.assign(env, {
  MAHLZEIT_DATA_DIR: dataDir,
  MAHLZEIT_LISTEN: `127.0.0.1:${port}`,
  MAHLZEIT_BASE_URL: baseURL,
  MAHLZEIT_SETUP_TOKEN: "shots-setup-token",
});

const server = spawn(bin, [], { env, stdio: "inherit" });

try {
  await waitHealthy(baseURL);
  const browser = await chromium.launch({
    executablePath: process.env.PW_CHROMIUM_PATH || undefined,
  });

  try {
    const context = await browser.newContext({
      viewport: { width: 1440, height: 900 },
      locale: "en-US",
      timezoneId: "Europe/Berlin",
      colorScheme: "dark",
    });
    const page = await context.newPage();

    // Setup account and company settings via UI so cookies and theme are real.
    await page.goto(`${baseURL}/setup`);
    await page.fill("#token", "shots-setup-token");
    await page.fill("#name", "Alex Example");
    await page.fill("#username", "alex");
    await page.fill("#password", "correct-horse-battery");
    await page.click("button[type=submit]");
    await page.waitForURL(/\/settings/);
    await page.fill("#company", "Example GmbH");
    await page
      .locator("form")
      .filter({ has: page.locator("#company") })
      .locator('button[type="submit"]')
      .click();
    await page.waitForTimeout(300);

    // Import realistic sample receipts for 2026-06 via JSON data receipt upload.
    const month = "2026-06";
    const sampleReceipts = [
      { date: `${month}-02`, total: 8.9, merchant: "Bäckerei Müller" },
      { date: `${month}-03`, total: 11.4, merchant: "Trattoria Roma" },
      { date: `${month}-04`, total: 6.5, merchant: "REWE City" },
      { date: `${month}-05`, total: 9.8, merchant: "Suppenküche Mitte" },
      { date: `${month}-08`, total: 12.2, merchant: "Bistro Nord" },
      { date: `${month}-09`, total: 7.95, merchant: "Asia Imbiss" },
      { date: `${month}-10`, total: 8.4, merchant: "Café Sonnenschein" },
      { date: `${month}-11`, total: 5.9, merchant: "Edeka Markt" },
    ];
    await page.goto(`${baseURL}/`);
    await page
      .getByTestId("receipt-input")
      .first()
      .setInputFiles({
        name: "june-receipts.json",
        mimeType: "application/json",
        buffer: Buffer.from(JSON.stringify(sampleReceipts)),
      });
    await page.waitForTimeout(800);

    // Confirm each pending receipt via API so the monthly summary is populated.
    const listRes = await page.request.get(`${baseURL}/api/receipts`);
    const receipts = await listRes.json();
    for (const r of receipts) {
      if (r.status === "pending") {
        const res = await page.request.post(`${baseURL}/api/receipts/${r.id}/check`, {
          data: {
            date: r.date || r.extracted?.date,
            total: r.total || r.extracted?.total,
            merchant: r.merchant || r.extracted?.merchant || "",
            note: r.note ?? "",
          },
        });
        if (!res.ok()) {
          throw new Error(`check receipt ${r.id} failed: ${res.status()} ${await res.text()}`);
        }
      }
    }

    // Ensure dark mode & English UI for README screenshots.
    await page.evaluate(() => {
      localStorage.setItem("mahlzeit-theme", "dark");
      document.documentElement.classList.add("dark");
    });

    await page.goto(`${baseURL}/month/${month}`, { waitUntil: "networkidle" });
    await page.waitForTimeout(400);
    const heroPng = join(dataDir, "hero.png");
    await page.screenshot({ path: heroPng, fullPage: false });

    const mobileCtx = await browser.newContext({
      viewport: { width: 390, height: 844 },
      deviceScaleFactor: 2,
      locale: "en-US",
      timezoneId: "Europe/Berlin",
      colorScheme: "dark",
      storageState: await context.storageState(),
    });
    const mobilePage = await mobileCtx.newPage();
    await mobilePage.goto(`${baseURL}/month/${month}`, { waitUntil: "networkidle" });
    await mobilePage.evaluate(() => {
      localStorage.setItem("mahlzeit-theme", "dark");
      document.documentElement.classList.add("dark");
    });
    await mobilePage.waitForTimeout(400);
    const mobilePng = join(dataDir, "mobile.png");
    await mobilePage.screenshot({ path: mobilePng, fullPage: false });

    const heroWebp = join(outDir, "hero.webp");
    const mobileWebp = join(outDir, "mobile.webp");
    execFileSync("cwebp", ["-quiet", "-q", "80", heroPng, "-o", heroWebp]);
    execFileSync("cwebp", ["-quiet", "-q", "80", mobilePng, "-o", mobileWebp]);

    console.log(
      `Wrote hero.webp (${(statSync(heroWebp).size / 1024).toFixed(1)} KB) and mobile.webp (${(statSync(mobileWebp).size / 1024).toFixed(1)} KB)`,
    );
  } finally {
    await browser.close();
  }
} finally {
  server.kill("SIGTERM");
  rmSync(dataDir, { recursive: true, force: true });
}
