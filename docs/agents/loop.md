# The work loop

An agent changes a ReasonR model in a loop that ends when the compiler and the tests agree. The formats of the compiler's and the engine's answers are in the compiler's and the engine's `AGENTS.md`.

1. Read the task's acceptance tests first; if there are none, write them first and have a person approve them (`reasonr docs process`).
2. Edit the `*.rr` files.
3. `reasonr fmt -w <module>`.
4. `reasonr check --format json <module>`. For each error, apply its `fixes` as they are; without fixes, read `reasonr diag explain <code>`. Repeat until it exits with 0, then read every warning: a warning is almost always a mistake.
5. `reasonrd test --format json <module>` (in a project, `reasonr test --format json`); while editing, `--affected`. A failure is the model's logic or the test's expectation: rerun it with `-v <file>:<line>` to see each step.
6. Before handing back: `reasonrd test --coverage transitions,model` (and `ui` with `--driver web` when screens changed): every new command, event, error and transition is covered, or the error is an `@invariant`.

When a rule here or in `reasonr docs rules` seems to stop the task, the task is usually asking for something the model should express differently: `reasonr docs recipes` has the usual ways.
