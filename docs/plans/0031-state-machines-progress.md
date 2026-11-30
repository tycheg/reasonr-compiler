# Plan 0031: progress

| Stage | State |
|---|---|
| M1 | Done 2026-11-29: `machine`, `group`, `timeout`, `on enter/leave`, `@when`, `match`; E1270–E1274, W1270; `wrongState`, `wrongTransition`, `<field>TimedOut`; the lowering; `reasonr states`; RFC §15.1; the taxi trip has a machine of its stages |
| M2 | Done 2026-11-29 without engine changes: the lowering uses fields, events, private commands, timers and reactions, so every engine runs machines as they are. The engine's example tests run `testdata/machines` (every timeout kind, guards, actions, `match`, a forbidden transition) with the determinism check. Transition coverage is done:
- the lowering records each machine's allowed transitions in the schema (`TypeInfo.Machines`);
- `reasonrd test --transitions` lists those no test on the memory driver went through, read from the `_<field>Entered` events of each test's store (`Report.UncoveredMoves`, `uncoveredTransitions` in JSON);
- it is its own flag, because `--coverage` belongs to the web driver;
- timeouts count as the transitions they make. A test worker of `--serve` does not report them |
| M3 | Mostly done: `StateBadge` and `Stepper` are in the web catalog (plan 0033 W2). The LSP's hover on a state of a machine's enumeration lists the states it moves to and from and the commands whose `@when` admits it (`internal/lsp/machines.go`). Hiding by state is done 2026-11-30: the schema lists each machine's `@when` guards (`MachineInfo.Guards`), and the app API hides a command's node when the record it shows, a card or a table row, has the machine's field in a state the guard does not list (engine `appapi/grants.go`, test `visibility_test.go`) |

## How it lowers

`internal/module/machines.go` lowers the machines of a type when a program is built, before the checker:

- per machine field `f`:
  - a field `_fLast` (the state the machine has handled) and a field per timeout with its timer;
  - the event `_fEntered(from, next, t…)`;
  - the private command `_fMoved`;
- `_fMoved` runs at the end of every command of the type and before each `return`. When `f` differs from `_fLast`, it:
  - checks the transition (`wrongTransition`);
  - cancels the timers of the state left;
  - schedules those of the state entered;
  - raises `_fEntered`;
- a reaction to `_fEntered` runs the `on leave` and `on enter` actions, which are private commands with the written bodies;
- `@when` becomes a rule and a check at the start of the command;
- `go:` is a private command raising `<field>TimedOut`, and `every:` a private command that runs its action and schedules itself again.

The generated members are parsed from text into a file of the type's bounded context (`<file>#machines.rr`), so a lowering bug shows up as diagnostics in that text. The call graph check skips the calls of `_fMoved`, because it returns at once when the state did not change.

## Deviations

1. **The forbidden transition is an error.** It is the built-in error `wrongTransition(machine, from, next)`, not an execution fault. The client sees why, and the unit of work is cancelled either way.
2. **A transition is the net change of a command.** It runs from the state the machine last handled to the field at the end of the command: a state passed through inside one command is not entered. The initial state is entered by the first command of the aggregate.
3. **`match` arms name values, not groups.** A match is checked and lowered as an `if` chain of `x in […]`.
4. **Hidden members are visible.** The generated fields, events and commands appear in the schema, in the symbol and UI dumps and in the event stream. Their names begin with `_`.
5. **The first command's change is an entry, not a transition.** Coverage follows deviation 2: an aggregate's first command enters a state, so a transition out of the default state that the first command makes is not counted as covered.
6. **Hiding by state reads the shown record.** The engine does not load the command's target: it reads the machine's field from the card or row the node belongs to, when that record has a field of the same name and enumeration. Otherwise the node stays, and the command checks the state.
