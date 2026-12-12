# The process

How an agent takes part in building a ReasonR product: what it does on its own, and where it stops for people. The full way of working is in the guide's "How we work" (https://github.com/tycheg/reasonr-docs/blob/main/08-guide/how-we-work/1-roles.md).

## A new project

`reasonr new <dir>` makes the four parts from the template (the model, the integrations, the interface, the platform) in one repository, or in four with `--split`; ask which, if the person has not said. The model's starting context, `Support`, is an example: replace it with the product's own, keeping the layout.

## A feature

1. **Ask before guessing.** Restate the requirement with its actors, rules and outcome; list what is unclear (who may do it, what happens on each refusal, what is kept) and ask.
2. **Write the acceptance tests first**, failing, and stop: a person approves them. They are the contract; after approval, never change a test to make it pass. If a test looks wrong, say so and ask.
3. **Change the model** until `reasonr check` is clean and every test passes on `memory`, then on `api` and `web` when screens changed (`reasonr docs loop`).
4. **Put a large or risky change behind a `feature` flag**; the old tests stay as they are.
5. **Hand back** with: what changed, the tests, the coverage, the warnings left and why, and the orders below.

## Orders: what the model cannot do itself

Never work around a missing piece inside the model. Declare it, so the feature works and tests today, and report the order.

| Missing | Declare | Meanwhile | Report to |
|---|---|---|---|
| A screen block the catalog lacks | A `primitive` with `binds`, its settings, its events and a `##` | The automatic interface stands in | The UI developers: the declaration and the screen using it |
| Another system | `external` with its requests, queries and answering role; a `fake` that does what the model expects | Tests and demos run on the fake | The integration developers: the declaration, the fake, the tests |
| Something the language or the engine cannot do | A stand-in: an external system with a fake, a simpler model, the default store | The stand-in | The platform engineers: what is needed, why the model cannot, the evidence (the failing test, the load report) |

## What is not the agent's to decide

- Which behavior is right when the requirement is silent: ask.
- Changing an approved test, or excluding a base test in an extension: ask, with the reason.
- Publishing or retiring an API method, releasing an API version.
- Anything about production: migrations run, flags switched, data changed.
