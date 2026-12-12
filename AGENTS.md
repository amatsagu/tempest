# AGENTS.md

Repository-specific guidance for coding agents. Verified against the current tree.

## Project shape

Tempest is an HTTP-only Discord interactions library for Go (no gateway/WebSocket). Go 1.27+ is required.

- Root package (`tempest`): HTTP client, command/component/modal registry, `{name}` pattern router, worker pool, interaction helpers.
- `discord/`: Discord API models, components, bitfields, snowflakes, and their JSON encoding/decoding.
- `rest/`: rate-limit-aware REST client (global + per-route limits, retries, multipart uploads).
- `builder/`: fluent helpers for components, modals, interaction responses, and polls.
- `example/`: a **separate Go module** (`github.com/amatsagu/tempest/v2-example`) with `replace ... => ../`, containing a feature-sliced example bot and an end-to-end signed-HTTP integration test. Root `go test ./...` does not cover it.

The library module has no third-party dependencies; keep it stdlib-only unless there is a strong reason.

## Commands

Run from the repo root:

```sh
go build ./...
go test ./...                 # full suite
go test -run TestName ./discord
golangci-lint run             # lint (add --fix to auto-fix; this is what lefthook runs)
fieldalignment ./...          # CI-gated: must report 0 issues
```

- `fieldalignment` is not installed by default: `go install golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment@latest`. If you add struct fields, re-run it and keep the count at 0 (reorder fields; don't add padding).
- Formatting is `gofumpt` via `.golangci.yml`. Lefthook (`lefthook.yml`) runs `golangci-lint run --fix` on commit; `lefthook install` is a one-time setup.
- Example module: `cd example && go test ./...`; `make run` (or `go run .`) needs `DISCORD_BOT_TOKEN` and `DISCORD_PUBLIC_KEY` (see `example/example.dotenv`).
- Tests are hermetic (httptest, local ed25519 signatures); no Discord credentials or network are needed for `go test`. `rest` has a long soak test gated behind `-soak` (e.g. `go test ./rest -soak=5m`); leave it off unless asked.

## JSON conventions (the biggest gotcha)

This repo uses `encoding/json/v2` (aliased as `json`) and `encoding/json/jsontext` everywhere, never `encoding/json`.

- Use `omitzero`, not `omitempty`, for optional fields. In `json/v2`, `omitempty` does not omit numeric zero values, which causes Discord API rejections (`max_values: 0`, `duration: 0`).
- `nil` slice = field omitted (leave resource unchanged); empty non-nil slice = serialized as `[]` (clear the resource). This distinction is intentional.
- Pointer `bool` with `omitzero` is used when Discord's default is `true`; plain `bool` + `omitzero` when the default is `false`.
- Do not add custom `UnmarshalJSON` to hot structs for defaults/fallbacks; use accessor methods (e.g. `user.DisplayName()`).

Read `CODE_NOTES.md` before changing `discord/` structs or JSON paths: it documents the full tag rules, value-vs-pointer policy, and performance-tuning guidelines (streaming with `json.UnmarshalRead`, zero-copy union decoding, etc.). `CONTRIBUTING.md` covers PR expectations; `CODEOWNERS` is `@Amatsagu`.

## Conventions

- Conventional Commits for commit/PR titles (e.g. `feat(discord): ...`, `fix(rest): ...`).
- When adding or modifying Discord API models, link the relevant page on https://docs.discord.com/developers/.
- Default branch is `master`.
- Keep performance-sensitive code allocation-conscious: this library optimizes JSON and HTTP hot paths; check `CODE_NOTES.md` before "simplifying" custom marshaling code.
