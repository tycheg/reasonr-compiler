# Plan: state machines

| | |
|---|---|
| **Basis** | [Roadmap](../roadmap.md), item 39. The author's requirements of 2026-11-29 for the pilot (Fareline):<ul><li>telephony is a must: a call has about 40 states, and the same message is handled differently in each;</li><li>a ride, a job, a driver's work state, a payment and a review are state machines;</li><li>an entity may have several states at once;</li><li>a state's timeout may run a command, move to a state, or repeat;</li><li>the timeout argument is `go:`.</li></ul> |
| **Status** | Approved 2026-11-29; [progress](0031-state-machines-progress.md) |
| **Syntax** | Plan [0025](0025-syntax.md) |
| **Branch** | `pilot-features` |

---

## 1. The declarations

```rr
aggregate Job
  id uuid
  status JobStatus
  pickupAt timestamp

  machine(status, [
    searching: [offered, assigned, cancelled],
    offered: [searching, assigned, cancelled],
    assigned: [confirmed, searching, cancelled],
    confirmed: [arrived, cancelled],
    arrived: [onBoard, cancelled],
    onBoard: [done],
  ])
  timeout(offered, after: 31s, run: offerExpired())
  timeout(assigned, at: pickupAt - 15m, run: remind())
  timeout(assigned, at: pickupAt - 10m, go: searching)

  on enter(assigned)
    confirmationAsked(to: driver)

  @when(confirmed)
  command(driver) Arrive()
    driverArrived(at: now)
```

1. **`machine(field, transitions)`** is a member of an aggregate, an actor or an inner entity.
   - `field` is a field of an enumeration type.
   - `transitions` is a map literal: a state maps to the states it may go to.
   - A state that is not a key is **final**.
   - Every value of the enumeration is a state. A value that is neither a key nor reachable from the default is unreachable (W1270).
2. **Several machines** per type, one per field. Each is checked on its own.
3. **Transitions.**
   - An event that assigns the field is a transition.
   - **At runtime**, a transition not allowed from the current state is an execution fault (`internalError`, a trace naming the machine, the state and the event): it is a bug, not a business error.
   - **At compile time**, the compiler reports a transition it can prove wrong (E1270). The source states come from the command's `@when` or from the enclosing `match` arm, and the target is the literal the event assigns.
4. **`@when(…)`** on a command, a reaction or a timer's command limits the states it runs in:
   - `@when(confirmed)` when the state name belongs to one machine;
   - `@when(status: confirmed, payment: authorized)` for several machines;
   - `@when(status: [booked, assigned])` for a set.

   In another state, the command fails with the built-in error `wrongState(machine string, current string)` before its body. The UI hides commands not allowed in the current states.
5. **`timeout(state, when, what)`.** Entering the state sets the timer, and leaving it deletes it. A timer of a final state fires only if the aggregate is still in it.
   - **When:**
     - `after: duration`, from entering the state;
     - `at: expr`, a timestamp from the fields, evaluated on entry;
     - `every: duration`, repeated while in the state.
   - **What:**
     - `run: cmd(args)`, a command of the type, public or private;
     - `go: state`, a transition by the built-in event `timedOut(machine, from)`.
   - A state may have several timeouts.
6. **`on enter(state)` and `on leave(state)`** are reactions. They run in the unit of work of the command that raised the transition event, after the command's body, in event order, like `on` reactions of extensions. They may raise events, call commands, notify, send requests and set timers.
7. **Groups.** `group(name, [states])` names a set of states, usable wherever a state is: in `machine` keys and targets, `timeout`, `@when` and `on enter`. `machine(status, [agent: [preSession], …])` lets every state of the group go to `preSession`. A state may be in several groups.
8. **`match`** is a statement over an enumeration value, checked for exhaustiveness:

   ```rr
   match status
     parked, incoming
       kill()
     callerDialing
       …
     else
       ignored()
   ```

   Arms list values or groups. `else` covers the rest. A `match` without `else` that misses a value is an error (E1271). `match` works on any enumeration.

## 2. Tooling

- `reasonr states <Type>` prints the machines as Mermaid diagrams, and `reasonr docs` puts them into the model's documentation.
- The LSP shows the allowed commands in each state, and the transitions on hover.
- `reasonrd test --coverage` reports untested transitions and timeouts, as it reports UI places.
- The UI runtime gets the machines in the UI program:
  - `StateBadge` shows a state with a color from the texts (`Job.status.offered#color`);
  - `Stepper` shows the path to the final state;
  - actions not allowed in the current states are hidden.

## 3. Lowering

A machine compiles into what the language already has, so the engine changes little:

- a guard check at the start of each `@when` command;
- a transition check in each event of the field (the fault);
- per-state timers: `schedule` on entry and `cancel` on leave, with the timer ids in a hidden field per state timeout;
- `on enter` and `on leave` as reactions to the field's events.

The engine adds only `every:` timers (a timer that reschedules itself) and the coverage records.

## 4. Decisions

| # | Decision |
|---|---|
| 1 | Transitions are data, a map literal; several machines per type |
| 2 | A wrong transition at runtime is a fault; a wrong guard is the business error `wrongState` |
| 3 | `timeout(state, after:/at:/every:, run:/go:)` owns its timer |
| 4 | State machines lower to commands, events, timers and reactions; the engine needs little |

## 5. Stages

| Stage | Content | Done when |
|---|---|---|
| M1 | Compiler: `machine`, `group`, `@when`, `timeout`, `on enter/leave`, `match`, E1270–E1271, W1270, `wrongState`, `timedOut`; lowering; `reasonr states` | Sema golden files; the taxi trip as a machine |
| M2 | Engine: `every` timers, transition coverage in the test runner, the fault's trace | Engine tests; `--coverage` lists a missed transition |
| M3 | LSP; web: `StateBadge`, `Stepper`, hiding by state | UI tests |

## 6. Tests

- **Every timeout kind**: one entering and leaving a state; `at:` in the past fires at once; `every:` repeats and stops on leave.
- **Guards**: `@when` over two machines.
- **`match`**: exhaustiveness.
- **The 40-state call machine** of the pilot as a stress test of the checks and the diagram.
