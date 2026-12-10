# Plan 0037: progress

The decisions of §6 were taken as recommended (the author's request of 2026-12-10, "implement 0037"): D1 Markdown rendered by GitHub, D2 the RFC stays in the compiler and the documentation copies it (changed the same day, below), D3 an agent drafts the Russian and a person reviews it, D4 `pilot-docs` its own repository, D5 the decisions written from the plans once.

| Stage | State |
|---|---|
| W0 | Done 2026-12-10. `reasonr-docs` with the seven parts and CONTRIBUTING (the page's shape, the samples' rules, the generated pages, the Russian, the release step); `doccheck`: the links and anchors, the pages nothing links to, the samples built by the compiler of `go.mod` (`rr`, `rr continue`, `rr fails CODE`, `rr test` run on `reasonrd`, `rr skip`, `rr from=repo:path#Lnn` excerpts), the Russian pages' freshness against the English history and the glossary's banned words; `refgen` (deviation 1); CI. Local repositories only (deviation 6) |
| W1 | Done 2026-12-10. Part 1 (install, a first model, a project), part 2 (31 pages, a page per feature, every top-level RFC section of the language linked), part 6 (the RFC of the release, the grammar and checks by link, the diagnostics generated with their examples). 50 samples build, 7 are tested on `reasonrd`. The link check found two broken anchors and two stale `feature tips` lines in the RFC, fixed in the compiler (`documentation`) |
| W2 | Done 2026-12-10. Part 3 (15 pages: kinds, configuration, stores, the HTTP API, the contract, MCP, integrations, the bus, sign-in, the interface, personal data, operations, plugins, scale) and part 4 (6 pages by task); the references of `reasonr` and `reasonrd` and the catalog of primitives generated |
| W3 | Done 2026-12-10, but for the READMEs' links (deviation 3). Part 5: authentication, the web, stateless, the engine kinds, PostgreSQL, MongoDB, Kafka, Vault, the distribution, each with its configuration |
| W4 | Done 2026-12-10. Part 7: the decisions of the plans 0001-0036 and the RFC's §35-37 by topic (11 pages) with a table of every plan to its decisions; every feature page links its own. RFC §37.1 had three rows still giving their first answers (uniqueness, localization, API versions), fixed in the compiler |
| W5 | Done 2026-12-10 for the hand-written pages (deviation 4). `reasonr-docs-ru`: 100 pages, each marked with its English page and commit, a glossary, the code filled from the English pages; `make check` there: no stale page, none untranslated, no banned term |
| W6 | Done 2026-12-10. `pilot-docs`: the domain, 18 pages of features in depth with 33 excerpts checked against `pilot-model` at its tag and pinned to their lines, how the pilot is built and run. The legacy system is not named |
| W7 | Partly. The release step is in CONTRIBUTING and the generated pages follow `COMPILER`/`REASONR`; the version tags come with 0.7.4; the skills do not point to the documentation yet (deviation 5) |

## D2 changed: the RFC moves into the documentation

The author's request of 2026-12-10: the RFC moves into `reasonr-docs`, a file per section, and is translated into Russian. The compiler keeps the example models (`examples/`), which its tests build and the engine's tests run; they are now the source of the RFC's model blocks, and the documentation checks each block against them (`rr from=compiler:examples/…`). The checks the compiler made of the RFC moved with it: every other block parses and is formatted, checked with the release's `reasonr fmt` (`rr fragment`); the compiler checks the cheat sheet's blocks. The docs Go module of the compiler, its sync and `make update`'s RFC step are gone. The compiler, the engine's plans and the skills link the specification in `reasonr-docs`, which is private until D1's site.

## Deviations

1. **The `engine.yaml` reference is checked, not generated.** The engine has no schema of its configuration: each part accepts its keys with `Node.Only`. `refgen -check` reads the engine of the release and fails when a key it accepts is named on no page of part 3, so the pages cannot fall behind the engine; the reference itself is written by hand. A schema in the engine would let it be generated.
2. **Shell samples are not run.** Commands with a marked output (§2) need a running engine and its stores; the samples of the language are built and tested instead, and the commands are the tools' own examples.
3. **The modules' READMEs do not link their pages.** The documentation is private and the modules are open source: a link would be broken for every reader outside. They link when the documentation becomes public (D1).
4. **The references stay English in Russian.** The diagnostics and the commands' usage are the tools' output: the Russian repository generates them as the English one does. The RFC is translated since it moved here (D2 changed).
5. **The skills do not point to the documentation yet**, for the same reason as deviation 3: `reasonr-skills` is public.
6. **Not pushed.** The three repositories are local (`docs` branches); creating them on GitHub as private and the first push wait for the author. The CI of `reasonr-docs-ru` and `pilot-docs` reads the private `reasonr-docs` with a secret `DOCS_TOKEN`.
