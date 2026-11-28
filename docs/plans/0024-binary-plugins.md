# Plan: binary plugins — `.so` kinds and adapters loaded by an official reasonrd

| | |
|---|---|
| **Basis** | [Roadmap](../roadmap.md), item 32; [plan 0022](0022-plugins.md) §7; the author's requirements of 2026-11-28: a closed-source engine kind or adapter is shipped as a binary and loaded by the public `reasonrd`, not linked from its source; the plugins are named by `plugins:` in `engine.yaml`; the host is an official build of `reasonrd`, its image is published to `ghcr.io/tycheg/reasonrd` from CI; every dependency is raised to its latest version (Go, Node.js, Go modules, npm packages, CI actions, service images) |
| **Status** | Approved 2026-11-28; [progress](0024-binary-plugins-progress.md) |
| **Branch** | `plan-0024` |

---

## 1. Goal

Anyone runs a kind or an adapter they have no source of: they download the official `reasonrd` and a plugin `.so` built for it, name the plugin in `engine.yaml`, and the engine works as if the plugin were linked — the same commands, the same configuration, calls in-process. A plugin from source is built for any `reasonrd` binary by the builder.

The manifest of plan 0022 stays: it is the way for Windows, for a binary without cgo, and for a distribution that links everything.

## 2. The prototype (2026-11-28)

The public `reasonrd` v0.1.1 of `reasonr-dist`, with a loader added to its `main.go`, and a private engine kind built as a plugin from its released module:

| Check | Result |
|---|---|
| The kind's packages and its commands load with `plugin.Open`; the taxi acceptance tests on a three-node cluster of that kind | 35 and 36 tests pass; without the plugin: `engine "…" is not linked into this binary` |
| Go 1.27.1 on macOS 27.2 | Even an empty plugin fails: `dlopen … chained fixups, seg_count does not match number of segments`. Go 1.27.4 loads it (1.27.1 needs `-ldflags=-extldflags=-Wl,-no_fixup_chains`) |
| A plugin built without `-trimpath` for a `-trimpath` host, or with another Go | `plugin was built with a different version of package internal/goarch` |
| The plugin module after `go mod tidy` | Drops the host's requirements, and MVS may choose older versions of shared modules: the plugin module must keep the whole build list of the host |
| The kind's throughput without HTTP (512 workers, 5 s; three alternating runs on a loaded machine) | In-memory journal: linked 111.3k / 110.8k / 109.8k commands/s, plugin 106.9k / 108.0k / 108.4k (−2.5%); a three-node journal: 14.6k / 16.1k / 14.0k vs 14.9k / 15.6k / 12.4k (noise) |
| `go version -m plugin.so` | Prints the plugin's Go version, build settings and modules: the loader can check them before `dlopen` |

## 3. Decisions

| # | Decision |
|---|---|
| 1 | **A binary plugin is a Go plugin** (`go build -buildmode=plugin`) whose packages register in `init()` through `port/registry` and `kind` — the same packages a manifest links. Linux and macOS with cgo; no Windows. A loaded plugin is never unloaded |
| 2 | **`plugins:` in `engine.yaml`** — a list of `.so` paths, relative to the configuration file. `server.Main` finds `--config` in the arguments, reads `plugins:` and loads them before it chooses the subcommand: a plugin's kind, adapters, codecs and commands (`reasonrd <command> --config …`) work as linked ones. `--plugin path` (repeatable) loads one for a command without a configuration. A child process (`reasonrd test`, `dev`) gets the same configuration and loads the same plugins |
| 3 | **A check before `dlopen`.** The loader reads the plugin's build information (`debug/buildinfo`) and compares it with the host's: the Go version, `GOOS`/`GOARCH`, `-trimpath`, `CGO_ENABLED`, `-tags`, and the version and sum of every module present in both. A difference is an error naming the plugin, the host and each module: `acme-kind.so is built for reasonr-engine v0.1.2, this reasonrd has v0.2.0: download the plugin for reasonrd v0.2.0`. A package the binary links already is the binary's (Go runs its `init` once); another package that registers a name the binary has is an error, not a panic |
| 4 | **The builder builds plugins for a host**: `reasonr-build -f plugin.yaml --host path/to/reasonrd -o x.so`. It reads the host's build information, writes a module that requires exactly the host's modules plus the plugin's, and rejects a plugin that raises a shared module (it names the module and who requires the newer version). It builds with the host's Go (`GOTOOLCHAIN`), `-trimpath`, tags and platform. In `plugin.yaml`, `engine:` and `port:` may be omitted; when given, they must match the host |
| 5 | **Official builds of `reasonrd`**: on a tag, the CI of `reasonr-dist` builds `reasonrd` with a pinned Go (`toolchain` in `go.mod`), `-trimpath` and cgo for linux/amd64, linux/arm64 and darwin/arm64, and attaches `reasonrd_<version>_<os>_<arch>.tar.gz` and `SHA256SUMS` to the GitHub release; the linux builds run in `golang:1.27.4-bookworm` (glibc 2.36). `go install …/reasonrd@version` stays; a closed plugin loads only into an official build, a plugin from source into any binary through decision 4 |
| 6 | **A plugin is released per host release and platform**: `<name>_<plugin version>_reasonrd-<host version>_<os>_<arch>.so`. A Go patch release of the official build is a new host release, and every plugin is rebuilt for it |
| 7 | **The engine image** `ghcr.io/tycheg/reasonrd:<version>` (and `:latest`, linux/amd64 and linux/arm64) is the official linux binary on `debian:trixie-slim` (glibc, not static), published by the release workflow; a plugin is added by a `COPY` and `plugins:` in its configuration |
| 8 | **Every dependency at its latest version** (2026-11-28): Go 1.27.4 (`go 1.27.4` in every `go.mod`), Node.js 26.13.1, the Go modules and npm packages, the CI actions (v7), the service images (PostgreSQL 19, MongoDB 9.0, Kafka 4.4.0, Vault 2.2, Debian 13). Hence every repository is released as v0.2.0 |

