# TeleTidy Developer Guide

This document covers the architecture, local development workflow, testing, localization, and release process for TeleTidy. For end-user documentation, see [README.md](README.md).

## Architecture & Tech Stack

TeleTidy is a pure-Go desktop application with no web frontend (no Node/Vite):

- **Native UI & Desktop Shell**: [MyGo](https://mygo.run/) (`github.com/egoist/mygo`, `ui`, and `style`) for windows, reactive signals, system tray, native notifications, menus, i18n, and signed auto-updates.
- **Telegram Client**: [gotd/td](https://github.com/gotd/td) MTProto client.
- **Icons**: Embedded [Kubai Icons](https://icons.kubai.design) SVG assets in `internal/icons/`.

### Project Layout

- `main.go` — Application entrypoint, window setup, macOS menu bar, lifecycle hooks.
- `tray.go` — Native system tray controller, progress status updates, and desktop notification delivery.
- `updater.go` — Signed update controller integration with MyGo's updater.
- `internal/app/` — Reactive UI `Model`, views (`auth_view.go`, `main_view.go`, `settings_view.go`, `logs_view.go`, `about_view.go`), styles, and UI tests (`ui.NewTester`).
- `internal/cleaner/` — Dialog/contact classification, sorting, filtering, cleanup execution, settings persistence, and `.env` loading.
- `internal/telegram/` — `gotd/td` client wrapper, authentication flow, request pacing, and `FLOOD_WAIT` handling.
- `internal/logstore/` — Structured `slog` file store with live streaming for the in-app log viewer.
- `locales/` — Message catalogs (`en.json` source + 50 locales) and generated Go accessors (`catalog_gen.go`).
- `docs/` — Documentation website (Astro).

### Cleanup Operations by Category

- **Bot (`🤖`)**: Deletes bot chat history on both sides (`messages.deleteHistory` with `revoke=true`).
- **Channel (`📢`)**: Leaves subscribed broadcast channels (`channels.leaveChannel`).
- **Group (`👥`)**: Leaves supergroups/gigagroups (`channels.leaveChannel`) and legacy basic groups (`messages.deleteChatUser`).
- **Restricted (`🚫`)**: Lists restricted/banned channels and groups with platform filter pills (`All`, `All-Platform Ban`, `iOS Restricted`) and leaves them via `channels.leaveChannel`. Selection, counts, and execution strictly apply to currently visible filtered items.
- **Contact (`👤`)**: Deletes selected contacts (`contacts.deleteContacts`) and wipes 1-on-1 chat history on both sides (`messages.deleteHistory` with `revoke=true`).
- **Safe Exclusions**: Owned channels/supergroups and non-contact private chats are excluded automatically.

## Local Configuration

Copy `.env.example` to `.env` if you want credentials pre-filled during development (optional — credentials can also be entered directly in the app):

```bash
cp .env.example .env
```

```env
API_ID=your_api_id_here
API_HASH=your_api_hash_here
PHONE=+1234567890
LOG_LEVEL=INFO
```

Runtime files (`teletidy.session.json`, `teletidy.settings.json`, and log files) are stored under the OS user data / logs directory reported by `mygo.App.Path(...)` (falling back to the current working directory if unavailable).

## Run, Build & Verify

```bash
# Run directly
go run .

# Run with MyGo dev tool (live reload)
go tool mygo dev

# Build desktop app bundle
go tool mygo build

# Static checks for Go and MyGo native UI signals/bindings
go tool mygo vet .

# Unit and UI tests
CGO_ENABLED=0 go test -v ./...

# Race detector on shared state packages
go test -race ./internal/app ./internal/cleaner ./internal/telegram .
```

## Internationalization (i18n)

Message catalogs are configured in `mygo.json` with `locales/en.json` as the source catalog.

After adding or updating keys in `locales/*.json`:

```bash
# Regenerate locales/catalog_gen.go
go tool mygo generate

# Verify catalogs and generated accessors are up to date (fails on missing translations)
go run ./scripts/check_i18n.go
```

## Git Hooks (Lefthook)

This repository uses [Lefthook](https://github.com/evilmartians/lefthook) (`lefthook.yml`) to run local checks before committing and pushing:

- **`pre-commit`**: Runs `go run ./scripts/check_i18n.go` when `locales/*` or `mygo.json` change, and `go tool mygo vet .` when Go files or `mygo.json` change.
- **`pre-push`**: Runs `go run ./scripts/check_i18n.go`, `go tool mygo vet .`, and `CGO_ENABLED=0 go test ./...`.

Enable hooks locally once after cloning:

```bash
lefthook install
```

## Release & Signed Auto-Updates

Pushing a version tag matching `v*` triggers [`.github/workflows/release.yml`](.github/workflows/release.yml):

```bash
git tag v1.0.0
git push origin v1.0.0
```

### Prerequisites Before Tagging

1. **Signing key pair**: Generate an Ed25519 key pair once with `go tool mygo keygen`.
   - Put the public key (`mygo-update.pub`) into `updates.publicKey` in `mygo.json`.
   - Keep the private key (`mygo-update.key`) out of the repository and store its contents in the GitHub Actions secret `MYGO_UPDATER_PRIVATE_KEY`:
     ```bash
     gh secret set MYGO_UPDATER_PRIVATE_KEY --repo bestony/teletidy < "$HOME/Library/Application Support/mygo/update-keys/mygo-update.key"
     ```
2. **Changelog entry**: Add a `## [<version>]` section to `CHANGELOG.md` for the release.

### CI Pipeline Behavior

The workflow runs `go tool mygo vet .` and `CGO_ENABLED=0 go test -v ./...`, builds and signs multi-platform artifacts with `go tool mygo build -upload` for:

- **macOS**: `darwin/arm64`, `darwin/amd64` (`.dmg`, signed update archives, deltas, `update-*.json`)
- **Windows**: `windows/amd64`, `windows/arm64` (NSIS `-setup-*.exe`, portable `.zip`, signed update archives, deltas, `update-*.json`)
- **Linux**: `linux/amd64`, `linux/arm64` (`.tar.gz`, `.deb`, `.rpm`, deltas, `update-*.json`)

Once all platform builds upload to the draft GitHub Release, the `publish` job publishes the release automatically. Tags containing `-` (for example `v0.2.0-beta.1`) are marked as pre-releases.
