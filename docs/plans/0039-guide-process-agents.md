# Plan: the guide for product engineers, the way of working, and the documentation for agents

| | |
|---|---|
| **Basis** | [Roadmap](../roadmap.md), item 14, after [plan 0037](0037-documentation.md). The author's request of 2026-12-10: analysts and product managers become product engineers; the documentation of plan 0037 suits programmers, but for them it is "a nightmare". They need a simple guide built on examples, from the simple to the complex, that explains every feature of the language with its limits and their reasons; and the way of working: who answers for what, the order of steps, what happens when the platform, an integration or a new interface element is needed. The author also asked whether agents need documentation of their own |
| **Status** | Approved 2026-12-10: the decisions of §8 as recommended, but G6 (no playground); [progress](0039-guide-process-agents-progress.md) |
| **Repositories** | `reasonr-docs`, `reasonr-docs-ru` (plan 0037); the compiler for `reasonr docs` (§7) |

---

## 1. The reader

In 2027 many analysts and product managers retrain as **product engineers**: the authors of a whole feature, its model, its screens and its tests, beside programmers. The reader of this guide:
- **knows** the domain, requirements, user stories, acceptance criteria, status models, BPMN, ER diagrams, often SQL;
- **does not know** programming: types, functions, transactions, concurrency;
- **works with an agent** most of the time: states what is wanted, reads the tests and the model the agent writes, accepts the result, and changes small things by hand.

So the guide teaches **reading before writing**, and every limit of the language is explained in the reader's own terms. The documentation of plan 0037 stays as it is: the reference for programmers and the place the guide sends a reader for depth.

## 2. Three documentations, one set of facts

| Documentation | Reader | Shape | Where its facts come from |
|---|---|---|---|
| **The engineering documentation** (plan 0037, done) | Programmers: engine, UI and integration developers | A page per feature; normative; the specification | Itself |
| **The guide** (this plan, §3–§5) | Product engineers | By task, from the simple to the complex, one example that grows | Explains and links the engineering pages; adds no rules of its own |
| **The documentation for agents** (§7) | Agents | Compact, imperative, matched to the release, generated | Assembled from the two above and the skills |

A rule lives in one place. The guide explains it and links it, and the pack for agents is built from both, so three texts cannot drift apart.

## 3. A lesson

Each lesson answers one task and has the same seven parts:

1. **The task**, in business words: a user story of the running example.
2. **The tool**: the construct that does it, in the smallest code that works.
3. **Read it**: the code line by line in plain words.
4. **The limit and why**: what the construct does not allow, and the reason in two or three sentences, with an analogy from the reader's work; a link to its decision ([part 7](https://github.com/tycheg/reasonr-docs/blob/main/07-why/README.md)).
5. **Check it**: the acceptance test of the task.
6. **When it goes wrong**: the compiler's message the reader will meet, and what it means.
7. **Try it**: an exercise with a test that passes once it is done; the answers are in an appendix.

**The running example is a clinic** (decision G2): patients, doctors and their schedules, appointments, the reception, reminders, payments, lab results, several clinics of a chain. It covers every feature without force:

| The clinic needs | The feature |
|---|---|
| A patient's card, a doctor's schedule | aggregates, fields, values, enumerations |
| Book, confirm, cancel an appointment | commands, events, errors, state machines |
| No two patients in one slot | the boundary of an aggregate, inner entities |
| A reminder a day before, a no-show after the hour | timers, machine timeouts |
| The doctor fell ill: tell every patient of the day | fan-out |
| The reception's board of the day | projections, queries, pages |
| A phone used once, the patient's diagnosis private, "forget me" | uniqueness, personal data, `forget` |
| Doctors see their own patients, a branch its own | roles, actors, scopes, configurable roles |
| SMS, card payments, an insurer's check | external systems, fakes, external queries |
| A chain where one clinic wants a deposit | tenants, extensions, rules |
| Online prepayment, tried in one clinic first | feature flags |
| The patient's app, the reception, the administrator | apps, screens, primitives, texts |
| Billing apart from the clinic | bounded contexts, the ACL |
| Clinics in several cities | time zones |

The example grows from lesson to lesson. Its final state is a project in the documentation (`examples/clinic`) that CI builds and tests, and every sample of a lesson is checked as plan 0037 checks samples.

