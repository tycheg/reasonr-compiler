# Plan: documentation — the language, the engine, the modules and why

| | |
|---|---|
| **Basis** | [Roadmap](../roadmap.md), item 14. The author's requirements of 2026-12-09:<ul><li>the language specification;</li><li>every feature of the language and the engine described;</li><li>why each decision was made;</li><li>English and Russian, in separate repositories, private for now;</li><li>every standard module;</li><li>the pilot's own documentation, in English only: the domain in brief, the language's features in depth.</li></ul> |
| **Status** | W0-W6 done 2026-12-10, W7 partly: [progress](0037-documentation-progress.md); the decisions of §6 taken as recommended |
| **Repositories** | `reasonr-docs` (English), `reasonr-docs-ru` (Russian), `pilot-docs` (the pilot, English); all private |

---

## 1. What there is today

The knowledge exists, but it is spread out and written for the people who build the framework:

| Source | What it holds | What it lacks for a reader |
|---|---|---|
| RFC-0001 (`docs/rfc`, about 44 000 words) | The normative language and engine; examples the compiler checks (`TestRFCSync`) | A path for a newcomer; the reasons are mostly elsewhere |
| The cheat sheet (`docs/cheatsheet.md`) | Every construct on one page | Explanations |
| The plans (`docs/plans` of each repository, 0001–0036) | The decisions, their alternatives, deviations, progress | Order by topic: a decision is found by the plan's number |
| The modules' READMEs | Configuration and running | One style, one place |
| The skills (`reasonr-skills`, `reasonr-ux-skills`) | How an agent does a task | A reference behind them |
| The pilot (`pilot-*`) | A real application of every feature | A guide to it |

The plan turns these sources into documentation. It writes no new design: where the docs find a gap or a contradiction, the gap goes back to the RFC or the code.

## 2. The framework documentation

One structure in both languages. **The English repository is the source**, and the Russian one follows it page by page.

| Part | Contents | Built from |
|---|---|---|
| **1. Getting started** | Install, a first model, `reasonr check`, `reasonrd test`, `reasonrd dev`; the four parts of a project (model, integrations, UI, platform) | The READMEs, the taxi example |
| **2. The language** | A page per feature: entities and actors, values and enums, commands and queries, events and errors, rules, state machines, counters, timers, projections, streams, history, time zones and files, external systems and integrations, bounded contexts, the ACL and aggregates, access (scopes, configurable roles), personal data and `forget`, feature flags, tenant extensions, apps, screens and primitives, texts and languages, traits and native modules, tests, demos and performance tests | The RFC, the cheat sheet |
| **3. The engine** | The engine kinds; stores; `engine.yaml`, key by key; the HTTP API, the API contract and OpenAPI; MCP; the integration contract; notifications; sign-in and sessions; telemetry; operations (migrations, key rotation, rollout of flags, impersonation); plugins and distributions; performance and scale | RFC §29–31, the engine's plans and README |
| **4. Tools** | `reasonr` and `reasonrd` command by command; the LSP and the VS Code extension; the test drivers (`memory`, `api`, `web`, `mcp`, `manual`), coverage and impact analysis; load tests; the skills for agents | RFC §27, §33; the commands' help |
| **5. Modules** | Every standard module: what it gives, how it is configured and checked: authentication (Keycloak, the portal, the phone, machines, agents), PostgreSQL, MongoDB, Kafka, Vault, the web (runtime, catalogs, themes, maps), the distributions | The modules' READMEs and plans |
| **6. The specification** | RFC-0001 as released, with the grammar and the list of diagnostics (each code: what it means and how it is fixed) | The RFC; the compiler's diagnostics |
| **7. Why** | Every decision with the alternatives it beat and the reason, by topic; each feature page links its decisions here | The plans' decision tables and deviations |

The private repositories also hold the modules that are not open source.

Every page of the language and engine parts has the same shape:
1. what the feature is for;
2. a minimal example;
3. how it behaves, including the edge cases;
4. how the engine runs it;
5. its decisions (part 7).

**Reference pages are generated, not written:** the CLI flags, the `engine.yaml` keys, the diagnostics, the primitives and their props. A generator in each tool's repository writes them, so they cannot drift from the code.

