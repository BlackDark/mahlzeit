# Brief

Terms: [GLOSSARY.md](../GLOSSARY.md). Architecture choices: [adr/](adr/). Tax rules: [CALCULATION_RULES.md](CALCULATION_RULES.md).

## Owner's case

One employee (the managing shareholder), lunch from the supermarket on most working days, 15 days per month, maximum allowance, tax model A (company pays the flat tax). Company in Baden-Württemberg.

## Phase 1

- API like Spesen: Huma generates the OpenAPI spec, Hey API the client (separate codegen package on TypeScript 6).
- Login like Spesen: password (argon2id, account created with a one-time setup token) and OIDC (generic discovery, tested against Pocket ID, access by group or `sub`/email allowlist). Each mode can be switched off; at least one stays on. Password login is the emergency route when the identity provider is down. One account, no user admin, no own passkeys (Pocket ID provides them).
- Data receipts: a manual upload also accepts a JSON file (one receipt object or an array: `date` YYYY-MM-DD, `total` decimal EUR, `merchant`, optional `extra` object). Each entry becomes a receipt with source `data`, reading off and status `zu prüfen`; the canonical JSON record is the stored original, checksummed for duplicates, and rendered as a page in previews and the report appendix. Limits: 100 entries per file, 16 KB per entry, merchant 1–200 characters without control or invisible format characters, `extra` at most 5 levels deep, keys ≤100 and text values ≤500 characters, numbers within float64; duplicate JSON keys are rejected. The record is normalized (Unicode NFC, canonical numbers) before checksumming. All-or-nothing per file. Not for mail, folder or YAML.
- Receipt import: photo or PDF upload (desktop and phone camera), and IMAP polling (every 5 min) of a dedicated mailbox, attachments from allowed senders only. Processed mails are marked read and moved to a folder; deleting them is an option. Optionally a WebDAV folder (Nextcloud, NAS) is polled the same way; processed files move to a subfolder or are deleted.
- An LLM fills date, total, merchant (Claude by default; Gemini or an OpenAI-compatible API selectable); every imported receipt is `zu prüfen` until the employee checks it. Receipt reading is queued durably and runs one at a time, with queued, processing, processed and failed states independent of checking. Interrupted readings resume after restart; failed readings can be retried without duplicate jobs. Missing date → warning, must be entered by hand. Duplicate detection by checksum. Optionally (off by default) a receipt has a separate meal price next to its total: the LLM suggests it and names the items it left out, the employee confirms, the calculation uses it, and the report shows both amounts.
- Calculation per month: a receipt belongs to the day of its own date; per day the highest checked receipt counts by default; the employee can instead explicitly select one checked receipt or combine all receipts of that day (warning). Selection survives reload; deleting, unchecking or moving the selected receipt restores automatic selection. Closed reports retain the frozen choice; above the day limit (15) the meal days with the highest allowance count, unless the employee proves working days for the month (calendar of absences; every meal day on a working day counts); allowance capped by the receipt total; lunch, or breakfast or dinner per meal day when switched on in the settings (off by default); tax models A, B, C; the own payment reduces the taxable part in A and B (can be switched off); benefit values from 2026.
- Company settings: Bundesland, church tax on the flat tax (simplified rate or proof of non-membership; the owner uses proof → none), optional legal basis text printed on every report.
- The employee pays meals personally; the company pays the month's allowances in one sum at month end and the flat tax to the tax office.
- Warnings, never blocks: weekend, public holiday (Bundesland of the company), several receipts on one day, receipt dated in a closed month (counts only after reopening).
- Month lifecycle `offen` → `abgeschlossen` → `ausgezahlt`; reopening needs a reason and creates report v2, v1 stays byte-identical.
- Monthly report PDF (Typst, layout borrowed from Spesen): summary with totals per tax part and who pays the tax, day table, every counted receipt appended.
- Screens: Start (current month progress, payout so far, receipts to check, capture button), Belege (filter defaults: current month, all statuses), Monat (day table, close/reopen/paid), Berichte (all report versions), Einstellungen with linked sections (company, employee, tax model and read-only rates; account and appearance; integration status; import log of the last 90 days). Bottom navigation on phone, sidebar on desktop.
- Capture: camera, or picking an existing photo or PDF (iOS file picker). Check screen: receipt next to the extracted fields (stacked on phone), low-confidence fields highlighted, confirm jumps to the next receipt.
- Originals stay unchanged as evidence; previews and report images are re-rendered without EXIF.
- German and English UI (browser language, switchable in the settings; the report stays German), PWA, dark by default (light and system selectable, PDF light), usable from 360 px.
- Delivery: one OCI image (amd64/arm64, GHCR `ghcr.io/blackdark/mahlzeit`), Kubernetes single replica, SQLite and receipts on one PVC. Receipts included in any archived monthly report cannot be deleted, including after reopening (6-year retention for payroll records). Other receipts can be deleted with confirmation, even after checking; receipt numbers are never reused. `mahlzeit backup DIR` CLI and documented restore; off-site copies come from the cluster's volume backup tool, with `mahlzeit backup --keep N DIR` as its pre-backup hook (no built-in S3 upload).

## Deferred

Deferred features are [GitHub issues labelled `enhancement`](https://github.com/BlackDark/mahlzeit/issues?q=is%3Aissue+is%3Aopen+label%3Aenhancement).