## 4. The contents

Each row is a lesson: the task, the tool, its limit and the reason in brief.

### Part 0. Before you start

| # | Lesson | What it gives |
|---|---|---|
| 0.1 | Who a product engineer is | The roles around a feature (§5), what is yours and what is not |
| 0.2 | What ReasonR is | The model describes the business only; storage, transactions and delivery are the engine's. So there is no SQL, no files and no HTTP in a model: the model stays small and checkable, and the engine changes without touching the business |
| 0.3 | Install and the loop | `reasonr check`, `reasonr test`, `reasonr dev`; the model in the browser in five minutes |
| 0.4 | How to read a model | A file, indentation, names: capitalized is public, lowercase is private |
| 0.5 | Working with an agent | State the requirement; get the tests first; read them; accept the result |

### Part 1. One thing and its life

| # | Task | Tool | The limit and why |
|---|---|---|---|
| 1.1 | Keep a patient's card | `aggregate`, `id`, fields, types | There is no `null`: a field that may be empty is `T?`, and the compiler makes you handle `none`. The commonest bug of ordinary code cannot happen |
| 1.2 | Store a price | `decimal`, `int` | Money is never `float` (a warning): a float cannot hold 0.1 exactly |
| 1.3 | Change the card | a **command** with an **event** | A field changes only in an event, and an event only assigns. The command decides, the event records the fact: a document and its accounting entry. The history can be replayed and audited, and other systems get facts, not guesses |
| 1.4 | See what a command sees | the snapshot, `after` | Inside a command the fields stay as they were at its start, even after an event; the changes apply when the command ends, all at once. A condition always reads "before", so the code reads top to bottom without surprises; `after` shows the result |
| 1.5 | Refuse a wrong request | `error`, `hasErrors`, `return` | An error does not stop the command, so the user gets every problem at once; any error cancels everything. There are no half-done operations |
| 1.6 | Register a new patient | the first command on a new id, `@create` | There is no "insert": a record exists once something happened to it, so existence is its history |
| 1.7 | Show the card | a **query** returning a value | A query returns a value, never the record: screens and partners depend on the query, so the record's fields can change freely |
| 1.8 | Prove it works | `test`: `given`, `when`, `then` | A test calls only what a user can call. So it is an executable acceptance criterion, and the same test runs in memory, through the API and through the screens. Errors are compared exactly, since an unexpected error is a bug |
| 1.9 | Give it a screen | `@auto app`, then `Card`, `Form`, `Table` | — |

### Part 2. Many things

| # | Task | Tool | The limit and why |
|---|---|---|---|
| 2.1 | Link an appointment to a doctor | identifier types: `Doctor.Id` | A patient's id cannot be passed where a doctor's is expected: ids are typed |
| 2.2 | Reach another record in a command | `[doctorId]`, `?.` | **Only by identifier**, and only to call its commands or check that it exists; a command cannot search, nor read another record's fields. So a command touches a few known records: it is fast, takes no locks and can be retried safely. What it must know of others comes as arguments or from `prepare` |
| 2.3 | Change two records at once | a call of another record's command | Both change or neither: one unit of work |
| 2.4 | Read before acting | `prepare` | What `prepare` read is a snapshot, not a lock: a rule that must always hold belongs to the record that owns the data |
| 2.5 | Where a rule lives | the aggregate's boundary, inner entities | "No two patients in one slot" is checked by the doctor's schedule, which owns the slots: only the owner of the data can keep a rule about it when two receptionists book at once |
| 2.6 | Find and list | queries: `.where`, `.filter`, `.sort`, `.page`, `.select` | Lists come by pages or with `limit` ≤ 100: no screen and no partner can pull a million rows. A search no index covers is a warning: it would scan |
| 2.7 | One phone, one patient | `@unique` on an index | The engine keeps uniqueness: "check, then insert" loses to two clicks at once |
| 2.8 | An address, a specialty | `value`, `enum`, `check` | A value is checked when it is made, so it is always valid |
| 2.9 | Compute the price | `rule` | A rule is pure: it reads its arguments and computes, so it can be tested alone and replaced for one client (7.3) |

### Part 3. Time and processes

