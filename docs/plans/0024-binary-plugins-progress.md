# Plan 0024 progress: binary plugins

[Plan](0024-binary-plugins.md). Branch `plan-0024` of every repository.

| Stage | State | What is done |
|---|---|---|
| B1. The loader | Done | `internal/plugins` of the engine: `--plugin` (taken out of the arguments, also `-plugin` and `=path`), `plugins:` of the configuration `--config` names (relative to its file; `config.Config.Plugins`), `REASONR_PLUGINS` carries them to the processes `reasonrd test` and `dev` start; the build information of the plugin is compared with the binary's before `plugin.Open` (Go, the build settings, cgo of the binary, the version and sum of every module both contain), a panic of `init` (a second registration) is an error. `server.Main` loads them before it chooses the subcommand |
| B2. The builder for a host | Done | `reasonr-build --host` (`cmd/reasonr-build/plugin.go`): the plugin module requires every module of the binary at its version, the binary's Go (`GOTOOLCHAIN`), platform, `-trimpath`, tags and compiler flags; a module the plugin needs newer is refused before the build with the modules that require it; the built plugin is compared as the loader compares it. Every binary of the builder is built with `-trimpath`. `TestPlugin` builds a host from a manifest and the test adapter for it: `plugins:` and `--plugin` load it, a plugin without `-trimpath` and a second registration of a name are refused |
| B3. Official builds | Done, not released yet | `reasonr-dist`: `make release` (cgo, `-trimpath`, the archive with the license), `make smoke` (the plugin of `smoke/` built for `bin/reasonrd` registers a command and runs), `make image`, the `Dockerfile` (`debian:trixie-slim`), the release workflow (linux in `golang:1.27.4-bookworm`, darwin on `macos-15`, the GitHub release with `SHA256SUMS`, the image `ghcr.io/tycheg/reasonrd` for linux/amd64 and linux/arm64); CI runs `make release smoke` |
| B4. Documentation | Done | The engine README ("Binary plugins", the layout), the RFC configuration example (`plugins:`), the roadmap (item 32), plan 0020 (the release order) |
| Decision 8. Dependencies | Done, not released yet | `go 1.27.4` in every module and workspace; every Go module at its latest version (`go get -u -t ./...`); the npm packages at their latest versions (TypeScript 7, Vite 8, Vitest 5, `@vitejs/plugin-react` 6, jsdom 31, React 19.3, antd 6.7.2, `vscode-languageclient` 12, `@vscode/vsce` 4); the CI actions v7 (`download-artifact` v8); Node.js 26.13.1; PostgreSQL 19, MongoDB 9.0, Kafka 4.4.0, Vault 2.2, `golang:1.27.4`, `node:26.13.1`, distroless `static-debian13` |

## Deviations

| Stage | Deviation | Why |
|---|---|---|
| B1 | A plugin whose package the binary links already loads without an error | Go runs the `init` of a package once per process: the plugin's copy of it is the binary's. Only another package that registers a name the binary has is a second registration |
| B1 | Modules from a directory or a Go workspace are not compared before `plugin.Open` | Their build information has no version; `plugin.Open` compares the packages. A binary built in a workspace loads no plugin built outside it (the packages differ although the directories are the same); the error says so |
| B3 | The linux builds run in `golang:1.27.4-bookworm`, not on Ubuntu 22.04; the image is `debian:trixie-slim`, not bookworm | Debian 12 gives glibc 2.36 with the latest Go image; the image takes the latest Debian (decision 8) |
| 8 | `npm` stays the one of Node.js 26.13.1 (11.20.0, not 12.2.3) | npm comes with Node.js |
| 8 | TypeScript 7 needs `"types": ["node"]` in the VS Code extension's `tsconfig.json`; Vite 8 warns about CommonJS configurations: the web workspace is `"type": "module"` and imports with extensions. npm 11 runs no install script that is not allowed: `@vscode/vsce-sign` is denied (`allowScripts`), the extension is packaged without signing as before | — |

## The prototype and the measurements

See [§2 of the plan](0024-binary-plugins.md). On the branches: the throughput of a private engine kind without HTTP, linked and through the plugin built for the test binary, 103.1k and 101.0k commands/s (−2%) with an in-memory journal, 12.6k and 12.3k with a three-node journal (load average 15–18 on the machine).
