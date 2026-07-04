# Domino

Local-first CLI that builds a dependency graph of your codebase and computes the
**impact radius** of a change: given the files you touched, which files, tests, and
features are downstream and at risk.

Everything runs on your machine. No source code leaves your laptop. AI reports use
your existing Claude or Codex subscription over OAuth, with no API keys.

![Domino interactive TUI](demo_image.png)

## Install

```bash
go build -o domino ./cmd/domino
```

Optional tree-sitter backend (higher-fidelity import extraction, requires CGO):

```bash
go build -tags treesitter -o domino ./cmd/domino
```

## Quickstart

```bash
cd your-project
domino                              # launch the interactive TUI (in a terminal)
domino index                        # build the dependency graph
domino impact src/auth/login.ts     # impact of specific files
domino impact                       # impact of your git working tree vs HEAD
domino tests src/shared/utils.ts    # tests worth running for a change
```

## Interactive TUI

Running `domino` with no arguments in a terminal opens an interactive Bubble Tea
interface; `domino tui` launches it explicitly. From the menu you can build the
graph, analyze the working-tree impact, pick tests, run the doctor, generate an AI
report, and link Claude or Codex subscriptions without leaving the UI. When the
input is not a terminal (a pipe or CI) `domino` falls back to the command help, so
scripts are unaffected.

Every action maps to the same command shown below, so the TUI and the flags stay in
lockstep.

## Commands

| Command | Description |
|---------|-------------|
| `domino tui` | Launch the interactive terminal UI (also the default when run bare in a terminal) |
| `domino index` | Build the dependency graph (`--incremental` to reuse cache, `--scip index.scip` for SCIP merge) |
| `domino impact [files...]` | Affected files with depth and score; no args analyzes git working tree vs HEAD |
| `domino impact --by feature` | Roll impact up to features/modules defined in `domino.yaml` |
| `domino impact --report` | Impact analysis plus an AI-written Markdown report |
| `domino impact --ci` | CI mode; exits `2` when critical high-fan-in files are affected |
| `domino tests [files...]` | Suggest tests to run for a change |
| `domino tests --dynamic --coverage coverage.lcov` | Coverage-refined test subset |
| `domino why <from> <to> --evidence` | Explain the impact path with an evidence chain |
| `domino doctor` | Report unresolved dynamic imports and runtime hints |
| `domino coverage ingest --format go --test-id X --file cover.out` | Ingest partitioned coverage |
| `domino packs validate` | Validate language pack definitions |
| `domino report generate` | Generate an AI impact report |
| `domino report auth` | Show linked subscription status |
| `domino auth login claude\|codex` | Link a subscription via the embedded OAuth server |
| `domino auth status` | Show linked Claude/Codex accounts |
| `domino auth logout claude\|codex` | Unlink a subscription |
| `domino auth serve` | Run the auth server in the foreground |

## Configuration

Impact roll-ups are driven by `domino.yaml` at your project root:

```yaml
modules:
  auth:
    - src/auth/**
features:
  authentication:
    - src/auth/**
```

Report and engine defaults live in `.epicenter/config.yaml`:

```yaml
report:
  provider: backend          # backend | claude-cli | codex-cli | auto
  server: http://127.0.0.1:8787
  output: domino-impact.md
  model: ""
```

## AI impact reports

Domino writes a concise Markdown impact report using your **Claude Pro or Codex
subscription**. Authentication is served by an OAuth server embedded in the `domino`
binary itself. There is no separate service to run and no API key to manage.

### 1. Link a subscription

```bash
domino auth login claude   # browser OAuth (PKCE + loopback redirect)
domino auth login codex    # device-code flow
domino auth status
```

The auth server starts automatically on `http://127.0.0.1:8787` and tokens are
stored in `~/.config/domino/auth.json` (`%APPDATA%\domino\auth.json` on Windows).

### 2. Generate a report

```bash
domino impact --report
domino report generate
```

The `backend` provider calls the linked subscription through the embedded server.
The `claude-cli` and `codex-cli` providers are available as a fallback when you
prefer to drive a locally installed `claude` / `codex` CLI directly.

### Environment overrides

| Variable | Purpose |
|----------|---------|
| `DOMINO_AUTH_SERVER` | Auth server URL used by the client |
| `DOMINO_AUTH_ADDR` / `DOMINO_AUTH_PORT` | Bind address / port for the embedded server |
| `DOMINO_AUTH_PUBLIC_URL` | Public base URL advertised to OAuth redirects |
| `DOMINO_CLAUDE_CLIENT_ID` / `DOMINO_CODEX_CLIENT_ID` | Override OAuth client IDs |
| `DOMINO_CLAUDE_MODEL` / `DOMINO_CODEX_MODEL` | Override the generation model |

## Output formats

```bash
domino impact --format json
domino impact --format mermaid
domino tests  --format json
```

## Extraction engine

Language support is declarative through packs, embedded in `packs/` and overridable
per-project in `.epicenter/packs/`:

```
packs/typescript/pack.yaml    # patterns, resolve pipeline, test conventions
packs/typescript/imports.scm  # tree-sitter queries (needs -tags treesitter + CGO)
```

Confidence is evidence-based rather than hardcoded, e.g. `treesitter:import.static`,
`resolved:alias_map`, `coverage:heuristic_name_match`. Runtime hints and coverage
mappings are configured in `.epicenter/config.yaml`.

## GitHub Action

See [`action/action.yml`](action/action.yml) for PR-comment integration.

## Development

```bash
go build ./...
go test ./...
```

## Known limitations

- tree-sitter queries require `go build -tags treesitter` with CGO (CI builds this on Linux).
- SCIP merge (`domino index --scip index.scip`) is optional (Tier 2, confidence 0.98).
- Conditional `require` and reflection-based imports are not analyzed.