| # | Task | Tool | The limit and why |
|---|---|---|---|
| 3.1 | Remind a day before | `schedule`, `cancel` | No background jobs: a timer belongs to its record, is saved with it, and its effects apply once |
| 3.2 | The life of an appointment | `machine`, `@when`, `timeout`, `on enter` | A transition the machine does not allow is an error: the status diagram is the code, and a forbidden status cannot appear |
| 3.3 | Pay, then confirm | splitting a command around a request; a timeout timer | A command cannot wait for another system: it would hang on someone else's slowness. It sends the request and ends, and the answer is a command of its own |
| 3.4 | Clinics in several cities | `zone`, `dateIn`, `at` | Time is stored as an instant; local time is computed for a zone |
| 3.5 | Who changed what | an aggregate's history | The history is the events, so it cannot disagree with the data |
| 3.6 | The doctor fell ill | `fanout` | Each patient is a unit of work of its own: one failure does not stop the others |
| 3.7 | Visits today | counters | A counter adds without reading, so many receptionists never conflict |

### Part 4. People and access

| # | Task | Tool | The limit and why |
|---|---|---|---|
| 4.1 | Who may do what | `role`, `actor`, the access in parentheses, `me`, `self` | Access is part of the model and is checked before the command runs; the screens hide what a person may not do by themselves |
| 4.2 | A doctor sees their own patients | `scope` | A scope is a filter the engine adds to every search and every call, so no screen can forget it |
| 4.3 | Roles set by the administrator | `@configurable`, `std.Role`, `std.HasRoles` | Permissions are data; what a permission may be is still checked by the compiler |
| 4.4 | Medical data and "forget me" | `@personal`, `forget` | Personal data goes only to personal places, or the model does not compile. `forget` destroys the patient's key, so the data becomes unreadable everywhere, backups included: the law is met by construction |

### Part 5. The interface

| # | Task | Tool | The limit and why |
|---|---|---|---|
| 5.1 | An app per audience | `app` | — |
| 5.2 | A screen | primitives, binding by name | A screen says what is shown and where, never how it looks: no styles, no loops. The look is the UI developers', so the design can change without touching a screen |
| 5.3 | Words on the screen, in two languages | `@title`, `texts` | A missing text reads as the name in words, so a screen works before anyone writes its texts |
| 5.4 | The element you need does not exist | declaring a primitive: an order (§5) | Until it is built, the automatic interface stands in its place, so nobody waits |
| 5.5 | Test through the screens | `--driver web`, places | The same tests: a test does not know the screens, and the runner tries every place a step has |

### Part 6. The outside world

| # | Task | Tool | The limit and why |
|---|---|---|---|
| 6.1 | Tell the patient | `notification` | A notification is not stored: what must be kept is an event |
| 6.2 | Send an SMS, take a payment | `external`, a request, its answer as a command | A request leaves only after the decision is saved, so money is never taken for a booking that was then refused |
| 6.3 | Test without the real system | `fake` | The fake is also the order to the integration developers (§5) |
| 6.4 | Ask the insurer before booking | an external query in a query or `prepare` | Never in a command: a command does not wait |
| 6.5 | An API for partners | the API contract, versions, `@was` | Nothing is published until you publish it, and a released version keeps its names: the model changes daily, partners do not notice |
| 6.6 | AI agents of the users | MCP | The model is usable by agents with no code |

### Part 7. Growing the system

| # | Task | Tool | The limit and why |
|---|---|---|---|
| 7.1 | Billing apart from the clinic | bounded contexts, `acl` | The same word means different things in two departments; each context keeps its own model, and they meet only in an ACL. One changes without breaking the other, and can become a service of its own |
| 7.2 | The reception's board | `projection`, synchronous or asynchronous | A row is written whole by the one record that has all its data, so the order of writes does not matter |
| 7.3 | One clinic of the chain wants a deposit | tenants, `extension`: `extend`, `on`, `rule`, `exclude` | An extension only adds; the base tests run for every extension, and a test it breaks on purpose is excluded with a reason everyone sees in review |
| 7.4 | Ship before it is finished | `feature`, the rollout, `reasonr feature remove` | The old tests do not change: they keep checking the behavior with the flag off |
| 7.5 | Change a model in production | what migrates by itself, `@was`, manual migrations | An event's parameter cannot be removed: the history must stay readable |
| 7.6 | Reuse | traits, modules | — |

