# Plan: the tools over MCP, agent descriptions as annotations, sensitive data

| | |
|---|---|
| **Basis** | The author's review of the guide (plan 0039), 2026-12-11: product engineers who come from analysis will struggle with the terminal, so `reasonr`, `reasonrd` and a platform's own engine need an MCP server, its connection must be described, and every lesson of the guide must show the MCP way first, with a link to the terminal way; MCP descriptions in comments are a bad idea, they should be annotations; `@personal` should become `@sensitive`, because a field may hold a token, not only personal data |
| **Status** | Done 2026-12-11 (unreleased, for 0.7.4): the decisions as recommended but M6, the `pii` commands renamed; progress in [0040-tools-mcp-annotations-progress.md](0040-tools-mcp-annotations-progress.md) |
| **Repositories** | `reasonr-compiler`, `reasonr-engine`, `reasonr-docs`, `reasonr-docs-ru`, `reasonr-skills`, `pilot-model`, `pilot-docs`, `reasonr-auth`, `reasonr-dist`, the private engine kind |

---

## 1. The tools over MCP

Today an agent runs `reasonr check`, `reasonrd test` and the rest in a shell and reads their text. A product engineer who works through Claude Desktop, Cursor or a chat has no shell, and one who has a terminal still has to learn it first.

**One MCP server of the tools, in the engine's binary**: `reasonrd mcp --dev` over stdio. The engine already links the compiler as a library, and a platform's own engine is built from the engine's packages (`reasonr-build`), so `fareline-engine mcp --dev` serves the same tools for the platform's own plugins with no work of the platform. The compiler exports what the tools need through its one public package (`reasonr.Explain`, `reasonr.Format`, `reasonr.Docs`, `reasonr.ExplainCode`).

| Tool | Does | Writes |
|---|---|---|
| `check` | the model's diagnostics: file, line, code, message, the fix's edit | — |
| `explain_code` | `reasonr diag explain`: a code with an example and its fix | — |
| `explain` | `reasonr explain`: who may call a method, what it checks and changes | — |
| `docs` | a topic of the pack for agents (`reasonr docs`), for the server's version | — |
| `format` | `reasonr fmt -w` of the model | the model's files |
| `test` | `reasonrd test` with drivers, a name filter and coverage; each test's result as data | — |
| `impact` | the tests a change affects | — |
| `states`, `graph` | a type's state machine and the model's links, as Mermaid | — |
| `dev_start`, `dev_stop`, `dev_status` | the model on this computer, in memory, reloaded on change; the address of its apps | — |
| `demo_list`, `demo_load` | the model's demo scenarios into the running dev server | — |
| `manual_test` | a manual run of chosen tests: the address of its checklist | — |

**Safety.** The server works on one model directory, given when it starts, and writes only there. It runs the model in memory or with the configuration it was started with; it never takes a configuration from a tool call. The dev server listens on localhost only. Destructive tools do not exist: there is no deploy, migrate or release over MCP.

**The model's MCP stays as it is.** `reasonrd mcp --as …` and `/mcp` of a deployment serve the model to its users; `--dev` serves the tools to its authors.

## 2. Agent descriptions as annotations

Today the `##` comment of a public command or query is the description of its MCP tool. A comment is written for the people who read the code, its text is not checked, and it cannot describe a parameter.

**`@mcp("…")`** describes a public command, query or parameter for an agent; `@mcp(hidden)` keeps a public method out of the tools (an admin's bulk action an agent should not call). `##` stays documentation for people: hover, `reasonr explain`, the OpenAPI.

```rr
aggregate Appointment
  id uuid

  ## A patient books a visit
  @mcp("Books a visit for the signed-in patient. Mornings are 9:00 to 12:00; ask which doctor if the patient did not say.")
  command(Patient) Book(withDoctor Doctor.Id, @mcp("Local time of the clinic") visitAt timestamp)
    booked(at: visitAt)
```

The compiler warns (a new W code) about a public command or query an agent can reach without `@mcp`, once per type, and its quick fix copies the `##` text into `@mcp` as a start. The schema carries the description (`MethodInfo.Agent`, `Param.Agent`), and the engine's `tools/list` reads it instead of the documentation.

## 3. Sensitive data

`@personal` marks a field or parameter that is encrypted with its subject's key, masked in logs and exports, and made unreadable when the subject is forgotten. A card's payment token or a partner's API key needs exactly this, and is not personal data. **`@sensitive`** and `@sensitive(subject)` replace it with the same meaning; the documentation calls such data "sensitive: personal data, tokens, secrets".

- `@personal` becomes an error with an automatic edit to `@sensitive` (as `entity` → `aggregate` did, E1419); the editor applies it, and an agent or `sed` applies it across a model.
- The semantic token modifier becomes `sensitive`; the hover says "sensitive data of <subject>".
- `reasonr pii` is `reasonr sensitive`, `reasonrd pii rotate|replay` is `reasonrd sensitive rotate|replay` (decision M6, by the author: renamed); the old names fail with the new one named. The engine's configuration was never `pii` (it is `crypto:`).

## 4. The guide by MCP

- **A new page** `04-tools/mcp-tools.md` (and its translation): connecting `reasonrd mcp --dev` to Claude Code (`claude mcp add reasonr -- reasonrd mcp --dev --model .`), Claude Desktop (its JSON), Cursor and VS Code; a platform's engine in place of `reasonrd`; the tools and what each does; how to check the connection.
- **Lesson 0.3** starts from the agent: connect the tools, then ask "check the model", "run the tests", "start it so I can look". The commands follow under "In the terminal".
- **Every lesson's "Check it" and "When it goes wrong"** first say what to ask the agent and which tool answers (`test`, `check`, `explain_code`), then the command, with a link to the terminal page. The checker requires both on each lesson, so a new lesson cannot forget one.
- **Lesson 6.6** shows `@mcp` instead of `##`; lesson 4.4 and the language pages use `@sensitive`.

## 5. Decisions to make

| # | Question | Recommended | Instead |
|---|---|---|---|
| M1 | Where the tools' server lives | In the engine's binary, `reasonrd mcp --dev`: one server, and a platform's own engine has it for free | Two servers, `reasonr mcp` and `reasonrd mcp --dev`: two connections to set up |
| M2 | The tool set | §1's table | Fewer at first: `check`, `test`, `dev_*` |
| M3 | The annotation's name | `@mcp` | `@agent`, `@describe` |
| M4 | A public method without `@mcp` | A warning with a quick fix from `##`; no fallback | `##` as a fallback, with no warning |
| M5 | `@personal` | `@sensitive`, `@personal` an error with an edit | Both accepted for one release |
| M6 | The `pii` commands | Keep their names | `sensitive` — **taken** |

## 6. Stages

| Stage | What | Repositories |
|---|---|---|
| T1 | `@sensitive`: the compiler, the LSP, the grammar's sample; the clinic, the pilot's model, the documentation, the skills | compiler, docs, docs-ru, pilot-model, skills |
| T2 | `@mcp`: the annotation, the schema's descriptions, the warning and its fix; the engine's `tools/list`; the clinic and the pilot annotated | compiler, engine, docs, pilot-model |
| T3 | `reasonrd mcp --dev`: the compiler's exports, the tools, their tests over stdio | compiler, engine |
| T4 | The guide by MCP: the tools page, 0.3, every lesson, the checker's rule; Russian | docs, docs-ru |
| T5 | Released with 0.7.4 | all |