**Every code sample is checked.** A ReasonR sample compiles with the released `reasonr`, and a sample marked as a test passes with `reasonrd test`; shell commands with a marked output are run. CI fails on a broken sample, as the compiler's `TestRFCSync` does for the RFC today.

## 3. Russian

- **Two repositories,** the author's requirement: `reasonr-docs-ru` mirrors the structure of `reasonr-docs`.
- **Each Russian page names the English commit it translates.** CI lists the pages whose English source changed since then, and a release lists the stale pages.
- **A glossary** fixes the terms once: bounded context, unit of work, aggregate, actor, projection and so on. The Russian pages use only its terms, and a check finds terms outside it.
- An agent drafts the translation, and a person reviews it. The code samples are the English ones: identifiers stay in English.

## 4. The pilot's documentation

**`pilot-docs`, English only.** The reader is an engineer who wants to see the language on a real system:
- **The domain, briefly:** a taxi company, its riders and drivers, bookings and jobs, dispatch, fares and payments, the call center, the office, tenants as taxi companies.
- **The language's features, in depth:** a page per feature the pilot uses: where in the pilot, the code (linked to the line in `pilot-model`), why the pilot uses it this way, and what the tests check. Examples: the ride and the call as state machines, counters of a unit's balance, H3 and Earth as native modules, projections for the ride report, `forget` of a rider, the API contract of the corporate booking, a feature flag, Stripe and the PBX as external systems, sign-in by phone, the dispatch robot as an integration.
- **How the pilot is built and run:** the four repositories, the releases, the manual test runs.

The legacy system the pilot replaced is not named.

## 5. Process

- **A release is done when its documentation is.** The release (its order is in plan 0020 §3) gets a step: the English pages of every changed feature are updated, the generated references are regenerated, and the stale Russian pages are listed.
- **Each version has its documentation:** a tag `vX.Y.Z` in the docs repositories with every framework release; `main` is the latest release plus what is coming.
- **The skills point to the documentation** instead of repeating it, so an agent and a person read the same text.

## 6. Decisions to make

| # | Question | Recommendation | Alternative |
|---|---|---|---|
| D1 | How the documentation is read while the repositories are private | **Markdown rendered by GitHub**, with a table of contents per part. A site comes when the documentation becomes public | A static site (Astro Starlight, MkDocs Material) hosted privately: it needs hosting with sign-in |
| D2 | Where the specification lives | The RFC stays in the compiler as the normative source the compiler checks; the docs repositories take a copy at each release | **Decided 2026-12-10: the RFC moves into `reasonr-docs`**, a file per section; the compiler keeps the example models, against which the documentation checks the RFC's blocks |
| D3 | The Russian translation | **An agent drafts it, a person reviews it,** through the glossary | Written by people only |
| D4 | The pilot's documentation | **Its own repository `pilot-docs`** | `pilot-model/docs` |
| D5 | The decisions' part | **Written from the plans once, then kept by the plans:** a new plan's decisions go into part 7 with its stage | Links to the plans only |

## 7. Stages

| Stage | Result | Done when |
|---|---|---|
| **W0. Repositories** | `reasonr-docs`, `reasonr-docs-ru` and `pilot-docs`, private; the structure of §2; CI: links, the samples' check, the Russian pages' freshness, the glossary | An empty page in each part passes CI |
| **W1. The language** | Parts 1, 2 and 6 in English; the diagnostics list | Every RFC section is linked from a page of part 2; every sample compiles |
| **W2. The engine and the tools** | Parts 3 and 4; the generated references | Every `engine.yaml` key and every command flag has its generated reference |
| **W3. The modules** | Part 5, every standard module | Each module's README links its page, and its configuration is described there |
| **W4. Why** | Part 7 from the plans 0001–0036 | Every decision of a plan is in part 7, and every feature page links its own |
| **W5. Russian** | `reasonr-docs-ru` for W1–W4 | No stale page; the glossary check passes |
| **W6. The pilot** | `pilot-docs` | Every language feature the pilot uses has its page with the pilot's code |
| **W7. Into the releases** | The release step of §5, the version tags, the skills pointing to the docs | The next release (0.7.x) ships with its documentation |

W1–W4 go in order, since each part links the ones before it. W5 follows each part as it is done, and W6 starts after W1.
