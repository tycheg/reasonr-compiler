# Plan 0029: progress

| Stage | State |
|---|---|
| A1 | Partly done 2026-11-30. Done: `scope Name(me Actor) Type`, `@default`, E1250–E1252 and RFC §15.3. A scope lowers (`internal/module/scopes.go`) into a private query of its type and a value `ScopeOf<Name>` (the mode, then the filter's constants). The schema lists scopes with their conditions (`Schema.Scopes`). `@configurable` is done in a simpler form. The actor declares the private query `grants(actorId)` returning `permissions set<string>`, and the model keeps the roles as records (E1253). The standard traits are done (`internal/std/roles.rr`): `std.Role<Admin>` and `std.HasRoles<R, Admin>`, with the value `RoleGrants` declared in each context that uses them. The trait expansion parses them on demand, and a trait list accepts `std.Name<…>`. Engine test model: `testdata/stdroles`.

They keep permissions and scopes as strings, not the plan's built-in enumerations `Permission` and `Scope`: the paths are not identifiers, so an enumeration would need its own value syntax. That is left for the author to decide. Not done: those enumerations, `permissions(…)` groups, the contract |
| A2 | Partly done 2026-11-30. The kernel runs a caller's default scopes once per call and type with the unrestricted env (`internal/kernel/scopes.go`). Searches get the filter's conditions, `[id]` outside the filter is `none`, history is empty outside it, and a command on an existing record outside it is `forbidden` before the unit of work. Engine test model: `testdata/scopes`. The kernel admits a configurable actor's call of a public method only when its name is in the actor's grants (`Kernel.permitted`, also in `Admit`). Engine test model: `testdata/roles`. Granted scopes are done:
- a configurable actor holds them by name in the field `scopes` of its grants;
- the ones it holds join with `||` and then with the defaults by `&&`, and holding none shows nothing;
- a search cannot say `||`, so the kernel filters the found rows, and a page may come out shorter;
- engine test model: `testdata/rolescopes`.

A fix too: several scopes on one type all reach the schema, which is now built by full type name. Not done: the admission cache across calls, the conformance on PostgreSQL and MongoDB |
| A3 | Not started |

## Deviations

1. **The scope query runs per call.** Its result is kept for the call, not cached across calls with invalidation by the change feed. Commands run it before the unit of work, so the unit of work itself still reads nothing.
2. **Filters are conjunctions.** A filter is conditions joined by `&&`, so the database applies it as search conditions. `||` inside a filter is not allowed. Granted scopes, which join with `||`, wait for configurable roles.
3. **Create commands are not checked against the filter.** Only commands on an existing record are.
4. **No transitive check of search reads.** E1250 checks the body itself, not the queries it calls.
5. **A filter on a field without an index** is applied by the store's fallback scan on PostgreSQL. W1240 is not done.
