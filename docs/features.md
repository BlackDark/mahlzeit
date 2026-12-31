# Features

## Tax calculation and working days

- **Official benefit values**: 2026 (€7.67 max, €4.57 taxable) and 2027 (€7.80 max, €4.70 taxable), stored in CSV data with rule IDs (R1–R9) on every day.
- **Tax models A, B and C**: company pays 25% flat tax on the taxable part (A), taxable part through payroll (B), or allowance capped at the €3.10 top-up with own-share offset (C).
- **Own-share reduction**: what you pay yourself lowers the taxable benefit value; can be switched off.
- **More than 15 working days**: switch a month from the 15-day rule to proven working days, mark vacation, sick and off days in a calendar, and include the calendar in the report as proof.
- **Breakfast or dinner**: off by default; when enabled, choose the meal type per day and calculate with its benefit value.

## Receipt capture and AI reading

- **Multiple input channels**: upload photos or PDFs, forward to a dedicated IMAP mailbox, or drop into a WebDAV folder (Nextcloud, NAS).
- **LLM receipt reading**: Claude, Gemini or any OpenAI-compatible API (OpenRouter, local Ollama) extracts date, total and merchant for you to confirm. Runs sequentially, survives restarts, shows queued/processing/failed status with retry.
- **Mixed receipts**: off by default; when enabled, the AI suggests the meal price separately from the receipt total and explains what it excluded.
- **Data receipts**: upload JSON (`date`, `total`, `merchant`, optional `extra`) for receipts without a scan; validated atomically and rendered as a page in the PDF report.
- **Multiple receipts per day**: pick the highest checked receipt automatically, choose one explicitly, or combine receipts for the same meal.
- **Receipt deletion**: delete mistaken or duplicate receipts until archived in a closed monthly report; archived evidence stays protected even if a month is reopened.

## Reports and exports

- **Year overview and report archive**: a 12-month calendar overview shows each month's status, payout, day progress and pending count; Reports focuses on unpaid months by default with filters for paid months, all months and years.
- **Monthly PDF archive**: summary, per-day calculation table with rule IDs, working-day calendar (when proven) and every receipt page, versioned whenever a month is reopened. Report number, date, period, payee and amount sit at the top and in the PDF metadata, so DATEV and similar tools read the report's values rather than a receipt's.
- **Not tax advice**: confirms rules against [docs/CALCULATION_RULES.md](CALCULATION_RULES.md); confirm payroll treatment with your tax adviser.

## Operations and integrations

- **Agent access (MCP)**: personal API tokens let Claude or other MCP clients read months and receipts, upload receipts (optionally prefilled and without AI reading), and update pending receipts for confirmation.
- **Connection checks**: test AI (text-only ping/pong), IMAP (read-only) and WebDAV (folder listing) from Integrations, with provider, model, effort and timing info at a glance.
- **Phone and desktop**: installable web app in German and English, dark theme by default, usable from 360 px wide.
- **Self-hosted**: single Go binary + SQLite in one container (amd64/arm64), password or Pocket ID (OIDC) login. See [docs/OPERATIONS.md](OPERATIONS.md).
