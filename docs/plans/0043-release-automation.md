# Plan: automating the framework's release

| | |
|---|---|
| **Basis** | The author's request of 2026-12-12: a separate plan to automate releasing ReasonR. The scope below is a proposal: the decisions of §7 are the author's |
| **Status** | Draft 2026-12-12 |
| **Repositories** | a new private `reasonr-release` (the manifest and the tool), every framework repository (their release workflows) |

---

## 1. How a release is made today

A release (0.7.1 on 2026-12-06, 0.7.2 on 2026-12-07, 0.7.3 on 2026-12-09) is done by hand by an agent with the author's go-ahead, over twenty repositories, one version for all of them:

1. Merge each repository's feature branches into `main`.
2. Move the pins to the new version: the engine's requirement of the compiler, `reasonr-dist`'s manifest and `go.mod`, the auth module's Makefile, the documentation's `COMPILER`/`REASONR` and `go.mod`, the pilot's `reasonr.yaml`, Makefiles and manifests, `pilot-docs`' `MODEL` and its links to lines of the model, the npm dependencies, the template of `reasonr new` (`internal/scaffold`).
3. Run each repository's CI targets locally (gofmt, staticcheck, the generated goldens, the tests, the tests on PostgreSQL).
4. Tag in dependency order: the compiler, the engine, the web packages with npm, the distribution with its binaries and image, the auth tools, the private engine kind, the pilot's model, interface, platform and integrations, the skills, the plan.
5. Publish the npm packages (the token from the keychain), the GitHub releases, the images.
6. Regenerate the documentation's references from the released tools; write the release's table into the pilot's progress.
7. Delete the merged branches.

Each release cost hours and taught a lesson that lives only in the notes:
- the Go proxy cached "not found" for a module asked before its tag existed, for about half an hour, so dependants had to build with `GOPROXY=direct`;
- a test that runs only with a service (PostgreSQL, Kafka) is skipped locally and so was not checked;
- the distribution's macOS job sat unqueued and was cancelled;
- the private kind's release needs the distribution's binaries first;
- a public repository must not name the private ones or the pilot's legacy system: the words were checked by hand, and once a commit message had to be rewritten.

## 2. The goal

**One command, one approval.** `reasonr-release plan 0.7.5` shows what will happen; the author approves it once; `reasonr-release run` does every step, resumes after a failure, and stops only where a person must decide. The lessons above become checks the tool makes.

## 3. The release manifest

`reasonr-release/release.yaml` describes the framework once:

```yaml
version: 0.7.5
repos:
  - name: reasonr-compiler
    public: true
    go: [github.com/tycheg/reasonr-compiler]
  - name: reasonr-engine
    public: true
    go: [github.com/tycheg/reasonr-engine, github.com/tycheg/reasonr-engine/port]
    needs: [reasonr-compiler]
  - name: reasonr-web
    public: true
    go: [github.com/tycheg/reasonr-web/bundle/src, github.com/tycheg/reasonr-web/driver/src]
    npm: [packages/runtime, packages/std-ui, packages/vite]
    needs: [reasonr-engine]
  - name: reasonr-dist
    public: true
    needs: [reasonr-engine, reasonr-web, reasonr-stateless, reasonr-postgres, reasonr-mongodb, reasonr-kafka, reasonr-vault]
    artifacts: [github-release, image]
  # … the adapters, auth, the private kind, the skills, the documentation, the pilot
pins:
  - { repo: reasonr-engine, file: go.mod, module: github.com/tycheg/reasonr-compiler }
  - { repo: reasonr-compiler, file: internal/scaffold/scaffold.go, const: Version }
  - { repo: reasonr-docs, file: Makefile, var: [COMPILER, REASONR] }
  - { repo: pilot-model, file: reasonr.yaml, module: github.com/tycheg/reasonr-auth }
  # … every pin of §1, step 2
words:            # never in a public repository's files or commit messages
  file: forbidden.txt
```

The order of the tags is the graph of `needs`; the pins are the edges made concrete. A new pin is a line here, not a step to remember.

## 4. The tool

`reasonr-release`, in Go, runs on a person's machine or in the release repository's workflow:

