# Plan 0025: progress

| Stage | State |
|---|---|
| S1 | Done 2026-11-29: the lexer (`@`, `&&`, `\|\|`, `!`), the parser of the new syntax with E0022 for the old one and E0023 for misplaced annotations, AST annotation positions, the printer, `internal/legacy` (the parser of v0.2) and `reasonr fmt --migrate` for `.rr`, the rr blocks of Markdown (excerpts are wrapped into a declaration) and model sources in Go raw and interpreted strings |
| S2 | Done 2026-11-29: every `.rr` of the compiler, `std/ui.rr`, the RFC (blocks, prose, the grammar of §28.2, the new §6.5), the code explanations, the generators of the automatic UI and the scale model, `reasonr feature remove`, `explain`, the LSP (hover, annotation completion), the VS Code grammar and its test |
| S3 | Done 2026-11-29: the engine's test models and Go strings, web, dist (integration tests on PostgreSQL 19, MongoDB 9, Kafka 4.4, Vault 2.2), the auth module, the pilot model (35 and 36 tests on a reasonrd built from the branches) |

## Checks

- The taxi example built before and after `--migrate`: the schema, the UI program and the IR are identical; the bytecode is identical apart from the source line comments; the same for the `acme` extension and the test program.
- `make check` green in the compiler, engine, stateless, postgres, mongodb, kafka, vault, web and dist on branch `pilot-features`, with a workspace (`go.work`) of the branches. CI is off until the release (the author's decision of 2026-11-29).

## Deviations

1. The transitions of a layout node (`onDone:`) stay the last children of the node in the tree, as the lines of v0.2 were, so the node numbers of the UI program do not change. The walker visits the parts of a node in source order.
2. `label:` with a string literal is the node label; with anything else it is a primitive parameter (the standard `EntityPicker` has a parameter `label`).
3. A screen-level `on event Screen` line (outside a primitive) has no form in the new syntax; the only test that wrote it checked an error.
4. A duplicate annotation (`@language(en) @language(de)`) is E0023.
5. The examples of the compiler and the pilot model take the auth module from its sibling checkout (`replace` in `reasonr.yaml`) until the release; the release tags the module and puts the versions back.
