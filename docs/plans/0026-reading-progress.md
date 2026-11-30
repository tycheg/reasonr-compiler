# Plan 0026: progress

| Stage | State |
|---|---|
| R1 | Partly done 2026-11-30. Done: §4.1 and §4.2. E0504 is replaced by the warning W1240, so a search may combine any fields and the engine chooses the index. `.filter(field: value, …)` adds optional equalities, and a list or a set is `in`. RFC §17 rule 5 and the code tables are updated. ACL queries are done (§3) and checked by the `aclqueries` sema test module and the engine test model `testdata/aclqueries`. An ACL's queries compile into a virtual type of the receiving context, `Acl<Source>`: the schema marks it `virtual`, and stores keep no table for it. They are callable by name from that context's queries and scopes. Inside the ACL they may call the source's private queries as well. `prepare` is done (§2) without external queries, RFC §15.5:
- It lowers (`internal/module/prepare.go`) into a private query `_prepare<Command>` and a value `Prepared<Command>`. The command gets a parameter `_prepared` that the schema marks optional and API documents hide (`MethodInfo.Prepare`, `Hidden`).
- The kernel runs the query before the unit of work for API calls, tests and timers (`kind.Admitter` on other kinds) and always overwrites `_prepared`.
- E1231 covers: not the first statement, an untyped `let`, a call from inside a unit of work.

Not done: external queries, `.totals`, `@sorts`, text search, annotation declarations, E1230–E1241 |
| R2 | Partly done. The VM drops a `.filter` condition whose value is `none` before the search (`bytecode.Cond.Optional`), so adapters see plain conditions. On PostgreSQL, a condition on a field without a column falls back to the store's scan. Engine test model: `testdata/filters` |
| R3, R4 | Not started |