| Step | What it does | What it checks |
|---|---|---|
| `plan` | per repository: the commits since its last tag, the branches to merge, the pins to move, the artifacts to publish; the release notes drafted from the commits and the plans' progress | every branch named merges cleanly; every repository's `main` is green |
| `prepare` | a `release-X.Y.Z` branch per repository with the merges and the pins moved | the forbidden words in every public repository's files, commit messages and branch names; each repository's CI targets, the service-backed tests included (PostgreSQL, MongoDB, Kafka in containers) |
| `run` | in the graph's order: merge, tag, wait, publish | a module is served by the Go proxy (`proxy.golang.org/<module>/@v/<version>.info`) before any dependant builds; an npm version is visible in the registry before the web builds use it; a GitHub release's binaries exist before the private kind's release builds |
| `docs` | the documentation's pins moved, its references regenerated from the released tools, its checks run; the Russian markers' report | `doccheck` and `refgen -check` with no problem |
| `verify` | from a clean machine: `go install` of each command at the version, `reasonr new` of both layouts and `make check` in each part, the official image's smoke test, the pilot's matrix | all green |
| `finish` | the release's table in the pilot's progress, the merged branches deleted, the next version's pins prepared | — |

**State and resuming.** Each step writes what it did to `releases/X.Y.Z.json` in the release repository; a step already done is skipped, so `run` after a failure continues where it stopped. A tag is never moved once pushed: a fault after it is a new patch release.

**Waiting rather than working around.** The proxy's negative cache is avoided by order: nothing asks for a version before its tag is pushed, and the tool polls the proxy instead of falling back to `GOPROXY=direct`.

**The approval.** `plan` prints the whole release; `run` refuses to push without `--approved <hash of the plan>`, so what the author approved is what runs. An unexpected change (a new commit on `main` since the plan) invalidates the approval.

## 5. The repositories' own workflows

The tool tags; each repository's workflow builds and publishes on its tag:
- the compiler: nothing to publish (the Go proxy serves it);
- the web: the npm packages with provenance (a token in the repository's secrets for the workflow, the keychain's token for a run from a machine);
- the distribution: the binaries for every platform, `SHA256SUMS`, the image, all signed (cosign, keyless);
- the private kind: its binaries and image, after the distribution's;
- the documentation: its site, once it has one.

A macOS job that does not start in 15 minutes is retried once and then reported, with the local `make release` named as the fallback.

## 6. Risks

- **The tool does too much at once.** Every step runs alone (`reasonr-release run --step tag`), and `plan` shows exactly what each will do.
- **A secret in the wrong place.** The npm and GitHub tokens come from the workflow's secrets or the machine's keychain; the tool never prints them.
- **The forbidden words in a public repository.** The words live only in the private release repository; the check covers files, commit messages and branch names before anything is pushed, and the tool refuses to push a public repository that fails it.

## 7. Decisions to make

| # | Question | Recommendation | Alternative |
|---|---|---|---|
| R1 | Which repositories a release tags | **Every framework repository, the unchanged ones too**, so every pin is the one version and the template needs no separate versions of the contract and the adapters | Only the changed ones (today: the adapters and the contract stayed at 0.7.1) |
| R2 | Where it runs | **The release repository's workflow, with a GitHub App's token for the repositories**; a person's machine as the fallback | Always from a machine |
| R3 | The approval | **One per release, on the plan's hash** | One per repository |
| R4 | The release notes | **Drafted from the commits and the plans, edited by the author**, the same text in every repository's GitHub release | Per repository, by hand |
| R5 | Signing | **cosign keyless for the binaries and images, npm provenance**; the Go checksum database for the modules | No signing |
| R6 | The pilot | **Released by the same run**, as the framework's first user | Its own release after the framework's |

## 8. Stages

| Stage | Result | Done when |
|---|---|---|
| **A0. The manifest** | `release.yaml` with every repository, edge and pin of §1; `plan` prints a release from it | `plan` for 0.7.5 lists what 0.7.4 did by hand |
| **A1. Prepare** | The branches, the merges, the pins, the forbidden words, the CI targets with the services | 0.7.5's `prepare` is green with no step by hand |
| **A2. Run** | The tags in order, the waits on the proxy and the registry, the publishing through the repositories' workflows; resuming | 0.7.5 released by `run` |
| **A3. Docs and verify** | The documentation's pins and references; the clean-machine check with `reasonr new` | 0.7.5's documentation and template verified by the tool |
| **A4. In the workflow** | The release run from the release repository's workflow, the approval on the plan's hash | 0.7.6 released without a person's machine |

The delivery plan (0042) reuses the pins' bot for products: the bot moves a product's pins to a release the tool made.
