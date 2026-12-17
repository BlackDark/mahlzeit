import { expect, type Page, test } from "@playwright/test";
import { login, receiptPng } from "./helpers";

/** Calls an MCP tool the way a stateless 2026-07-28 client does. */
function callTool(page: Page, token: string, name: string, args: Record<string, unknown> = {}) {
  return page.request.post("/mcp", {
    headers: {
      Authorization: `Bearer ${token}`,
      Accept: "application/json, text/event-stream",
      "Mcp-Protocol-Version": "2026-07-28",
      "Mcp-Method": "tools/call",
      "Mcp-Name": name,
    },
    data: {
      jsonrpc: "2.0",
      id: 1,
      method: "tools/call",
      params: {
        name,
        arguments: args,
        _meta: {
          "io.modelcontextprotocol/protocolVersion": "2026-07-28",
          "io.modelcontextprotocol/clientInfo": { name: "e2e", version: "1" },
          "io.modelcontextprotocol/clientCapabilities": {},
        },
      },
    },
  });
}

// Runs after the desktop flow, so the account exists. The uploaded receipt
// is deleted again so later specs see the flow's receipts only.
test("a token gives an agent access until it is deleted", async ({ page }) => {
  await login(page);
  await page.goto("/settings?section=integrations");
  await expect(page.getByLabel("MCP-Adresse")).toHaveValue(/\/mcp$/);
  await expect(page.getByText("Noch keine Tokens.")).toBeVisible();

  await page.getByLabel("Name des neuen Tokens").fill("Claude");
  await page.getByRole("button", { name: "Token erstellen" }).click();
  await expect(page.getByText("Token „Claude“ erstellt.", { exact: false })).toBeVisible();
  const token =
    (await page
      .locator("code")
      .filter({ hasText: /^mahlzeit_/ })
      .textContent()) ?? "";
  expect(token).toMatch(/^mahlzeit_[\w-]{40,}$/);
  await expect(page.getByText("noch nie benutzt")).toBeVisible();

  const upload = await callTool(page, token, "upload_receipt", {
    filename: "agent-lunch.png",
    content: receiptPng(77).toString("base64"),
  });
  expect(upload.status()).toBe(200);
  const text: string = (await upload.json()).result.content[0].text;
  const receipt = JSON.parse(text) as { id: number; status: string };
  expect(receipt.status).toBe("pending");

  await page.reload();
  await expect(page.getByText(/zuletzt benutzt/)).toBeVisible();

  page.once("dialog", (d) => d.accept());
  await page.getByRole("button", { name: "Token Claude löschen" }).click();
  await expect(page.getByText("Noch keine Tokens.")).toBeVisible();
  expect((await callTool(page, token, "list_months")).status()).toBe(401);

  // Deleting the token just created also removes its secret from the screen.
  await page.getByLabel("Name des neuen Tokens").fill("Temp");
  await page.getByRole("button", { name: "Token erstellen" }).click();
  await expect(page.getByText("Token „Temp“ erstellt.", { exact: false })).toBeVisible();
  page.once("dialog", (d) => d.accept());
  await page.getByRole("button", { name: "Token Temp löschen" }).click();
  await expect(page.getByText("Token „Temp“ erstellt.", { exact: false })).toHaveCount(0);
  expect((await page.request.delete(`/api/receipts/${receipt.id}`)).status()).toBe(204);
});
