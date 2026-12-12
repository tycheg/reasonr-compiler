# Plan: the software factory — from a requirement to production by agents

| | |
|---|---|
| **Basis** | [Roadmap](../roadmap.md), item 24, after the desktop app (item 23); moved there on 2026-12-12, after the release automation and delivery (items 15–16, plans [0043](0043-release-automation.md) and [0042](0042-delivery.md)). The author's request of 2026-12-09: a plan for building a software factory. Its scope below is a proposal: the decisions of §6 are the author's |
| **Status** | Draft 2026-12-09; on 2026-12-12 moved after the desktop app, with spec-driven development on OpenSpec (§4) and the migration factory (§5) added; the project template is done (`reasonr new`) |

---

## 1. The idea

The pilot showed that product engineers and an agent can write a real system in ReasonR (roadmap item 13). A **software factory** makes that a line rather than craft:
- a requirement goes in, and a released change comes out;
- agents do the work at each station;
- people state what they want, approve the tests and accept the result.

It serves three kinds of order:
1. **A change to an existing application:** a feature, a fix, a customer's extension.
2. **A new application from a description:** its four parts (model, integrations, UI, platform), its environments and its first release.
3. **A legacy system moved to ReasonR** (the migration factory, §5): its code, the check that everything matches, its data.

ReasonR fits this better than a general-purpose language, because most of what a factory needs already exists:

| A factory needs | ReasonR has |
|---|---|
| A specification people read and machines check | Acceptance tests in the language (RFC §27), run on `memory`, `api`, `web` and `mcp` |
| Small, checkable changes | One model; `reasonr check`; impact analysis (`--affected`); coverage of the UI, the transitions and the model |
| Unfinished work that does not block releases | Feature flags, rolled out by tenant |
| A stable contract while the model changes | The API contract (`reasonr api`) |
| Safe data | Personal data checks (`reasonr sensitive`), migrations from the model |
| A person's acceptance | The manual driver: the tester clicks the test through the real UI |
| Agents that know the craft | The skills (`reasonr-skills`, `reasonr-ux-skills`), the documentation (item 14), MCP and the LSP |

What is missing is the line itself: the stations joined, the environments per change, the gates, the measurements and a place to see it all.

## 2. The line

| # | Station | Who | What comes out | Check |
|---|---|---|---|---|
| 1 | **Intake** | Customer or product engineer; an agent asks the questions | The requirement, with its open questions answered | The requirement names its actors, apps and the outcome |
| 2 | **Tests first** | Agent | Acceptance tests and demo data for the requirement, failing | They compile; they fail for the right reason |
| G1 | *Gate: the tests are the contract* | Product engineer | Approved tests | — |
| 3 | **The change** | Agent | The model, the screens and the integrations behind a feature flag | `reasonr check`; the tests on every driver; the affected tests; coverage; `reasonr sensitive`; the API contract |
| 4 | **Review** | A reviewing agent; a person for risky changes | Findings fixed | The review's findings closed |
| 5 | **A preview environment** | The factory | A URL per change: the engine with a demo tenant, sign-in and the manual driver | The environment is up, and its tests pass |
| G2 | *Gate: acceptance* | Product engineer or customer | Accepted, with the manual run's notes | The manual run of the affected tests |
| 6 | **Release** | The factory | Merged, released, the flag rolled out by tenant | The release's checks; the rollout's health |
| 7 | **Learning** | Agent | A defect found later becomes a test; the skills and the docs are corrected | — |

The gates are where people spend their time: reading tests and trying the result, not reading code.

## 3. What is built

- **The orchestrator:** it moves an order from station to station, starts the agents with the right skills and context, and retries or escalates a station that fails.
- **Preview environments:** per change, in Kubernetes with minimal rights (as the test workers of plan 0018). Each has a namespace, `reasonrd` with a demo tenant, an ephemeral Keycloak realm and a link to the manual driver. They come from delivery (plan 0042), which is done first.
- **The factory's own application,** written in ReasonR: orders, stations, gates, agents' runs and their costs, measurements, the people who approve. It is the factory's dashboard and the first thing the factory maintains itself.
- **A project template** for the second kind of order: *done*, `reasonr new` makes the four parts in one repository or four, each with its CI. Left for the factory: the environments and the release process (plan 0042), sign-in through the authentication module.
- **The measurements**, the pilot's metrics continued: the time from a requirement to production; the share of the work done by agents; the people's time at the gates; defects after release; the cost per order.

## 4. Spec-driven development on OpenSpec

