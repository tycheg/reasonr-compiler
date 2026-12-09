# Plan: reading before and around a command — external queries, `prepare`, search and annotations

| | |
|---|---|
| **Basis** | [Roadmap](../roadmap.md), item 36. The author's requirements of 2026-11-29 for the pilot (Fareline, a taxi dispatch service):<ul><li>an address is suggested while an operator types;</li><li>a quote is priced from a route the engine, not the client, asked for;</li><li>a dispatch board has twenty optional filters, a search term and totals by state;</li><li>indexes are chosen by the database;</li><li>the model says what an index is for, and the engine configuration says how it is built.</li></ul>A command runs in 1–10 µs: nothing in a unit of work waits on I/O |
| **Status** | Approved 2026-11-29; [progress](0026-reading-progress.md) |
| **Syntax** | Plan [0025](0025-syntax.md) |
| **Branch** | `pilot-features` |

---

## 1. External queries

An external system declares **queries** besides requests:

```rr
external(geocoder) Geocoder
  @cache(1h)
  query suggest(text string, near GeoPoint?) list<PlaceSuggestion>
  query reverse(point GeoPoint) PlaceSuggestion?
```

1. **Where they are called.** An external query is called from queries, layouts and `prepare` (§2), never from a command body, a reaction, a rule or an event (E1230).
2. **The call.** The engine calls the integration service synchronously, at `POST {url}/queries/{System}/{query}`, with the JSON arguments and the same JWT as requests. It has a deadline (`integrations.queries.timeout`, 2 s by default). The answer is checked against the declared type: a mismatch is the built-in error `unavailable(system)`, and so is a timeout or a non-2xx status.
3. **Caching.** `@cache(duration)` caches the answer per tenant and arguments in the engine process.
4. **The contract.** `reasonrd openapi --integrations` describes the queries.
5. **Fakes.** A fake implements a query with a body like a query's: it may read the fake's fields and return a value. A query without an implementation returns the type's default, or `none`, or an empty list.
6. **In layouts:** `PlaceInput(Geocoder.suggest(text: text, near: center))`. The UI calls it through the app API (`GET /api/{System}/{query}`), and the engine proxies it.

## 2. `prepare` — the admission phase

A command may begin with a `prepare` block:

```rr
@create
command(Employee, Rider) Request(pickup GeoPoint, stops list<GeoPoint>, class VehicleClass.Id)
  prepare
    let route = Routing.route(from: pickup, stops: stops)
    let zone = zoneAt(point: pickup)                 # an ACL query of this context
  requested(pickup: pickup, meters: route.meters, seconds: route.seconds, zone: zone?.zone)
```

1. **When it runs.** `prepare` runs in the engine's **admission phase**: after authentication and argument checks, before the unit of work starts, outside the command processor. It never counts against the command's microseconds.
2. **What it may call:**
   - external queries (§1);
   - queries of its own bounded context, public and private;
   - **ACL queries** (§3) for other bounded contexts.

   It may use `let`, `if` and `for`, and read the command's arguments and `me`. It may not raise events, call commands, set timers or send requests (E1231).
3. **The results.** The names bound in `prepare` are visible in the body as read-only values, like arguments. The engine records them in the journal entry of the command (`Prepared` in the unit of work input, RFC §30.3), so a retry or a replay runs the same unit of work.
4. **Snapshots, not locks.** Prepared values are read before the unit of work and are not locked. Invariants stay with the aggregate that owns the data.
5. **Failure.** An error raised in `prepare`, a failed external query or a deadline (`integrations.prepare.timeout`, 3 s by default) fails the command before anything runs. The client gets the errors as for any command.
6. **Tests.** `memory`, `api` and `web` run `prepare` as the engine does; fakes answer external queries. A timer or a migration that calls a command with `prepare` runs it too, in its own admission phase.

## 3. ACL queries

An ACL may declare queries that call the source bounded context's queries and translate the results into its own types. The source's queries are otherwise closed to it (RFC §23.2, E1407).

```rr
acl Geo
  ## The zone of a point, as this context knows zones
  query zoneAt(point GeoPoint) ZoneRef?
    let z = Geo.Zone.at(point: Geo.GeoPoint(lat: point.lat, lon: point.lon))
    if z == none
      return none
    return ZoneRef(zone: Zone.Id(z.zone), name: z.name)
```

- An ACL query is a private query of the receiving context, callable from its queries, `prepare` and scopes (plan 0029).
- Inside the ACL it may call public and private queries of the source and translate identifiers, values and enumerations, as ACL reactions do (RFC §23.2).
- When a bounded context is extracted into another process (RFC §23.2), an ACL query becomes a call to that process. The engine routes it like a query of the source.

## 4. Search

1. **No one-index rule.** RFC §17 rule 5, that a search's `where` and `sort` use one declared index, is removed.
   - A search may combine any fields of the record.
   - The adapter creates every declared index, and the database's planner chooses one for each run. The memory adapter chooses the index with the longest prefix of equalities, then a range, otherwise a scan.
   - The compiler warns (W1240) when a combination of filters and the sort is covered by no declared index, naming the fields: the database would scan.
