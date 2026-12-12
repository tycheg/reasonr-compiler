# Plan: counters in the unit of work

| | |
|---|---|
| **Basis** | [Roadmap](../roadmap.md), item 44. The author's requirements of 2026-11-29 for the pilot (Fareline):<ul><li>statistics are computed in the command's transaction at O(1), with no aggregation in the database;</li><li>a counter is an aggregate, not a new construct.</li></ul> |
| **Status** | Approved 2026-11-29; [progress](0032-counters-progress.md) |
| **Branch** | `pilot-features` |

---

## 1. A counter is an aggregate

A counter needs no new construct:

- its identifier is composite (a city and a day);
- its command adds to its fields, and its creation is implicit;
- an ACL reaction calls it in the same unit of work as the business command;
- each granularity (a day, a month) is its own aggregate, called by the same reaction;
- a report reads one row per granularity.

```rr
value CityDayKey
  city City.Id
  day date

aggregate CityDay
  id CityDayKey
  rides int
  fare decimal

  command add(amount decimal)
    added(amount: amount)

  event added(amount decimal)
    rides = rides + 1
    fare = fare + amount
```

What this plan adds is how the engine handles a **hot** counter: every ride of a city adds to the same row.

## 2. Commutative events and blind writes

1. **A commutative event** is one whose every assignment is `f = f + e` or `f = f - e`, where `f` is a numeric field and `e` an expression of the event's arguments only. The compiler infers it with no syntax and marks it in the schema (`Event.Commutative`).
2. **A blind write** is a command that raises only commutative events, reads no fields and does not check existence (`[id]`), `after` or `hasErrors`. The compiler marks it in the IR.
3. **How the engine runs a blind write.** It does not load the aggregate.
   - The kind applies the events as increments: the stateless kind writes `UPDATE … SET rides = rides + $1, fare = fare + $2` with an upsert for a new row, without a read lock and without a version check. Concurrent blind writes to one row do not conflict, and the unit of work does not retry on them.
   - The memory adapter adds in place.
   - The event log keeps the events as usual.
4. **Sharding a hot row is the configuration's business:** `hot: { Reporting.CityDay: { shards: 16 } }`. The adapter spreads the row over 16 sub-rows by the unit of work's hash and sums them when the row is read. A read stays O(1), with a constant 16.
5. **Reports read rows by identifier, or by a bounded range** of the identifier (at most `counters.maxRange`, 400 rows by default). The compiler warns (W1280) when a query of a type whose commands are all blind writes searches it without a bounded range.

## 3. Kinds that keep their state in memory

A kind that runs a shard's commands one by one in memory has no row locks, so a hot counter costs an O(1) increment in place. Two rules matter there:

- **The counter must be in the shard of the events it counts.** A reaction into another shard runs after commit, outside the transaction. `reasonrd check --config` warns when an ACL reaction that calls a blind write crosses a shard boundary.
- **Blind writes** still let such a kind skip loading an evicted counter just to increment it.

## 4. Decisions

| # | Decision |
|---|---|
| 1 | A counter is an ordinary aggregate; there is no `rollup` |
| 2 | Commutativity and blind writes are inferred by the compiler, never declared |
| 3 | Sharding a hot row is configuration |

## 5. Stages

| Stage | Content | Done when |
|---|---|---|
| C1 | Compiler: the inference, schema and IR marks, W1280 | Golden files |
| C2 | Engine: blind writes in the kernel (no load), increments in the memory adapter and in the port (`port.Store.Increment`), PostgreSQL increments with upserts, sharded rows, the check warning | Conformance: concurrent blind writes to one row from 64 workers give the exact sums |

## 6. Tests

- **Inference**: positive and negative cases (a read, a `max`, a non-numeric field).
- **Conformance**: concurrency and sharding on memory and PostgreSQL.
- **Load**: a command that increments a city-day row, 64 workers on PostgreSQL. Throughput is within 20% of a command without the counter.