## 4. Configuration

```yaml
# engine.yaml
engine: acme                    # a kind a plugin registers
plugins:
  - ./plugins/acme-kind_1.0.0_reasonrd-0.2.0_linux_amd64.so
  - /opt/reasonr/oracle.so
stores:
  main: { type: oracle, dsn_env: ORACLE_DSN }   # an adapter a plugin registers
```

```yaml
# plugin.yaml — the manifest of a plugin (decision 4)
module: example.com/acme/oracle-plugin
binary: oracle.so
plugins:
  - example.com/acme/reasonr-oracle v1.2.0
replace:
  example.com/acme/reasonr-oracle: ./oracle
```

```bash
curl -LO https://github.com/tycheg/reasonr-dist/releases/download/v0.2.0/reasonrd_0.2.0_linux_amd64.tar.gz
reasonr-build -f plugin.yaml --host ./reasonrd -o oracle.so
reasonrd --config engine.yaml --model model/
```

## 5. Stages

| Stage | Repository | Content | Done when |
|---|---|---|---|
| B1 | engine | **The loader**: `plugins:` and `--plugin` in `server.Main`, decision 3 with its errors, the duplicate registration as an error; `plugins` in the configuration reference and the engine README ("Plugins": linked and binary) | the builder's test builds a host from a manifest and the test adapter as a plugin for it; the host loads it and runs `migrate` with the adapter; a plugin for another host and a duplicate are refused with the messages of decision 3 |
| B2 | engine | **The builder for a host**: `--host` (decision 4), the `reasonr-builder` image builds a plugin for a linux host | a plugin built by `--host` loads; a plugin that raises a shared module is refused before the build |
| B3 | dist | **Official builds**: `toolchain go1.27.4`, the release workflow (decision 5), the `reasonrd` image (decision 7), the README: download, verify, plugins | a tag gives a release with three archives and sums; the downloaded binary runs `reasonrd dev` and loads the test plugin built for it |
| B4 | compiler | The roadmap (item 32 done), plan 0020 §8 (the release order ends with the binaries of `reasonr-dist`) | — |

Releases: every repository gets v0.2.0 (decision 8), in the order of plan 0020 §6. Each stage is its own commit on the branch `plan-0024` of its repository; `make check` of each touched repository, and before the report the documented commands as a user: the downloaded official `reasonrd`, a plugin built for it, `reasonrd dev`, `reasonrd test --config` with `plugins:`.

## 6. Not in this plan

- Plugins on Windows and in a binary without cgo — they are linked by a manifest (plan 0022).
- Unloading or reloading a plugin without a restart: Go plugins cannot be unloaded.
- darwin/amd64 builds — added if asked for.
- Out-of-process plugins and WebAssembly — not done (the author's decision of 2026-11-27).

## 7. Risks

| Risk | Likelihood | Mitigation |
|---|---|---|
| A Go release breaks plugins on a platform (as 1.27.1 on macOS 27) | Medium | Go is pinned in the official build; its CI loads a test plugin on every platform before publishing |
| A plugin and the host drift | Certain without a check | Decision 3 before `dlopen`, decision 6 in the file name |
| Calls into the host from a plugin are slower (position-independent code) | Measured | −2.5% of throughput without HTTP in the prototype; measured again on every release of a plugin that is sensitive to it |
| glibc of the official linux build is newer than the target system | Low | Built on Debian 12 (glibc 2.36); the image carries its own |
| A binary built in a Go workspace (`go.work`) | Certain | Its packages differ from the same directories outside the workspace: it loads no plugin; the error says so. Official builds and the builder do not use one |
