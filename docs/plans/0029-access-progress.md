# Plan 0029: progress

| Stage | State |
|---|---|
| A1 | Partly done 2026-11-30. Done: `scope Name(me Actor) Type`, `@default`, E1250–E1252 and RFC §15.3. A scope lowers (`internal/module/scopes.go`) into a private query of its type and a value `ScopeOf<Name>` (the mode, then the filter's constants). The schema lists scopes with their conditions (`Schema.Scopes`). Not done: `@configurable`, `Permission`, `Scope`, `permissions(…)`, the contract |
| A2 | Partly done 2026-11-30. The kernel runs a caller's default scopes once per call and type with the unrestricted env (`internal/kernel/scopes.go`). Searches get the filter's conditions, `[id]` outside the filter is `none`, history is empty outside it, and a command on an existing record outside it is `forbidden` before the unit of work. Engine test model: `testdata/scopes`. Not done: granted scopes, effective permissions, the admission cache across calls, the conformance on PostgreSQL and MongoDB |
| A3 | Not started |

## Deviations

1. **The scope query runs per call.** Its result is kept for the call, not cached across calls with invalidation by the change feed. Commands run it before the unit of work, so the unit of work itself still reads nothing.
2. **Filters are conjunctions.** A filter is conditions joined by `&&`, so the database applies it as search conditions. `||` inside a filter is not allowed. Granted scopes, which join with `||`, wait for configurable roles.
3. **Create commands are not checked against the filter.** Only commands on an existing record are.
4. **No transitive check of search reads.** E1250 checks the body itself, not the queries it calls.
5. **A filter on a field without an index** is applied by the store's fallback scan on PostgreSQL. W1240 is not done.
