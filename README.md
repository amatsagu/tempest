<div align="center">
    <img align="center" src="/.github/tempest-banner.png" height="165" alt="Tempest library banner">
</div>

<p align="center">
  <i align="center">Create lightning fast Discord Applications</i>
</p>

<h4 align="center">
    <a href="#features">Features</a> - <a href="#getting-started">Getting started</a> - <a href="#troubleshooting">Troubleshooting</a> - <a href="#contributing">Contributing</a>
</h4>

<h4 align="center">
    <a href="https://pkg.go.dev/github.com/amatsagu/tempest/v2">
        <img src="https://pkg.go.dev/badge/github.com/amatsagu/tempest.svg" alt="Go Reference">
    </a>
    <a href="https://golang.org/doc/devel/release.html">
        <img src="https://img.shields.io/github/go-mod/go-version/amatsagu/tempest" alt="Go Version">
    </a>
    <a href="https://github.com/amatsagu/tempest/blob/master/LICENSE">
        <img src="https://img.shields.io/github/license/amatsagu/tempest" alt="License">
    </a>
    <a href="https://github.com/amatsagu/tempest">
        <img src="https://img.shields.io/maintenance/yes/2026" alt="Maintenance Status">
    </a>
    <a href="https://github.com/amatsagu/tempest/actions/workflows/github-code-scanning/codeql">
        <img src="https://github.com/amatsagu/tempest/actions/workflows/github-code-scanning/codeql/badge.svg?branch=master" alt="CodeQL">
    </a>
    <a href="https://conventionalcommits.org">
        <img src="https://img.shields.io/badge/Conventional%20Commits-1.0.0-%23FE5196?logo=conventionalcommits&logoColor=white" alt="Conventional Commits">
    </a>
</h4>

**Project: Tempest** is a modern, minimal [Discord](https://discord.com) library for building Discord Apps, written in [Go](https://golang.org/). It aims to be extremely fast, stay very close to the Discord API, and include little to no caching - making it an excellent choice for small VPS or serverless architecture.

It was created as a better alternative to [discord-interactions-go](https://github.com/bsdlp/discord-interactions-go), which is too low-level and outdated.

### Features

- [x] Secure HTTPS-based communication with Discord's API using `crypto/ed25519`
- [x] Automatic dispatching of:
    - [x] Slash commands, context menu commands, and subcommands
    - [x] Message component interactions (buttons, select menus, overflow menu actions)
    - [x] Autocomplete interactions
    - [x] Modal submissions
- [x] Built-in rate-limit-aware REST client with global and per-route limits, retries, and HTTP/2 support
- [x] Reader-based multipart file uploads for messages and custom REST requests, with a configurable per-file size limit
- [x] Lightweight command manager for registering and syncing commands, handling autocomplete, and dispatching subcommands
- [x] Command and interaction lifecycle controls:
    - [x] Pre-, post-, and error hooks
    - [x] User and bot permission checks for commands
    - [x] Per-command and default timeouts
    - [x] Bounded concurrent handler workers and graceful shutdown
- [x] Performance-focused approach:
    - API models omit fields only used with a Gateway session
    - Low-allocation JSON and HTTP hot paths
- [x] Pattern-based component and modal handler registration using exact custom IDs or `{name}` wildcards
- [x] `builder` helpers for components, modals, interaction responses, and polls
- [x] Support for:
    - [x] Simple messages
    - [x] Embeds
    - [x] Attachments and file uploads
    - [x] Polls
    - [x] Modals
    - [x] Bitfields (flags, permissions, etc.)
    - [x] [Components and Message Components V2](https://docs.discord.com/developers/components/overview) with typed component unions
    <details>
      <summary>Supported component types</summary>

      - [x] Action Row (1)
      - [x] Button (2)
      - [x] String Select (3)
      - [x] Text Input (4)
      - [x] User Select (5)
      - [x] Role Select (6)
      - [x] Mentionable Select (7)
      - [x] Channel Select (8)
      - [x] Section (9)
      - [x] Text Display (10)
      - [x] Thumbnail (11, with size options)
      - [x] Media Gallery (12)
      - [x] File (13)
      - [x] Separator (14)
      - [x] Container (17)
      - [x] Label (18)
      - [x] File Upload (19)
      - [x] Radio Group (21)
      - [x] Checkbox Group (22)
      - [x] Checkbox (23)
      - [x] Collapsible (24)
      - [x] Overflow Menu (25)
      - [x] Menu Action Item (26)
      - [x] Color Picker (28)

    </details>
- [x] Support for Discord monetization models and test entitlements

### HTTP vs Gateway
**TL;DR**: you probably should be using libraries like [DiscordGo](https://github.com/bwmarrin/discordgo) unless you know why you're here.

There are two ways for bots to receive events from Discord. Most API wrappers such as **DiscordGo** use a WebSocket connection called a "gateway" to receive events, but **Tempest** receives interaction events over HTTPS\*. Using http hooks lets you scale code more easily & reduce resource usage at the cost of limiting the number of Gateway events you can use. You can easily create bots for roles, minigames, custom messages or admin utils but it'll be very difficult / impossible to create music or moderation bots.

### Getting started
1. Install the latest stable release with: `go get github.com/amatsagu/tempest/v2@latest`
2. (Optional) Check the [examples folder](./example) for a complete HTTP interaction bot.
3. Configure your app's Interactions Endpoint URL and public key in the Discord Developer Portal, then run it behind HTTPS.

## Troubleshooting
For help or feature requests, feel free to open an issue on GitHub. \
You can also contact me on my [discord server](https://discord.gg/va5e9By2e7).

## Contributing
See [CONTRIBUTING.md](./CONTRIBUTING.md) for guidelines on how to contribute to this project.

[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2FAmatsagu%2FTempest.svg?type=large)](https://app.fossa.com/projects/git%2Bgithub.com%2FAmatsagu%2FTempest?ref=badge_large)
