# Mahlzeit

Self-hosted app for one managing shareholder: records meal receipts, computes the monthly meal allowance (Essenszuschuss) and archives each month as a PDF report.

## Verify

`mise run check` green before every commit; `mise run e2e` (Playwright, `web/e2e`) after UI changes.

CI time is a cost: after touching `.github/workflows/`, deps or the build, check the run's job timings.
New slow step → cache it (main saves, PRs restore, key on the lockfile), skip it by path, or run jobs in parallel. Pattern: https://github.com/BlackDark/agent-presets/blob/main/snippets/ci.yml

## Stack

Presets: https://github.com/BlackDark/agent-presets (aligned 2026-12-18; read `stack/core.md` or the relevant preset when choosing a new library/pattern or when asked to align with presets — bump the date after aligning; do not fetch during routine edits).
Deviations: Go backend (Huma, code-first OpenAPI) + React SPA with a Hey API client instead of TanStack Start; Typst CLI for PDFs. Why: [docs/adr/0001](docs/adr/0001-stack-and-separate-app.md). Hey API runs with TypeScript 6 in `web/tools/codegen` until TypeScript 7.1.
Own code instead of a library: none.
Size budget: none.

## Map

- Read first: [GLOSSARY.md](GLOSSARY.md) (use its English terms in code), [docs/BRIEF.md](docs/BRIEF.md) (scope; deferred items are GitHub issues), [docs/CALCULATION_RULES.md](docs/CALCULATION_RULES.md) (rule IDs R1–R9).
- `internal/calc`: the only place for tax rules; pure functions, day lines carry rule IDs.
- `internal/rates/benefit-values.csv`: benefit values per year; a new year is a new row, never code.
- `internal/holidays`: public holidays per Bundesland.
- `internal/app`: persistence, receipts, months and reports (one account, one employee); `internal/api`: Huma operations, the OpenAPI document is generated from them; `internal/export`: Typst report template.
- `internal/mcpserver`: MCP for agents at `/mcp` (stateless, JSON), authenticated by API tokens from `internal/app/apitokens.go`; tools call `internal/app`.
- `internal/extract`: an LLM reads receipts (Claude, Gemini, OpenAI-compatible; shared prompt and checks in `extract.go`); `internal/mailimport`: IMAP polling; `internal/folderimport`: WebDAV folder polling. All only suggest values: every receipt is checked by the user.
- `web/`: React SPA, embedded in the binary; `web/src/api/gen` is generated (`mise run gen`), never edit it. UI text in `web/messages/de.json` and `en.json` (keep both complete).
- `docker/Dockerfile`, `.github/workflows/release.yml` (called by `release-please.yml` with the new tag → GHCR image), `release-please-config.json`, `deploy/kubernetes.yaml`, [docs/OPERATIONS.md](docs/OPERATIONS.md) (all env variables).
- Much of the server and UI is adapted from Spesen (https://github.com/BlackDark/spesen); check there before inventing a pattern.

## Every change

Same PR, only what the change touches:
- tests for the changed behaviour (Go table tests for rules, `internal/app` flow tests with real SQLite and Typst, `internal/api` tests for auth, Playwright in `web/e2e` for user flows)
- `docs/CALCULATION_RULES.md` when amounts change, `docs/BRIEF.md` when scope changes, `GLOSSARY.md` for new terms
- README and `docs/features.md` when a user-visible feature changes, `docs/OPERATIONS.md` when configuration changes
- screenshots when a view shown in the README changes visibly: `mise run screenshots`, within the size budget (https://github.com/BlackDark/agent-presets/blob/main/stack/docs.md#screenshots)
- after API changes: `mise run gen`, commit `web/openapi.json` and `web/src/api/gen`

## Code style

- Data in, data out: pure functions, side effects (I/O, time, randomness) at the edges and passed in.
- Expected failures are values (`error`, error unions in TS); throw/panic for bugs only.
- Composition over inheritance: no class hierarchies. Go methods and framework-required classes are fine.
- Money is integer cents (`money.Cents`), never floats.
- Small units: split a file past ~400 lines, a function past ~60.
- Names explain what, comments explain why.
- Refactors keep behaviour and land in their own commit.

## UI components

- shadcn/ui is mandatory as the base for every UI element: find the registry component, add it to `web/src/components/ui` with `pnpm dlx shadcn@latest add <name>` (run in `web/`), and compose it in `web/src/components`.
- Write an own component only when the registry has none that fits; a comment on that file names the closest one and why it does not fit.
- Registry files import `cn` from the `cn` package: change that to `@/lib/utils` and leave the dependency out. The CLI also needs `pnpm_config_ignore_workspace_root_check=true`, because `web/` is a pnpm workspace root.
- Some registry files carry local edits: `success` and `warning` variants, 40 px controls and 16 px select text for phones, translated close labels, `h3` card titles, a visible checkbox border. After `add --overwrite`, restore them from the git diff.

## Stewardship

You own the codebase's health, not only the task: leave every touched area cleaner than you found it.
- Small fixes beside the change (dead code, stale comment or doc, missing test, unclear name): fix them in their own commit in the same PR.
- Whatever your change makes obsolete (code, flags, config, docs, deps) goes in the same PR.
- Larger problems you notice: report them to the user with `file:line` and a proposal; the PR stays on topic.

## Git

- Conventional Commits. One topic per PR; open it ready for review (drafts skip CI), merge when CI is green.
- Merge: rebase when the commits are logically separate, squash otherwise.
- PR already merged → branch anew from `origin/main`, open a new PR.
- Force-push: `--force-with-lease` on own branches only.

## Boundaries

- `sudo`, system packages, global installs: the user runs them; ask with what and why.
- Ask before changes that alter financial results or scope.
- Running user processes stay up; test on other ports.
- Language: code, comments, docs, commits in English; UI in German and English; the PDF report stays German.

## Agent skills

### Issue tracker

Issues live in GitHub Issues (`BlackDark/mahlzeit`), via the `gh` CLI. See [docs/agents/issue-tracker.md](docs/agents/issue-tracker.md).

### Triage labels

Default canonical labels, identity mapping: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See [docs/agents/triage-labels.md](docs/agents/triage-labels.md).

### Domain docs

Single-context: `GLOSSARY.md` and `docs/adr/` at the repo root. See [docs/agents/domain.md](docs/agents/domain.md).
