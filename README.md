<div align="center">

# Mahlzeit

**Self-hosted app for German meal allowances (Essenszuschuss) paid to yourself as managing shareholder.**<br>
Snap, mail or drop lunch receipts, let it apply the working-day and tax rules, and archive a clean monthly PDF.

[![CI](https://github.com/BlackDark/mahlzeit/actions/workflows/ci.yml/badge.svg)](https://github.com/BlackDark/mahlzeit/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/BlackDark/mahlzeit)](https://github.com/BlackDark/mahlzeit/releases/latest)
[![License](https://img.shields.io/github/license/BlackDark/mahlzeit)](LICENSE)

[Operations](docs/OPERATIONS.md) · [Features](docs/features.md) · [Calculation rules](docs/CALCULATION_RULES.md) · [Changelog](CHANGELOG.md)

<p>
<img src="docs/assets/hero.webp" alt="Mahlzeit monthly overview showing meal allowance calculation, receipts and tax breakdown" width="700">
<img src="docs/assets/mobile.webp" alt="Mahlzeit mobile view on a phone screen" width="190">
</p>

</div>

## Why

German meal allowance rules are simple until they aren't: one allowance per working day, capped at €7.67 in 2026 (€7.80 in 2027), at most 15 days without proof, and a taxable benefit value that depends on your tax model and own share. Mahlzeit tracks the receipts and documents every month without spreadsheets.

- **Exact 2026–2027 tax rules**: models A (25% flat tax), B (payroll) and C (top-up cap), own-share offset, proven working-day calendars and rule IDs on every day.
- **Receipts without typing**: upload photos/PDFs, forward via IMAP or sync a WebDAV folder; an LLM (Claude, Gemini or OpenAI-compatible) reads date, total and merchant for you to confirm.
- **Audit-ready monthly PDF**: summary, day table and every receipt in one versioned PDF; archived receipts stay protected even when a month is reopened.
- **Self-hosted and mobile-first**: single container with SQLite (amd64/arm64), password or Pocket ID login, German and English UI from 360 px wide.

## Install

```bash
docker run -d --name mahlzeit -p 8080:8080 \
  -v mahlzeit-data:/data \
  -e MAHLZEIT_SETUP_TOKEN=change-me \
  ghcr.io/blackdark/mahlzeit:latest
```

Open `http://localhost:8080` and create your account with the setup token. Kubernetes example: [deploy/kubernetes.yaml](deploy/kubernetes.yaml). Full configuration, Pocket ID, IMAP/WebDAV and backup: [docs/OPERATIONS.md](docs/OPERATIONS.md).

## Features

### Receipts and capture

- **Photo, PDF, mail and WebDAV**: upload from your phone, forward to a dedicated mailbox or drop into Nextcloud/NAS.
- **AI extraction with confirmation**: Claude, Gemini, OpenRouter or local Ollama suggests date, total, merchant and optional meal price on mixed receipts.
- **JSON data receipts**: import structured receipts without scans, validated atomically and printed into the report.
- **Multiple receipts per day**: pick the highest receipt automatically, choose explicitly or combine receipts for the same meal.

### Calculation and reports

- **Tax models A, B and C**: automatic benefit-value splits for 2026 and 2027, optional breakfast/dinner rates.
- **Proven working days**: exceed the 15-day cap with a monthly calendar of vacation, sick and off days included in the PDF.
- **Versioned monthly PDF**: immutable archive with day breakdown, rule IDs and all receipt pages; report number, date and amount readable by DATEV.
- **MCP agent access**: personal API tokens let Claude or other agents read months, upload receipts (with optional prefilled values and AI skip) and update pending receipts.

All features: [docs/features.md](docs/features.md).

## More

- [Operations and configuration](docs/OPERATIONS.md)
- [Calculation rules](docs/CALCULATION_RULES.md) with legal sources
- [Contributing](CONTRIBUTING.md): dev setup and `mise run check`. Issues and PRs are welcome.

---

<p align="center">
<a href="https://github.com/BlackDark/mahlzeit/issues/new">Report a bug</a> · License: <a href="LICENSE">AGPL-3.0-only</a><br>
<sub>Not tax advice; confirm the rules with your tax adviser.</sub>
</p>
