# Plan 0029: progress

| Stage | State |
|---|---|
| A1 | Partly done 2026-11-30. Done: `scope Name(me Actor) Type`, `@default`, E1250–E1252 and RFC §15.3. A scope lowers (`internal/module/scopes.go`) into a private query of its type and a value `ScopeOf<Name>` (the mode, then the filter's constants). The schema lists scopes with their conditions (`Schema.Scopes`). `@configurable` is done in a simpler form. The actor declares the private query `grants(actorId)` returning `permissions set<string>`, and the model keeps the roles as records (E1253). The standard traits are done (`internal/std/roles.rr`): `std.Role<Admin>` and `std.HasRoles<R, Admin>`, with the value `RoleGrants` declared in each context that uses them. The trait expansion parses them on demand, and a trait list accepts `std.Name<…>`. Engine test model: `testdata/stdroles`.

Permissions and scopes are typed, as the author chose on 2026-11-30 (variant C). The built-in types `Permission` and `Scope` are strings at run time:
- the compiler checks a `Permission` literal, the path of a public command or query a configurable actor may call (`Driver.Suspend`), or a group (E1254), and a `Scope` literal, a scope's name (E1255);
- `permissions(DriverAdmin, [Driver.Suspend, Driver.Reinstate])` names a group, and the kernel admits a method held through a group (`Schema.Permits`);
- the schema lists the permissions and the groups. The API input accepts only those (the formats `permission` and `scope`);
- a released API version keeps the permissions, so `reasonr check` reports a removed one (E1108). A method renamed with `@was` keeps its old permission, which the kernel still admits.

The plan's built-in enumerations became these types, because a permission's path is not an identifier. A screen part is not a permission of its own: the UI hides a part by the permissions of its queries and actions (A3) |
| A2 | Partly done 2026-11-30. The kernel runs a caller's default scopes once per call and type with the unrestricted env (`internal/kernel/scopes.go`). Searches get the filter's conditions, `[id]` outside the filter is `none`, history is empty outside it, and a command on an existing record outside it is `forbidden` before the unit of work. Engine test model: `testdata/scopes`. The kernel admits a configurable actor's call of a public method only when its name is in the actor's grants (`Kernel.permitted`, also in `Admit`). Engine test model: `testdata/roles`. Granted scopes are done:
- a configurable actor holds them by name in the field `scopes` of its grants;
- the ones it holds join with `||` and then with the defaults by `&&`, and holding none shows nothing;
- a search cannot say `||`, so the kernel filters the found rows, and a page may come out shorter;
- engine test model: `testdata/rolescopes`.

A fix too: several scopes on one type all reach the schema, which is now built by full type name. The admission cache is done 2026-11-30 (engine `kernel/admission.go`):
- with a change feed (`Config.Changes`, the notification hub's), the kernel keeps a caller's grants and each type's scope filter between calls;
- an entry keeps the read sets of the queries that built it (`MethodInfo.Reads`, now given for private queries too), and a change of one of those types drops it: at once on the instance that committed it, by the feed on the others;
- an entry built while a change arrived is not kept, and a closed feed drops everything;
- the feed is at most once, so an entry lives at most `AdmissionTTL` (10 s by default);
- engine tests: `TestAdmissionCache` (one run of the private queries, a revoke takes effect on the next call) and `TestAdmissionFeed` (two kernels on one store and hub).

Not done: the conformance of scoped searches on PostgreSQL and MongoDB |
| A3 | Done 2026-11-30 on the engine side: the app API reads a configurable caller's grants once per request and hides the nodes whose method it holds no permission for, and the menu entries to screens with no permitted query (engine `appapi/grants.go`, test `visibility_test.go`). The runtime already honors hidden nodes, so it needed no change. Not done: `.as(e1, role: dispatcher)` in tests |

## Deviations

1. **The scope query runs per call.** Its result is kept for the call, not cached across calls with invalidation by the change feed. Commands run it before the unit of work, so the unit of work itself still reads nothing.
2. **Filters are conjunctions.** A filter is conditions joined by `&&`, so the database applies it as search conditions. `||` inside a filter is not allowed. Granted scopes, which join with `||`, wait for configurable roles.
3. **Create commands are not checked against the filter.** Only commands on an existing record are.
4. **No transitive check of search reads.** E1250 checks the body itself, not the queries it calls.
5. **A filter on a field without an index** is applied by the store's fallback scan on PostgreSQL. W1240 is not done.
6. **The cache rides the notification hub.** The change feed is the hub's change signals, which reach the other instances over the hub's link (PostgreSQL LISTEN/NOTIFY), not a read of the effect stream by position. The TTL bounds a lost signal.