Station 1's requirement and station 2's tests are joined by a specification people keep, in [OpenSpec](https://github.com/Fission-AI/OpenSpec)'s form, in the model's repository:

```text
openspec/
  specs/<capability>/spec.md      the living specification: requirements, each with its scenarios
  changes/<change>/
    proposal.md                   why and what
    specs/<capability>/spec.md    the deltas: ADDED, MODIFIED, REMOVED requirements with their scenarios
    design.md                     how, when it is not obvious
    tasks.md                      the checklist the agent works through
  changes/archive/                the changes released
```

- **Intake writes a change.** The agent turns the request into a proposal and spec deltas (OpenSpec's propose step) and asks its questions there; the person approves the change, not a chat.
- **A scenario is a test.** Each scenario's WHEN/THEN becomes an acceptance test in ReasonR with the scenario's name; G1 approves both together.
- **Traced both ways.** A check fails when a scenario of an open change or of the specs has no test, or a test names no scenario; `reasonr impact` names the scenarios a change of the model touches.
- **Archived on release.** When the change is released, its deltas are merged into `openspec/specs/` (OpenSpec's archive step), so the specs describe what is in production and the tests prove it.

The specification says what the system does in people's words; the tests in ReasonR are its executable form, and the model is checked against them. OpenSpec brings the change's life cycle and the agents' commands; ReasonR brings checking that the result matches.

## 5. The migration factory

A legacy system moved to ReasonR end to end, as the pilot moved a taxi company's dispatch system by hand (the `reasonr-rewrite` skill). Three lines run side by side:

| Line | Stations | What proves it |
|---|---|---|
| **The code** | an inventory of the legacy system's features (its screens, its API, its jobs, its reports); a bounded context per area; the model, the integrations and the interface written by agents through the factory's line, a feature at a time behind a flag | every inventoried feature has its ReasonR feature, or a decision not to move it |
| **The match** | the legacy system's behavior recorded: its API traffic and its screens replayed as acceptance scenarios; the same scenarios run against the legacy system and against ReasonR; the differences listed and each one decided (a defect of the legacy system kept or fixed, a defect of the port) | every recorded scenario gives the same result, or its difference is decided |
| **The data** | the legacy schema mapped into the engine's canonical import format (RFC §32, `reasonrd import` of plan 0042); a rehearsal on a copy of production; reconciliation by counts, sums and samples per entity; a cut-over with a delta sync from the legacy store until the switch, and a way back | the rehearsal's reconciliation is clean twice in a row; the cut-over's runbook timed |

The inventory and the reconciliation are the migration factory's own application in ReasonR, as the factory's is (§3).

## 6. Order of building

The line is built on the pilot first, by hand, and automated station by station. Each automation must be at least as good as the hand-run station on the same orders.

## 7. Risks

- **Tests written to pass.** The tests are approved before the change exists (G1), and coverage shows what they miss.
- **Agents' changes too large to review.** A change is one requirement behind one flag, and the impact analysis bounds what it touches.
- **Cost.** Every agent run is measured per order, with a budget per station.
- **The factory works only for ReasonR projects.** That is intended: the language is what makes each station checkable.

## 8. Decisions to make

| # | Question | Recommendation | Alternative |
|---|---|---|---|
| F1 | Where requirements come in | **GitHub Issues of the project**, a label starts the line | The factory's own application from day one |
| F2 | Where agents run | **CI (GitHub Actions with Claude Code) first,** then the factory's own runner in Kubernetes for scale | Own runner from the start |
| F3 | Mandatory gates | **G1 (tests) and G2 (acceptance) always;** a person's review only by risk: personal data, money, access, the API contract | A person's review of every change |
| F4 | Whom the factory serves | **Our own projects first** (the pilot, then a new one); a product for others later | A product from the start |
| F5 | The factory's application | **Written in ReasonR,** made by the factory once the line works | A general-purpose dashboard |
| F6 | Models | **The latest Claude models,** the most capable for the change and the review, a faster one for intake questions | One model everywhere |
| F7 | The specification's form | **OpenSpec in the model's repository** (§4), a scenario per acceptance test | Issues and tests only |
| F8 | The migration factory's match | **Recorded behavior replayed against both systems** (§5) | The inventory's checklist alone |

## 9. Stages

| Stage | Result | Done when |
|---|---|---|
| **F0. The line by hand** | Ten requirements of the pilot go through the stations, with an agent at each and the gates kept | The baseline of §3's measurements |
| **F1. Tests first, automated** | A label on an issue starts station 2; the agent opens a pull request with the tests | G1 approves the tests of five requirements without rewriting them by hand |
| **F2. The change and the review, automated** | After G1 the agent makes the change and the reviewer reviews it; the checks of station 3 are in CI | Five requirements reach G2 with no person writing code |
| **F3. Preview environments** | A URL per pull request with the demo tenant, sign-in and the manual driver | G2 is done in the preview environment |
| **F4. The factory's application** | Orders, stations, gates and measurements in a ReasonR application | The measurements of F1–F3 come from it |
| **F5. A new application** | The project template; the line for a new project | A new small application in another domain goes from its description to production through the factory |
| **F6. Many projects** | A queue, budgets, priorities and the factory's own release | Two projects run through the factory at once |
| **F7. Specifications** | OpenSpec changes at intake, the scenarios traced to the tests, the archive on release | Ten requirements go through as OpenSpec changes, every scenario with its test |
| **F8. The migration factory** | The inventory, the recorded behavior replayed against both systems, the data's import with its reconciliation and cut-over | A legacy system's bounded context moves with its data, its scenarios matching |

The documentation (item 14) comes first, because the agents at every station read it; delivery (item 16, plan 0042) gives the preview environments and the releases. F0 can start once both are in place.
