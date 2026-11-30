# Plan 0026: progress

| Stage | State |
|---|---|
| R1 | Partly done 2026-11-30. Done: §4.1 and §4.2. E0504 is replaced by the warning W1240, so a search may combine any fields and the engine chooses the index. `.filter(field: value, …)` adds optional equalities, and a list or a set is `in`. RFC §17 rule 5 and the code tables are updated. Not done: external queries, `prepare`, ACL queries, `.totals`, `@sorts`, text search, annotation declarations, E1230–E1241 |
| R2 | Partly done. The VM drops a `.filter` condition whose value is `none` before the search (`bytecode.Cond.Optional`), so adapters see plain conditions. On PostgreSQL, a condition on a field without a column falls back to the store's scan. Engine test model: `testdata/filters` |
| R3, R4 | Not started |
