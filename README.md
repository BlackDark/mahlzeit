<div align="center">

<h1>Mahlzeit: meal allowance receipts and monthly reports</h1>

**Self-hosted app for German meal allowances (Essenszuschuss) paid to yourself as managing shareholder.**<br>
Snap or mail your lunch receipts, let it pick the days that count, and archive a clean monthly PDF.

[![CI](https://github.com/BlackDark/mahlzeit/actions/workflows/ci.yml/badge.svg)](https://github.com/BlackDark/mahlzeit/actions/workflows/ci.yml)
[![License: AGPL-3.0](https://img.shields.io/badge/license-AGPL--3.0-blue)](LICENSE)

</div>

## Why

The rules are simple until they aren't: one allowance per working day, at most €7.67 in 2026 and €7.80 in 2027, at most 15 days without proof, the receipt caps the amount, and up to the benefit value (€4.57 in 2026, €4.70 in 2027) is taxable. Mahlzeit applies them to your receipts and documents every month.

- **Correct amounts**: 2026 and 2027 benefit values, tax models A (company pays 25 % flat tax on the taxable part), B (taxable part through payroll) and C (allowance capped at the €3.10 top-up; tax-free when your own share covers the benefit value, otherwise the rest goes through payroll), rule IDs on every day.
- **Receipts in, no typing**: photo or PDF upload, mail them to a dedicated mailbox, or drop them into a WebDAV folder (Nextcloud, NAS); an LLM (Claude, Gemini or any OpenAI-compatible API such as OpenRouter or a local Ollama) reads date, total and merchant, you confirm. Reading runs one receipt at a time, survives restarts, and shows queued, processing or failed status with retry after failure.
- **Data receipts**: upload a JSON file (one receipt object or an array with `date`, `total`, `merchant` and optional `extra`) to create receipts without a scan; the record is the evidence and is printed as a page in the report. A file with any invalid entry imports nothing and names each problem.
- **Receipt deletion**: delete mistaken or duplicate receipts with confirmation until they appear in an archived monthly report. Archived evidence stays protected, including after reopening a month.
- **Multiple receipts per day**: use the highest checked receipt automatically, choose one explicitly, or combine receipts for the same meal.
- **Monthly PDF**: summary, day table and every receipt, versioned when a month is reopened.
- **Connection checks**: test AI with text-only ping/pong, mail with read-only access, and WebDAV with a folder listing from Integrations.
- **AI configuration at a glance**: provider, model, effort and timing information in Integrations; OpenAI-compatible readers default to low effort.
- **Agent access (MCP)**: give Claude or another agent a personal token, and it can read your months and receipts and upload receipts for you to check.
- **Organized settings**: separate sections for company and allowance, account and appearance, integrations, and import log.
- **More than 15 days**: switch a month to proven working days, mark vacation, sick and off days in a calendar, and the report includes it as proof.
- **Less tax on dearer meals**: what you pay for the meal yourself lowers the taxable part; can be switched off.
- **Mixed receipts**: off by default; when switched on, the AI suggests the price of the meal next to the receipt total and shows what it left out. The calculation uses the meal price you confirm, the report lists both.
- **Breakfast or dinner**: off by default; when switched on, choose the meal per day and the amounts use its benefit value.
- **Phone and desktop**: installable web app in German or English, from 360 px wide.

## Install

One container with one volume, images for amd64 and arm64 on GHCR:

```text
ghcr.io/blackdark/mahlzeit:<version>
```

Kubernetes example: [deploy/kubernetes.yaml](deploy/kubernetes.yaml). Configuration, Pocket ID, mail and folder import, backup: [docs/OPERATIONS.md](docs/OPERATIONS.md).

## Documentation

- [Brief](docs/BRIEF.md): scope; deferred features and open questions in [GitHub Issues](https://github.com/BlackDark/mahlzeit/issues)
- [Calculation rules](docs/CALCULATION_RULES.md) with sources
- [Glossary](GLOSSARY.md), [decisions](docs/adr/)

Not tax advice; confirm the rules with your tax adviser.

## Development

Tools come from [`mise.toml`](mise.toml) (Go, Node, pnpm, Typst):

```bash
mise install
pnpm --dir web install
mise run check        # gofmt, go vet, go test, Biome, tsc, Vitest
pnpm --dir web exec playwright install chromium   # once, for e2e
mise run e2e          # Playwright, after UI changes
mise run gen          # after API changes: OpenAPI document + TypeScript client
mise run dev          # server on :8080; `pnpm --dir web dev` serves the UI with hot reload
```

License: [AGPL-3.0-only](LICENSE).
