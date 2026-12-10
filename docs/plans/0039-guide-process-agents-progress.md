# Plan 0039: progress

The author approved the plan on 2026-12-10 with the decisions of §8 as recommended, but G6: no playground in the browser.

| Stage | State |
|---|---|
| R0 | Done 2026-12-10. Part 8 of `reasonr-docs`, `08-guide/`, with its entry page and the lesson's seven parts; the clinic in `examples/clinic` (two bounded contexts, four apps, an extension, fakes, a demo), built and tested by `make examples` on the memory and API drivers and by `make examples-web` through its apps, with every place of the apps covered; the exercises' tests are excerpts of their answers (`rr from=docs:…`), so the test shown is the one that passes |
| R1 | Done 2026-12-10. Parts 0 and 1, and the way of working (`how-we-work/`, 11 pages) |
| R2 | Waits for the author: two or three analysts take parts 0–1 (G7) |
| R3 | Done 2026-12-10. Parts 2–4 |
| R4 | Done 2026-12-10. Parts 5–8; the clinic complete |
| R5 | Done 2026-12-10. Appendices A–E; every page of part 2 links its lessons under "In the guide" (native modules link the platform change) |
| R6 | Done 2026-12-10 but for the first measured run. `reasonr docs` in the compiler (`internal/agentdocs/`: the loop, the rules, the recipes, the process, and the cheat sheet; the compiler's tests build every recipe, and keep its copy of the cheat sheet equal to `docs/cheatsheet.md`); the skills read it (`reasonr-skills`, branch `rfc-in-docs`); five evaluation tasks in `reasonr-docs/evals` with hidden tests and reference solutions, which `make check` runs (each solution passes, the clinic alone fails) |
| R7 | Done 2026-12-10. `reasonr-docs-ru`: the guide, the evaluations, the language pages' links; `make check` there: no stale page, none untranslated, no banned term |

## Decided on the way

- **RFC §37.2 closed.** Its two open questions (ordering an integration, ordering from the engine developers) are decided by the guide's pages "An integration" and "A platform change"; §37.2 says so.
- **The Russian specification follows the glossary.** The terms "фейк", "фичефлаг", "область доступа" and "fan-out" replaced the ones the first translation used.

## Deviations

1. **No measured run of the agents yet.** `evals/run.sh agent <command>` runs an agent on every task; the first run, and its pass rate in the release notes, come with the release that ships `reasonr docs` (0.7.4), so the agents read the pack of the compiler they run.
2. **`llms.txt` and `llms-full.txt` are not files in the documentation.** They are `reasonr docs` and `reasonr docs --all` of the installed compiler, which matches its version by construction; the documentation's refgen does not copy them, since the release it describes (0.7.3) has no `reasonr docs`.
3. **Appendix A and the recipes are two texts.** The guide's appendix is for people and links lessons; the compiler's recipes are for agents and carry models that build. Both list the same tasks; a shared source would make the compiler depend on the documentation.
4. **The Russian guide links the clinic in the English repository**, which holds the only copy of `examples/clinic`.
