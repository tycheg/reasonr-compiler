# ReasonR roadmap

| | |
|---|---|
| **Purpose** | The top-level plan of the framework: what is done and what comes next. The language is described in [RFC-0001](https://github.com/tycheg/reasonr-docs/blob/main/06-specification/rfc/README.md) |
| **How it is kept** | An item is taken into work with its own plan `docs/plans/NNNN-*.md` in the repository it concerns (decisions, stages, progress); here — a link to the plan and the status. New directions are added to §2. The pilot's roadmap is in the pilot platform repository (`pilot-platform/docs/roadmap.md`) |
| **Updated** | 2026-12-12 |

Completed plans are kept as a record of the decisions and the progress; their normative decisions are in the RFC sections named below.

---

## 1. Done

| Stage | Result | Done when | Where |
|---|---|---|---|
| **0. RFC** | The language specification, the grammar, examples | The RFC is accepted | [RFC-0001](https://github.com/tycheg/reasonr-docs/blob/main/06-specification/rfc/README.md) |
| **1. Compiler** | The lexer, the parser, semantic analysis, diagnostics, `fmt`, a basic LSP, the module and extensions (`extend`, `on`, `rule`) | The examples compile; negative tests for each error | RFC §28; [plan 0001](plans/0001-compiler.md) |
| **2. Interpreter + in-memory engine** | Bytecode, the VM, the test runner `--driver memory` | The taxi tests pass; 0 allocations per command | RFC §29; [plan 0002](plans/0002-interpreter.md) |
| **3. Stateless engine, PostgreSQL, HTTP API, composable infrastructure** | The engine ports and kernel, the memory and PostgreSQL adapters, storage, uniqueness, timers, the outbox, migrations, the HTTP API, notifications, `engine.yaml`, `--driver api` | The same tests through the API; port conformance tests; a load test | RFC §30–31; [plan 0003](https://github.com/tycheg/reasonr-engine/blob/main/docs/plans/0003-engine.md) |
| **4. Personal data** | Encryption, blind indexes, `forget`, `reasonr pii`, KMS, the `forget` log, migrations and operations | Crypto-shredding tests on memory and through the API; personal data conformance tests; a load test with encryption | RFC §20; [plan 0004](https://github.com/tycheg/reasonr-engine/blob/main/docs/plans/0004-personal-data.md) |
| **5. Integrations** | The external system role, `timeout` as a model timer, `*.fake.rr` fakes, the request delivery queue, the integration service contract and JWT, the CloudEvents bus and Kafka, projections by version | The taxi end-to-end scenario on fakes in memory and through the API; conformance tests of the request queue, the bus and projections; a load test with the bus and the integration service | RFC §18; [plan 0005](https://github.com/tycheg/reasonr-engine/blob/main/docs/plans/0005-integrations.md) |
| **6. UI** | Apps, screens, primitives, the standard catalog on React, the automatic UI, the app API, `--driver web` with places | The same tests through a browser; every taxi place is covered | RFC §22; [plan 0006](https://github.com/tycheg/reasonr-engine/blob/main/docs/plans/0006-ui.md) |
| **Repository structure** | Docs, examples of three parts (model, integrations, platform), the compiler and the engine apart | `make check` in each part; the compiler does not depend on the engine | [plan 0007](plans/0007-structure.md); S8 (tags and publishing) — on command, replaced by phase C of [plan 0020](plans/0020-split.md) |
| **Runs, tests and debugging by role** | `reasonr test`, `reasonr dev`, the `memory,api,web` drivers, `reasonr.yaml`, the platform image, `reasonr-ui` | The commands of the example READMEs work by role | RFC §33; [plan 0008](plans/0008-devtools.md) |
| **Modularity** | Bounded contexts (namespaces, visibility), apps and primitives, extensions by project structure, modules: `requires`, a cache, `reasonr.lock`, `reasonr mod`; the first module is authorization through Keycloak ([reasonr-auth](https://github.com/tycheg/reasonr-auth)) | The taxi is split into bounded contexts, the customer is linked to the `Auth` user; tests on `memory`, `api`, `web`; `reasonr dev` | RFC §23; [plan 0009](plans/0009-modules.md) |
| **Feature flags** | `feature tips "YYYY-MM-DD"`, a flag is a system `bool` in code and layout, nesting is an error, the `feature` line in tests; rollout actor → role in a tenant → tenant → system without a restart (`reasonrd feature`), a log; `reasonr feature list\|remove`; LSP | The taxi: the `tips` flag on `memory`, `api`, `web`; rollout in `reasonrd dev`; after `reasonr feature remove` `check` and `test` pass | RFC §23.4; [plan 0010](plans/0010-feature-flags.md) |
| **Customer customization** | Tenant extensions: `extend`, `on`, `rule`, `extend screen`, a program per tenant, the base tests on each tenant. The isolation modes "a schema per tenant" and "a database per tenant" were not done — dropped 2026-11-12 | The acme tenant passes the base tests (except the excluded ones) and its own | RFC §28, §30–31, §23 |
| **Pilot** | Fareline, a taxi dispatch service, rewritten in ReasonR: the model, the integrations (maps, Stripe, the PBX, the dispatch robot), the UI and the platform; a showcase of the language and the engine; sign-in through Keycloak (people by phone and on Keycloak's pages, the integrations' service accounts, AI agents over MCP); manual test runs | Every acceptance test of the base model and of a tenant on `memory`, `api` and `web`; the platform on PostgreSQL; release 0.7.3 (2026-12-09) | The pilot roadmap (`pilot-platform/docs/roadmap.md`) |
| **Project template** | `reasonr new`: the model (a bounded context with an external system, its fake, tests, a demo, an app, the agent's tools), the integration service, the interface's catalog and the platform (the engine's manifest, the configurations, the image), each with its Makefile and CI; one repository, or four with `--split` | Both layouts pass every part's checks; released with 0.7.4 (2026-12-12) | [A project](https://github.com/tycheg/reasonr-docs/blob/main/01-getting-started/project.md#start-a-project) |

---

## 2. Next

The order is the priority. The former RFC stages 7–10: 7 is done (customization, §1), 8–10 went into items 17, 13 and 25. On 2026-12-09 the documentation came in after the pilot (item 14) and the debugging tools moved after the modules. On 2026-12-12 the release automation and delivery came in after the documentation (items 15–16), the software factory moved after the desktop app (item 24) and adoption came back from the pilot roadmap (item 18); the items were renumbered and the references followed.

1. **Modularity** — *done* (§1, RFC §23, [plan 0009](plans/0009-modules.md)). Bounded contexts, apps (web, mobile, desktop), reusable modules: business modules in ReasonR, engine adapters in Go, UI modules for different languages and platforms, integration modules.
2. **Feature flags** — *done* (§1, RFC §23.4, [plan 0010](plans/0010-feature-flags.md)). Unfinished code is committed to main, but while the flag is off, users do not see it and it does not block releases.
3. **Bounded contexts, anti-corruption layer and aggregates** — *B1–B5 done, B6 partly*, [plan 0011](plans/0011-contexts-acl-aggregates.md). An entity identifier works only inside its own bounded context; bounded contexts are linked only through an ACL that translates one model into another; aggregates are the consistency boundary, and public commands and queries belong to an aggregate; there are no systems — only bounded contexts. The goal is to move a bounded context into a separate service without rewriting.
4. **External API governance** — *done* (RFC §31.3.1, [plan 0012](plans/0012-api-governance.md)). A stable public API contract while the model changes, with almost no code: the contract in the repository, a check in `reasonr check`, `was` and deprecation instead of adapters.
5. **MCP server** — *done* (RFC §31.3.2, [plan 0013](https://github.com/tycheg/reasonr-engine/blob/main/docs/plans/0013-mcp.md)). An interface for agents in addition to the web (later mobile, desktop) for people and OpenAPI for integrations.
6. **Test impact analysis to shorten test runs** — *done* (RFC §27.4, [plan 0014](plans/0014-impact-analysis.md)). Only the tests the current changes (a commit) affect run; main runs the full set. This also covers checking that a change behind feature flags does not change old tests.
7. **Performance tests at 10 million lines of code** — *partly*, [plan 0015](plans/0015-scale-10m.md): the generator, the measurements and the quadratic spots are done, every budget except the recheck after an edit is met; incremental checking (S3) awaits a decision.
8. **Generating test data for demos** — *done* (RFC §27.5, [plan 0016](https://github.com/tycheg/reasonr-engine/blob/main/docs/plans/0016-demo-data.md); without fakes for demo tenants and a choice in reasonrd dev). This also covers test time: the current time with the scenario offset (`time offset`), in a request header.
9. **Performance tests in ReasonR** — *partly*, [plan 0017](https://github.com/tycheg/reasonr-engine/blob/main/docs/plans/0017-load-tests.md).
10. **Test run workers:** a pull model instead of push — *done*, [plan 0018](https://github.com/tycheg/reasonr-engine/blob/main/docs/plans/0018-test-workers.md).
11. **Splitting the repository** — [plan 0020](plans/0020-split.md); before its phase C — small contracts between the repositories and their structure, [plan 0021](plans/0021-contracts.md); adapters as plugins of a contract module and distributions built from a manifest, [plan 0022](plans/0022-plugins.md).
12. **Authentication module** — *the first one is done*: authorization through Keycloak ([reasonr-auth](https://github.com/tycheg/reasonr-auth), RFC §23).
13. **Pilot** — *done* (release 0.7.3, 2026-12-09), the pilot roadmap (`pilot-platform/docs/roadmap.md`): rewriting a real application in ReasonR by product engineers and an agent. After it come the documentation, the release automation, delivery and the mobile apps (items 14–17).
14. **Documentation** — [plan 0037](plans/0037-documentation.md), *in progress: W0–W6 done 2026-12-10; published 2026-12-11, `reasonr-docs` public and `reasonr-docs-ru` private*. Every feature of the language and the engine, the specification, and why each decision was made, in English and in Russian; every standard module (authentication, MongoDB, PostgreSQL, Kafka, the web and the rest); the pilot's own documentation in English: the domain in brief, the language's features in depth. Then the guide for product engineers (analysts and product managers learning to program): from the simple to the complex on one example, every limit with its reason; the way of working (who does what, asking for a primitive, an integration or a platform change); the documentation for agents, embedded in the compiler (`reasonr docs`) — [plan 0039](plans/0039-guide-process-agents.md), *done 2026-12-10 but for the trial with analysts and the first measured run of the agents*. After the author's review: the tools over MCP for product engineers without a terminal, agent descriptions as `@mcp` annotations, `@personal` renamed `@sensitive` (the `pii` commands too) — [plan 0040](plans/0040-tools-mcp-annotations.md), *done 2026-12-11, released with 0.7.4*. Then the optional search conditions, `field == value?` instead of `.filter` — [plan 0041](plans/0041-optional-conditions.md), *done 2026-12-12, released with 0.7.4*; and `reasonr new`, a project from the template (§1).
15. **Automating the framework's release** — [plan 0043](plans/0043-release-automation.md), *draft 2026-12-12*. One command and one approval for a release of every repository: a manifest of the repositories, their order and every pin; the tags in dependency order, waiting for the Go proxy and npm instead of working around them; the forbidden words of the public repositories checked before a push; resuming after a failure; the documentation and the template verified from a clean machine.
16. **Delivery** — [plan 0042](plans/0042-delivery.md), *draft 2026-12-12*. Environments declared in the platform's repository and applied by GitOps; one artifact promoted from staging to production; the test matrix over the drivers, the configurations production uses and the tenants' extensions; the dependencies' life cycle (PostgreSQL, MongoDB, S3, ClickHouse, Kafka, Keycloak, Vault); the framework updated by a bot moving the pins; backups restored by a monthly drill, with the forget journal replayed. Before the software factory, whose preview environments reuse it.
17. **Mobile apps** — *after delivery.* A runtime and a catalog for mobile, `--driver mobile`. The criterion of the former stage 8: the same tests on an emulator.
18. **Adoption** — moved back from the pilot roadmap on 2026-12-12.
    1. Interactive training based on tests.
    2. Testing the knowledge of processes.
    3. Documentation based on tests, recording videos.
    4. A help bot on the functionality.
19. **Analytics: a Wide Event Table.**
20. **Localization.**
21. **UI themes.**
22. **A local model to protect sensitive data** sent to external APIs.
23. **A desktop app.**
24. **Software factory** — [plan 0038](plans/0038-software-factory.md), *after the desktop app (item 23)*. Agents build and change ReasonR applications from requirements to production; people state the requirements, review and accept.
    1. **Spec-driven development on [OpenSpec](https://github.com/Fission-AI/OpenSpec).** A requirement comes in as an OpenSpec change (`openspec/changes/<change>/`: the proposal, the spec deltas with their scenarios, the design, the tasks) against the living specs of the product (`openspec/specs/`); each scenario's WHEN/THEN becomes an acceptance test in ReasonR, a check traces every scenario to its test and every test to a scenario, and the change is archived into the specs when it is released.
    2. **The migration factory:** moving a legacy system to ReasonR end to end, as the pilot did by hand (the `reasonr-rewrite` skill). The code: the legacy system's features inventoried, then the model, the integrations and the interface written by agents. The check that everything matches: the legacy system's behavior recorded as acceptance tests and run against both systems, the inventory covered feature by feature. The data: the legacy store mapped into the engine's canonical import format, rehearsed on a copy, reconciled by counts and sums, then a cut-over with a delta sync and a way back.
25. **Compiling to Go:** code generation, a plugin or linking. The criterion of the former stage 10: units of work match the interpreter on every test.
26. **A module distribution ecosystem:** business, UI, integrations, the engine.
27. **Modules.**
    1. Business: authentication.
    2. Web UI: MUI, Ant, [theya-design-system](https://github.com/msstewie-afk/theya-design-system).
    3. Backend: PostgreSQL, MongoDB, ClickHouse, Elasticsearch, OpenSearch, Cassandra, ScyllaDB, Kafka, HTTP, gRPC, WebSocket; ultrafast — ScyllaDB, ClickHouse.
    4. Tools — the tools of item 28.
    5. Mobile.
28. **Debugging tools.**
    1. The program execution flow: why did this happen?
       1. A command is found from the list of events.
       2. The sequence of command shifts is stored with the log; the log and the shifts are in S3.
       3. The code version is stored in S3.
       4. A command is loaded from S3 or from the current log.
       5. From the events, the command parameters and the code the flow is determined approximately: fast but not exact.
       6. From a snapshot and the journal the flow is determined exactly: slow but exact.
    2. Editing an entity.
    3. Custom queries.
    4. Sending commands and queries.
    5. Monitoring, alerting, observability, metrics of different kinds: infrastructure, business, UI/UX.
    6. Logging: incoming requests (commands are already logged), errors, minimal service status information for diagnostics, integrations.
    7. Running tests in VS Code.
    8. An LSP for agents.
    9. A full debugger?
29. **A bounded context's own unit of work and store:** a bounded context separated from the rest of the system's bounded contexts — only asynchronous calls, answering commands and reactions to events (RFC §23).
30. **Finishing bounded context extraction** ([plan 0011](plans/0011-contexts-acl-aggregates.md), B6 and deviations 7–11).
    1. Separate stores of bounded contexts and delivering ACL reactions through the bus (Kafka) instead of the shared main store and the outbox effect stream (together with item 29).
    2. Running the acceptance tests on split processes: the runner waits for reactions to cross the boundary after each step.
    3. Translation to external systems through `acl` (from the API governance design): today external systems are declared `external` in a bounded context.
    4. A user of another bounded context as an actor by a unique field (`actor Auth.User as Customer by account`), when the mapping is not 1:1.
    5. A deadlock when two processes start at once on an empty PostgreSQL database (creating the system tables).
31. **Automating moving a bounded context from one process to another.** Today a bounded context is moved by hand: `contexts:` in the processes' `engine.yaml` is changed and they are restarted, while `reasonr extract` only shows what changes. A command is needed that moves a bounded context without downtime or losses: it stops accepting its commands in the old process, waits until the started units of work and ACL reactions run, hands the effect stream cursor and the routing over to the new process, moves the bounded context's data with separate stores; with a rollback if the new process does not come up.
32. **Incremental model checking** ([plan 0015](plans/0015-scale-10m.md), S3). A repeated `reasonr check` after editing one file at 10 million lines takes 19.9 s against a 3 s budget; the LSP budgets depend on it too (diagnostics after an edit ≤ 500 ms). A cache of check results by bounded context: the hash of the files and the hash of the bounded context interface (public commands and queries, events, types and identifiers); an edit that does not change the interface rechecks only the bodies of its own bounded context, an interface change also rechecks the bounded contexts, tests and apps that see it; the cross-context analyzers (PII, the call graph) work from stored summaries. It needs a rework of sema: checking the bodies of some files against the declarations of the whole model and results by file that can be cached.
33. **Finishing the engine at scale** ([plan 0015](https://github.com/tycheg/reasonr-engine/blob/main/docs/plans/0015-scale-10m.md), S4).
    1. Starting the engine from a built program without compiling: a `reasonr build -o` artifact with the bytecode, the schema and the UI program, reading it (today bytecode is only written — for the hash), `reasonrd --program file`; the budget is a start ≤ 10 s on a 10-million-line model (today `reasonrd --model` compiles it in about 45 s).
    2. A direct engine measurement at 10 million lines (`engine/internal/scale`) apart from the compiler measurement: today loading the program, memory and the test run for 10m are estimates from 1m.
    3. Memory with many tenants: the interpreter is one per model and shared by tenants, but it is not checked whether the stores hold a copy of the schema per tenant; a measurement on hundreds of tenants and removing the copies.
34. **Finishing the performance tests** ([plan 0017](https://github.com/tycheg/reasonr-engine/blob/main/docs/plans/0017-load-tests.md), L3–L4).
    1. The kinds `stress` (steps until failure, the report says what broke first), `spike` (a jump and a drop), `soak` (the `then` checks in every 10-minute window), `scalability` (capacity on several `--config` or `--replicas`).
    2. In `stats` — `lag.projections`, `lag.timers`, `lag.requests` and `cpu`, `memory`, `dbWait` from Prometheus metrics; `recovery` — how soon latencies returned to normal after the load dropped.
    3. The delivery latency to the integration service and to Kafka — the removed `TestLoad` checked it.
    4. Fake delays in `engine.yaml`: `integrations: { Matching: { type: fake, delay: 50ms..200ms } }`.
    5. Distributed load — generators on workers ([plan 0018](https://github.com/tycheg/reasonr-engine/blob/main/docs/plans/0018-test-workers.md)).
    6. Microbenchmarks `reasonrd test --bench`: the `when` step of each acceptance test in memory, ns/op and allocs/op, a comparison with `--baseline`.
    7. A CI example: smoke on each change, load nightly with a base report.
    8. For the author's decision: multiplying a duration by a fraction, to write `stats.p95 <= baseline.p95 * 1.1` instead of `stats.p95 * 10 <= baseline.p95 * 11`.
35. **Feature flags of the framework:** flags in the compiler, the engine, the engine implementations and the adapters, set at build time or at run time, so that a breaking change in one repository does not stop parallel work in the others; with API diff checks of the public packages. After phase C of [plan 0020](plans/0020-split.md); the contracts they guard are in [plan 0021](plans/0021-contracts.md).
36. **Binary plugins (`.so`)** — [plan 0024](plans/0024-binary-plugins.md), done: a kind or an adapter built with `reasonr-build --host` for one `reasonrd` binary is loaded at start (`plugins: [./reasonr-oracle.so]` in `engine.yaml`, `--plugin`) without rebuilding the binary; calls stay in-process. The binary and its plugins share one Go version and one version of every shared module (Linux and macOS, cgo); the loader compares their build information first and names each difference. The official builds of `reasonrd` (GitHub releases of `reasonr-dist`, the image `ghcr.io/tycheg/reasonrd`) load plugins. A plugin is still linked by a manifest on Windows (plan 0022). Out-of-process plugins and WebAssembly are not planned.
37. **The syntax refactoring** — [plan 0025](plans/0025-syntax.md), *in progress*: calls and annotations instead of words, search chains, layout nodes as calls, `&&`/`||`/`!`; the old syntax rejected, `reasonr fmt --migrate`. Before the pilot.
38. **Reading before and around a command** — [plan 0026](plans/0026-reading.md), *in progress*: external queries, `prepare` in the admission phase, ACL queries, search without the one-index rule, optional filters, text search, totals, semantic annotations with physical plans in the configuration.
39. **Streams** — [plan 0027](plans/0027-streams.md), *in progress*: live queries over the engine's change feed and gateways, notifications to a role, fan-out.
40. **History, time zones, files** — [plan 0028](plans/0028-history-time-files.md), *in progress*.
41. **Access** — [plan 0029](plans/0029-access.md), *in progress*: scopes and configurable roles.
42. **Extensibility** — [plan 0030](plans/0030-extensibility.md), *in progress*: native modules (H3, geometry) and traits.
43. **State machines** — [plan 0031](plans/0031-state-machines.md), *in progress*.
44. **Counters in the unit of work** — [plan 0032](plans/0032-counters.md), *in progress*: commutative events and blind writes.
45. **The platform UI** — [plan 0033](https://github.com/tycheg/reasonr-web/blob/main/docs/plans/0033-platform-ui.md) in `reasonr-web`, *in progress*: a theme, mobile-first apps, languages, maps, the new primitives.
46. **The coverage of code** — `reasonrd test --coverage branches`: every branch of the model's code went through (each arm of `if` and `match`, each loop entered and skipped, each `&&`/`||` short-circuit), counted by the VM on the memory driver and listed by file and line, as the other reports of `--coverage` (`ui`, `transitions`, `model`) list theirs.
47. **Manual test runs** — [plan 0036](https://github.com/tycheg/reasonr-engine/blob/main/docs/plans/0036-manual-tests.md) in `reasonr-engine`, after plan 0035. The `manual` driver: a person clicks a test through the real UI to check the experience. It works as follows:
    - a checklist tab lists the run's tests, chosen by hand or by `--affected`;
    - the steps of the chosen test are shown with hints: who acts, where, with which values;
    - the app opens in another tab as the step's actor;
    - each step is ticked live as the engine sees its command done, and the `then` checks run by themselves.
48. **Native modules leave the framework.** `reasonr-geo` and `reasonr-h3` move to the pilot. The standard `reasonrd` no longer links them, and the RFC and the native-module skill get an example of their own.
