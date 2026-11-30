# Plan 0026: progress

| Stage | State |
|---|---|
| R1 | Partly done 2026-11-30. Done: §4.1 and §4.2. E0504 is replaced by the warning W1240, so a search may combine any fields and the engine chooses the index. `.filter(field: value, …)` adds optional equalities, and a list or a set is `in`. RFC §17 rule 5 and the code tables are updated. ACL queries are done (§3) and checked by the `aclqueries` sema test module and the engine test model `testdata/aclqueries`. An ACL's queries compile into a virtual type of the receiving context, `Acl<Source>`: the schema marks it `virtual`, and stores keep no table for it. They are callable by name from that context's queries and scopes. Inside the ACL they may call the source's private queries as well. `prepare` is done (§2) without external queries, RFC §15.5:
- It lowers (`internal/module/prepare.go`) into a private query `_prepare<Command>` and a value `Prepared<Command>`. The command gets a parameter `_prepared` that the schema marks optional and API documents hide (`MethodInfo.Prepare`, `Hidden`).
- The kernel runs the query before the unit of work for API calls, tests and timers (`kind.Admitter` on other kinds) and always overwrites `_prepared`.
- E1231 covers: not the first statement, an untyped `let`, a call from inside a unit of work.

External queries are done (§1), RFC §15.6:
- `query` in an `external` without a body, with `@cache(duration)`; a fake implements it with a body.
- Lowered as a query call without a function: the VM asks `model.ExternalEnv`, and the engine routes the call to the system's HTTP integration (`POST /queries/{System}/{query}`, a 2-second deadline, the answer decoded by the result type) with a per-tenant cache.
- A failure is the built-in error `unavailable(system)`. A call from a command is E0303, as for any query; the plan's E1230 is not used.

`.totals(field)` is done:
- a page carries a `totals` map by enumeration value name, encoded in the API as `"totals"`;
- the VM counts each value with a search bounded by 1,000 records, through the same `Env.Find`, so adapters are unchanged.

The bound is not reported as `more`, and the counts are not index-only on PostgreSQL. Engine test model: `testdata/totals`.

Text search is done for an `@text` index with one key, `index.matches(term)`:
- word prefixes, case and the common Latin accents ignored, a `none` term not restricting;
- `model.OpMatches` is matched by `storekit.Matches` on memory;
- on PostgreSQL, the engine keeps a words column `w_<field>` for each `@text` index: the field's words as `Words` splits them, lowercase without accents, joined by spaces (`port.ColWords`). PostgreSQL indexes it with GIN over `to_tsvector('simple', …)` and answers `port.OpMatches` with a prefix `tsquery`, so its result is the same as in memory. It declares the operator in `Capabilities.Conds` (`port.TextConds`);
- on MongoDB, the store falls back to matching the rows it reads.

A personal field in a text index fails at run time; the plan's E1241 is not done. Engine test model: `testdata/textsearch`.

`@sorts` is done (§4.5):
- `@sorts(name: [keys], …)` on a query declares the enumeration `<Type><Query>Sort` (lowered in `internal/module/sorts.go`); the plan left its name open;
- `.sort(order)` by a parameter of it carries every order in the search template with the index the compiler planned for each, and the VM picks the order by the value's number, `none` being the first;
- E1232 covers a repeated order, an order without keys, a taken name and sorting by another query's enumeration. The IR and bytecode format versions are raised (4 and 6).

Engine test model: `testdata/sorts`.

The app API proxy is done: a primitive's query parameter may bind an external system's query (`SuggestInput(suggest: Geocoder.suggest(text: text))`); the app API passes it to the kernel only for a binding of the caller's screen, the kernel answers a query of an external type through the integration (`unavailable(system)` on a failure), and the model API refuses external types. Engine test: `appapi.TestSuggest`.

Semantic annotations are done in part (§5.1, RFC §10.5): `@recent`, `@append` and `@large` on aggregates and actors, and `@recent` on indexes, are kept in the schema (`TypeInfo.Marks`, `IndexInfo.Marks`); one no engine knows is a warning (W1290), and arguments of a standard one are E1290. A misplaced language annotation stays E0023.

Done 2026-12-01: annotation declarations (`annotation near(radius duration?)`, used as `@near` in their context and `@Geo.near` elsewhere, E1291, `MarkArgs` in the schema), E1230 and E1241. Not done: multi-key text indexes (deviation 9) |
| R2 | Partly done. The VM drops a `.filter` condition whose value is `none` before the search (`bytecode.Cond.Optional`), so adapters see plain conditions. On PostgreSQL, a condition on a field without a column falls back to the store's scan. Engine test model: `testdata/filters` |
| R3 | Partly done: the PostgreSQL text index over a words column (above), checked by the engine conformance test `Text` on memory, PostgreSQL and MongoDB. Plans are done 2026-12-01: `stores.<name>.plans` by an index's path or an annotation (`port.Plans`, `port.Index.Source` and `Marks`, `port.Table.Marks`); PostgreSQL builds `btree`, `hash` or `brin` (`gin` for text) and rebuilds an index whose plan changed; memory and MongoDB accept plans and do not apply them; `reasonrd check --plans` prints each index's plan, and `reasonrd check` warns of a plan of nothing (C0017) and of a declared annotation no store plans (C0018). MongoDB searches by words itself, done 2026-12-01: a words column is an array with a multikey index, and each word of the term is an anchored regular expression over it; the conformance test `Text` passes on it |
| R4 | Partly done: `SuggestInput` bound to a query or an external query (reasonr-web plan 0033 W2). A table shows a page's totals above its rows. The rest is done 2026-12-01 (reasonr-web 9d69037): totals are tabs when the query has a filter of their enumeration, so a click filters by the value and another clears it; an empty optional text filter is `none`, and an optional `bool` filter is yes, no or either |
7. **Annotations are qualified by their context, not a module alias.** `@Geo.near` names the bounded context that declares the annotation; modules have no aliases.
8. **MongoDB and memory do not apply plans.** They accept the key, so one `engine.yaml` serves either store.
9. **A text index has one key.** Searching several fields by words is a string field that the events keep as their join, with a one-key text index over it. A multi-key text index would change the search condition from a field to an index in the IR, the VM and every store.
