# Plan 0032: progress

| Stage | State |
|---|---|
| C1 | Done 2026-12-01: the compiler infers commutative events and blind writes (`internal/schemagen/blind.go`) and marks them in the schema (`MethodInfo.Increments`, `MethodInfo.Blind`); RFC §15.9. Test: `TestBlind` with positive and negative cases (a read, a plain assignment, a statement other than an event). W1280 is not done (deviation 2) |
| C2 | Partly done 2026-12-01. The kernel runs a blind write without loading the counter when the store applies increments (`port.Capabilities.Increments`): the events run over the default state with the counted fields at zero, the unit carries the increments (`EntityChange.Blind`), and the store adds them with no version check. The memory store applies them, and so the kind that keeps its state in memory gets them through its memory store. A unit that does more than change the counter runs again as an ordinary command. Engine test `TestBlindWrites`: 64 workers, exact sums, no load, a field default counted once. Not done: increments in PostgreSQL and MongoDB, sharded rows |

## Deviations

1. **PostgreSQL and MongoDB run blind writes as ordinary commands.** They keep the state as canonical JSON; adding to it in the database needs the decimal arithmetic of the engine in SQL and in MongoDB's update language, so they do not declare `Increments` yet. The commands stay correct there; only the optimization is missing.
2. **No W1280.** Every search is bounded by its `limit` (at most 100), so a counter type's search is bounded already.
3. **Sharded hot rows are not done.** A store that applies increments has no row conflicts to spread.
