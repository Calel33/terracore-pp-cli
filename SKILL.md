---
name: pp-terracore
description: "Printing Press CLI for Terracore. CLI for browsing Belize real estate listings from terracore.bz — full property info and photos via WordPress REST..."
author: "Calel33"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - terracore-pp-cli
---

# Terracore — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `terracore-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** Resolve in this order:

1. Prefer repo-local binary when available:
   - `C:\Users\user1\Desktop\Belize-chat\terracore\terracore-pp-cli.exe`
2. Else use `terracore-pp-cli` from `$PATH`
3. If neither exists, install it:

   ```bash
   npx -y @mvanhorn/printing-press install terracore --cli-only
   ```

If install lookup fails, use the repo-local binary path above instead of blocking.

Verify:
   ```bash
   terracore-pp-cli --version
   ```
Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH` when using global installs.

If the `npx` install fails before this CLI has a public-library category, install Node or use the category-specific Go fallback after publish.

If `--version` reports "command not found" after install, the install step did not put the binary on `$PATH`. Do not proceed with skill commands until verification succeeds.

CLI for browsing Belize real estate listings from terracore.bz — full property info and photos via WordPress REST API + HTML scraping

## When Not to Use This CLI

Do not activate this CLI for requests that require creating, updating, deleting, publishing, commenting, upvoting, inviting, ordering, sending messages, booking, purchasing, or changing remote state. This printed CLI exposes read-only commands for inspection, export, sync, and analysis.

## Command Reference

Key flags: `--specs` (scrapes HTML for price/beds/baths), `--search`, `--property-action-category`, `--property-category`, `--property-city`, `--property-area`, `--property-county-state`, `--property-status`, `--orderby`, `--parent` (filter photos by property ID), `--all`, `--per-page`.

- `wp-json get-property <id> [--specs]` — Full details; `--specs` scrapes HTML for price/beds/baths not in API
- `wp-json list-properties [--search] [--property-action-category] [--property-category] [--property-city] [--property-area] [--property-county-state] [--property-status] [--orderby] [--all]` — List/filter properties
- `wp-json list-property-photos [--parent <property_id>] [--all] [--per-page]` — Property photos (use `--select id,source_url` for URLs)
- `wp-json list-areas` / `list-categories` / `list-cities` / `list-states` — Reference data
- `sync [--since] [--resources] [--full]` — Sync API to local SQLite
- `workflow archive [--full]` / `workflow status` — Full archive & sync status
- `doctor [--fail-on]` — Check CLI health
- `import [--input] [--dry-run]` — Import from JSONL
- `profile save/list/show/delete/use` — Named flag sets
- `which "<query>"` — Find command by capability
- `feedback "message"` / `feedback list` — Record local feedback


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
terracore-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Auth Setup

No authentication required.

Run `terracore-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  terracore-pp-cli wp-json get-property mock-value --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Offline-friendly** — sync/search commands can use the local SQLite store when available
- **Non-interactive** — never prompts, every input is a flag
- **Read-only** — do not use this CLI for create, update, delete, publish, comment, upvote, invite, order, send, or other mutating requests

### Response envelope

Commands that read from the local store or the API wrap output in a provenance envelope:

```json
{
  "meta": {"source": "live" | "local", "synced_at": "...", "reason": "..."},
  "results": <data>
}
```

Parse `.results` for data and `.meta.source` to know whether it's live or local. A human-readable `N results (live)` summary is printed to stderr only when stdout is a terminal — piped/agent consumers get pure JSON on stdout.

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
terracore-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
terracore-pp-cli feedback --stdin < notes.txt
terracore-pp-cli feedback list --json --limit 10
```

Entries are stored locally at `~/.terracore-pp-cli/feedback.jsonl`. They are never POSTed unless `TERRACORE_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `TERRACORE_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

Write what *surprised* you, not a bug report. Short, specific, one line: that is the part that compounds.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to (or instead of) stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with a structured error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration - HeyGen's "Beacon" pattern.

```
terracore-pp-cli profile save briefing --json
terracore-pp-cli --profile briefing wp-json get-property mock-value
terracore-pp-cli profile list --json
terracore-pp-cli profile show briefing
terracore-pp-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `terracore-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

Install the MCP binary from this CLI's published public-library entry or pre-built release, then register it:

```bash
claude mcp add terracore-pp-mcp -- terracore-pp-mcp
```

Verify: `claude mcp list`

## Direct Use

1. Resolve CLI path in this order:
   - `C:\Users\user1\Desktop\Belize-chat\terracore\terracore-pp-cli.exe`
   - `which terracore-pp-cli`
   If neither exists, offer install (see Prerequisites).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   <resolved-cli-path> <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `<resolved-cli-path> <command> --help`.