### Part 8. Quality

| # | Lesson | What it gives |
|---|---|---|
| 8.1 | Tests at every level | Drivers, coverage of the interface, the transitions and the model; `@invariant` |
| 8.2 | Two people at once | `meanwhile`: a race as a test |
| 8.3 | Demo data | `demo`, `faker` |
| 8.4 | Will it hold the load | load tests, briefly |
| 8.5 | Reading the compiler | The diagnostics, their fixes, `reasonr diag explain` |
| 8.6 | Acceptance by a person | The manual driver |

### Appendices

- **A. "I want to… → use…"**: every task of the guide and of the engineering documentation, with the tool and the lesson. It is also the recipes of the agents (§7).
- **B. From the analyst's artifacts:** user story → command and test; acceptance criteria → `then`; business rule → `check`, `rule`, `error`; status model → machine and timers; BPMN → commands, events, timers, external systems; ER diagram → aggregates, identifiers, values; report → query or projection; role matrix → access and scopes; integration specification → `external` and a fake; mock-up → screen; glossary → the names of a bounded context.
- **C. What the language does not have, and why:** `null`, inheritance, loops over all records, reading other records in a command, SQL, styles, waiting for an answer.
- **D. The glossary** for product engineers.
- **E. The answers** to the exercises.

## 5. How we work

A part of the guide of its own, for the product engineer and for whoever plans the work:

| # | Page | What it settles |
|---|---|---|
| 1 | **The roles** | The product engineer (model, screens from primitives, tests: the feature as a whole); the UI developer (primitives and their implementations); the integration developer (the services between the model and external systems); the platform engineer (the engine, its adapters and builds, environments, releases); the tester (acceptance through the manual driver); the customer (requirements, acceptance); the agent (the work at each step); the reviewer |
| 2 | **The four parts of a project** | Model, integrations, interface, platform: a repository each, as in the pilot; who changes what |
| 3 | **A feature from the requirement to production** | The requirement and its questions → the tests first → the tests approved → the model and screens behind a flag → `check`, tests, coverage → review → a preview → acceptance → release → rollout → the flag removed. For each step: who, what comes out, what checks it. The same line the software factory automates ([plan 0038](0038-software-factory.md)) |
| 4 | **A new interface element** | The product engineer declares the primitive (the order) and uses it; the automatic interface stands in; the UI developer implements it with its typed props and its test; the catalog page shows it |
| 5 | **An integration** | The product engineer declares the external system and its fake and writes the tests on the fake: the order; the integration developer implements the service against the generated OpenAPI; `reasonrd dev --integrations` joins them; the same tests accept it |
| 6 | **A platform change** | When the language cannot say it, a store is missing, or speed is short: a platform request with the model sketch or a failing test; what to do meanwhile (an external service, a fake, a simpler model); who decides; a language change goes through the specification |
| 7 | **A customer's special behavior** | An extension, not a fork |
| 8 | **Partners and the API** | Publishing, versions, deprecation |
| 9 | **Data in production** | Migrations: what is automatic, what is written, who runs them |
| 10 | **A bug** | Reproduced as a test first, then fixed |
| 11 | **Releases and environments** | Versions, the preview per change, the rollout of flags by tenant |