2. **Optional filters**: `.filter(field: value, …)`. Each pair applies only when its value is not `none`: an equality, or `in` when the value is a set or a list. A parameter of type `T?` compared to a field of type `T` is the usual use.
3. **Text search.**
   - An index marked `@text` (§5) is a text index over its fields. `.where(search.matches(term))` finds records whose indexed text contains every word of `term` as a word prefix, case-insensitive and accent-insensitive. A `none` term matches every record.
   - Personal fields may not be in a text index (E1241): they are searched only by blind equality.
4. **Totals.** `.totals(field)` after `.page()` returns `page<V>` with `totals map<E, int>`: the count of records for each value of the enumeration field `field` under the same `where` and filters, without the page limit. The count is bounded: an index-only count stops at `totalsLimit` (1,000 by default, `engine.yaml`), and a larger value reads as the limit with `more: true`, so a board never scans a table. Business statistics are counters (plan 0032), not totals.
5. **A sort chosen by a parameter:** `.sort(order)`, where `order` is a parameter of an enumeration declared with `@sorts` on the query:

   ```rr
   @sorts(newest: [desc(bookedAt)], oldest: [bookedAt], city: [city, desc(bookedAt)])
   ```

## 5. Annotations of modules and adapters

Plan 0025 makes annotations the one way to mark a declaration. This plan opens them.

1. **Semantic annotations in the model.** An annotation says **what a declaration is for**, in domain terms, never how it is built. The standard ones of this plan:
   - `@text` on an index: searched by words;
   - `@recent` on an index or a type: queried mostly by the newest records;
   - `@append` on a type: written once, rarely changed;
   - `@large` on a type: grows without bound.

   A module may declare its own: `annotation near(radius duration?)` in a module's `annotations.rr`. It is used as `@geo.near` with the module's alias.
2. **The schema.** The compiler checks the arguments against the declaration and keeps the annotations in the schema (RFC §30.5) and in the API contract.
3. **The physical plan is in the configuration.**
   - Each adapter has a default plan for each annotation it knows. PostgreSQL builds `@text` as GIN over a `tsvector` with the `simple` configuration and `unaccent`; memory builds a word prefix index.
   - `engine.yaml` may override the plan for an annotation or for one index:

     ```yaml
     stores:
       main:
         type: postgres
         plans:
           text: { using: gin, opclass: gin_trgm_ops }        # every @text index
           Booking.Ride.search: { using: gin, expr: tsvector }  # one index
           Dispatch.Unit.near: { using: hash }
     ```
4. **Checks.** `reasonrd check --config engine.yaml` reports an annotation that no configured adapter knows, and prints the plan chosen for each index with `--plans`. An unknown annotation is a warning there, never a change of behavior: a model stays valid on any engine.
5. **The port.** The adapter contract gets the annotations of each type and index (`port.Schema` and `port.Index.Annotations`) and the configured plans. An adapter that ignores an annotation still works.

## 6. Decisions

| # | Decision |
|---|---|
| 1 | External queries are synchronous and never in a unit of work; `prepare` is the only path from them into a command |
| 2 | `prepare` reaches another bounded context only through its own ACL's queries |
| 3 | Prepared values are journaled with the command; replay never calls out |
| 4 | Indexes are a schema, the planner is the database's; the compiler only warns |
| 5 | The model's annotations carry meaning; the physical plan is the engine configuration's |

## 7. Stages

| Stage | Content | Done when |
|---|---|---|
| R1 | Compiler: external queries, `prepare`, ACL queries, `.filter`, `.totals`, `@sorts`, text search, annotation declarations, W1240, E1230–E1241; the IR and the unit of work input `Prepared` | Sema golden files; the taxi example uses an external query and `prepare` |
| R2 | Engine: the admission phase (the kernel calls `prepare` before the unit of work, journals the values), external queries through the integration client with a deadline and a cache, the app API proxy, fakes; search planning in memory, totals, text index in memory; annotations and plans in the port | Engine tests on memory; the conformance tests of search and totals |
| R3 | Adapters: PostgreSQL text indexes (`tsvector`, `unaccent`), optional filters, bounded totals over the filtered index, plans from `engine.yaml`; MongoDB: text, totals; `reasonrd check --plans` | Conformance on PostgreSQL 19 and MongoDB 9 |
| R4 | Web: `SuggestInput` bound to an external query; `Table` totals as tabs, filters from optional parameters | UI tests |

## 8. Tests

- Compiler: sema golden files for every error and warning; the lowering of `prepare` and ACL queries.
- Engine: a command with `prepare` on every driver; replay uses the journaled values; a timed-out external query fails the command; the cache.
- Conformance: optional filters, text search (prefix, accents, case), totals, the planner's choice, on memory, PostgreSQL and MongoDB.
- The taxi example: a quote priced from `Routing.route` in `prepare`, and address suggestions on a screen.
