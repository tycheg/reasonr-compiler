# Plan 0024 progress: binary plugins

[Plan](0024-binary-plugins.md). Branch `plan-0024` of every repository.

| Stage | State | What is done |
|---|---|---|
| B1. The loader | Done | `internal/plugins` of the engine: `--plugin` (taken out of the arguments, also `-plugin` and `=path`), `plugins:` of the configuration `--config` names (relative to its file; `config.Config.Plugins`), `REASONR_PLUGINS` carries them to the processes `reasonrd test` and `dev` start; the build information of the plugin is compared with the binary's before `plugin.Open` (Go, the build settings, cgo of the binary, the version and sum of every module both contain), a panic of `init` (a second registration) is an error. `server.Main` loads them before it chooses the subcommand |
| B2. The builder for a host | Done | `reasonr-build --host` (`cmd/reasonr-build/plugin.go`): the plugin module requires every module of the binary at its version, the binary's Go (`GOTOOLCHAIN`), platform, `-trimpath`, tags and compiler flags; a module the plugin needs newer is refused before the build with the modules that require it; the built plugin is compared as the loader compares it. Every binary of the builder is built with `-trimpath`. `TestPlugin` builds a host from a manifest and the test adapter for it: `plugins:` and `--plugin` load it, a plugin without `-trimpath` and a second registration of a name are refused |
| B3. Official builds | Done, released | `reasonr-dist`: `make release` (cgo, `-trimpath`, the archive with the license), `make smoke` (the plugin of `smoke/` built for `bin/reasonrd` registers a command and runs), `make image`, the `Dockerfile` (`debian:trixie-slim`), the release workflow (linux in `golang:1.27.4-bookworm`, darwin on `macos-15`, the GitHub release with `SHA256SUMS`, the image `ghcr.io/tycheg/reasonrd` for linux/amd64 and linux/arm64); CI runs `make release smoke` |
| B4. Documentation | Done | The engine README ("Binary plugins", the layout), the RFC configuration example (`plugins:`), the roadmap (item 34), plan 0020 (the release order) |
| Decision 8. Dependencies | Done, released | `go 1.27.4` in every module and workspace; every Go module at its latest version (`go get -u -t ./...`); the npm packages at their latest versions (TypeScript 7, Vite 8, Vitest 5, `@vitejs/plugin-react` 6, jsdom 31, React 19.3, antd 6.7.2, `vscode-languageclient` 12, `@vscode/vsce` 4); the CI actions v7 (`download-artifact` v8); Node.js 26.13.1; PostgreSQL 19, MongoDB 9.0, Kafka 4.4.0, Vault 2.2, `golang:1.27.4`, `node:26.13.1`, distroless `static-debian13` |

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

## The release v0.2.0 (2026-11-28)

Tags `v0.2.0` in every repository, in the order of plan 0020 §6: the compiler (`docs/v0.2.0`), the contract `port/v0.2.0`, the engine, stateless, PostgreSQL, MongoDB, Kafka, Vault, web (`bundle/v0.2.0`, `driver/v0.2.0`; npm `@tycheg/reasonr-runtime` and `-std-ui` 0.2.0, `-vite` 0.2.1), the distribution, auth, the pilot. The tag of the distribution published `reasonrd` 0.2.0 for linux/amd64, linux/arm64 and darwin/arm64 with `SHA256SUMS` to its GitHub release and the image `ghcr.io/tycheg/reasonrd:0.2.0` (and `:latest`), public.

Checked as a user: the downloaded darwin build (go1.27.4, `-trimpath`, cgo) loads a binary plugin built for it with `reasonr-build --host`, and a private engine kind built so passed the taxi acceptance tests on three nodes (35 and 36); the image runs `reasonrd test` on the taxi model (35 and 36); the pilot model on the image `taxi-engine:0.2.0` built from the released modules (35 and 36).

| Deviation | Why |
|---|---|
| `@tycheg/reasonr-vite` 0.2.1 (web `v0.2.1`) a few minutes after 0.2.0 | TypeScript 7 exports no `bin/` subpath: `reasonr-ui typecheck` of 0.2.0 could not find `tsc`. The tests of the web repository do not run that command; the platform UI test of the distribution found it. 0.2.1 takes the path from the package's `bin` field |
| The test of two contract versions in the builder uses port v0.3.0 | The engine now requires port v0.2.0 |

## The release v0.2.1 (2026-11-28)

Tags `v0.2.1` of the engine (port stays v0.2.0) and of the distribution: `reasonrd` 0.2.1 on the three platforms and `ghcr.io/tycheg/reasonrd:0.2.1`. A private engine kind's plugin built for `reasonrd` 0.2.0 found two faults the releases of the framework had not:

| Fault | The fix |
|---|---|
| On linux/amd64 no plugin that links `github.com/pierrec/lz4/v4` builds: v4.1.32 and later do not assemble with `-buildmode=plugin` ("when dynamic linking, R15 is clobbered"); Kafka links it into `reasonrd` | `reasonrd` replaces it with v4.1.31; the smoke plugin of the release links every plugin of `reasonrd`, so that a package a plugin cannot be built with fails the release of `reasonrd` |
| The output stream stopped for every tenant: an ephemeral test tenant is deleted when its test ends, and the projections, forget journal and ACL handlers retried forever the units of work of that tenant they had not reached yet; each later query with `after` answered `notReady`. Rare on a fast machine, every second run on CI runners | Such a unit has nothing to deliver (`TestDeletedTenant`), as the outbox reader of the row stores already treated it |

The replace of lz4 in the `go.mod` of the distribution made `go install github.com/tycheg/reasonr-dist/cmd/reasonrd@v0.2.1` refuse the module. Tags `v0.2.1` of the Kafka adapter (franz-go v1.22.1, which needs lz4 v4.1.30) and `v0.2.2` of the distribution pin lz4 v4.1.31 by requirement; `make check` of the distribution refuses `replace` and `exclude`. The pilot repositories `v0.2.1` pin the compiler (`COMPILER`, v0.2.0) and `reasonrd` (`REASONR`, v0.2.2) apart; the image `taxi-engine:0.2.1` is on the engine v0.2.1.