Pages 4–6 answer the open questions of RFC [§37.2](https://github.com/tycheg/reasonr-docs/blob/main/06-specification/rfc/37-decisions-and-open-questions.md#372-open) (ordering an integration, ordering from engine developers): once the author approves them, they move to §37.1 as decided.

## 6. Checked like the rest

- The guide is part 8 of `reasonr-docs` (decision G1), with its own entry page. `doccheck` checks it as every page: links, samples, exercises (`rr test`), the running example (`examples/clinic`, built and tested).
- A lesson links the engineering page of its feature, and each feature page of part 2 links its lesson back, so a reader goes deeper in one click and the check finds a feature without a lesson.
- The Russian follows as in plan 0037: a page per page, the glossary, the freshness marks.

## 7. The documentation for agents

**Do agents need documentation of their own? Yes, but not a third text written by hand.** An agent reads differently from a person:
- it needs the whole rule set of a task within its context, so the 44 000 words of the specification are too much at once and a tutorial's story too slow;
- it needs the rules exact and imperative ("never read another record's fields in a command; pass them as arguments or read them in `prepare`"), with the reason in one line, since the reason is what lets it handle the case nobody wrote down;
- it needs the version it runs against: a rule of the next release misleads it more than no rule;
- it learns most from the compiler's answers, so the diagnostics and their fixes are documentation too.

Most of it exists: the cheat sheet, `AGENTS.md`, the skills, `reasonr check --format json` with fixes, `reasonr diag explain`. What is missing:

| # | What | How |
|---|---|---|
| 1 | **The recipes** | Appendix A in machine form: a task, the construct, the smallest sample, the limits, the links. One source for the guide and for agents |
| 2 | **The pack for a release** | Generated per release: the loop, the cheat sheet, the recipes, "what the language does not have", the diagnostics with fixes; `llms.txt` (an index) and `llms-full.txt` (everything in one file) |
| 3 | **`reasonr docs [topic]`** | The compiler embeds the pack of its own version: offline, always matching the installed compiler, readable without access to the documentation repositories |
| 4 | **The skills point to the pack** | W7 of plan 0037: a skill keeps the craft (the order of work, the checks) and links the rules instead of repeating them |
| 5 | **Evaluations** | A set of tasks on the clinic with hidden acceptance tests; an agent with only the pack solves them; the pass rate is measured at each release. It tells whether the pack teaches, and the software factory (plan 0038) starts from it |

## 8. Decisions to make

| # | Question | Recommendation | Alternative |
|---|---|---|---|
| G1 | Where the guide lives | **Part 8 of `reasonr-docs` and `reasonr-docs-ru`, with its own entry page**: one checker, one release, one translation process, and links both ways | Repositories of its own (`reasonr-guide`, `-ru`): a separate entry, but the tools and the links duplicated |
| G2 | The running example | **A clinic**: everyone knows it, and it needs every feature (§3) | The taxi of the specification: one example everywhere, but complex from the first lesson and tied to the pilot |
| G3 | Which language is the source | **English, as for the rest**; the Russian follows at once, since the first readers are Russian-speaking | Russian first for the guide: faster for the first readers, but the freshness check runs the other way |
| G4 | The documentation for agents | **Generated from the guide and the engineering documentation, embedded in the compiler (`reasonr docs`)** | A third hand-written documentation: it would drift from the other two |
| G5 | Is the pack for agents public | **Yes, inside the open compiler**: it holds the cheat sheet and the recipes, which are about the open language; nothing of the private modules | Private until the documentation is public: then agents outside cannot use it |
| G6 | A playground in the browser | Later, with the public site (D1 of plan 0037): the compiler in WebAssembly, the lesson's exercise checked in the page | **Decided 2026-12-10: not needed**; the reader runs `reasonr` and `reasonrd` |
| G7 | Trying it on real readers | **Two or three analysts take parts 0–2 before the rest is written**; where they stop, the lessons change | Write everything, then try |

## 9. Stages

| Stage | Result | Done when |
|---|---|---|
| **R0. The skeleton** | Part 8 with its entry page and the lesson template; the clinic project started; the checks of §6 | An empty lesson in each part passes CI |
| **R1. The first steps** | Parts 0 and 1, and the way of working (§5) | A reader writes, tests and opens the patient card in the browser by the guide alone; every exercise has its passing test |
| **R2. The trial** | G7: two or three analysts through parts 0–1 | Their stops are listed and the lessons changed |
| **R3. Many things, time and people** | Parts 2–4 | Every lesson of the parts has its sample, test and exercise |
| **R4. The interface, the outside world, growth, quality** | Parts 5–8 | The clinic is complete in `examples/clinic` and its tests pass on `memory`, `api` and `web` |
| **R5. The appendices** | A–E | Every feature page of part 2 has its lesson, and appendix A covers every task of both documentations |
| **R6. For agents** | §7: the recipes, the pack, `reasonr docs`, the skills linked, the evaluations | The pass rate of the evaluations is measured on a release |
| **R7. Russian** | Each stage in `reasonr-docs-ru` as it is done | No stale page |

R1 comes first because the way of working is needed by every team now, before the rest of the guide.
