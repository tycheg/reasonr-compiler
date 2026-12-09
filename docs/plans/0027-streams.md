# Plan: streams — live queries over a change feed, notifications to a role, fan-out

| | |
|---|---|
| **Basis** | [Roadmap](../roadmap.md), item 37. The author's requirements of 2026-11-29 for the pilot (Fareline):<ul><li>a dispatch board, a call queue, a map and a driver's offer update live for tens of staff and a thousand drivers per company;</li><li>this works at scale without requiring Redis or NATS;</li><li>an announcement reaches every offline driver;</li><li>a fan-out works at scale.</li></ul> |
| **Status** | Approved 2026-11-29; [progress](0027-streams-progress.md) |
| **Syntax** | Plan [0025](0025-syntax.md) |
| **Branch** | `pilot-features` |

---

## 1. Live queries

1. **A live binding.** A layout binds a query with `live: true`: `Table(Ride.Active(city: city), live: true)`. The UI subscribes, and the engine pushes a fresh result when the query's data changes. Commands do not assemble messages for the UI. The app API, the public API and MCP get the same subscription: `GET /api/{Type}/{Query}?…` with `Accept: text/event-stream`, or the WebSocket of RFC §31.3 with a `subscribe` message.
2. **Read sets.** When the engine runs a query, it records what the query read:
   - the types searched, with the equality and range conditions of each search;
   - the records read by identifier;
   - the queries of other types it called, with their own read sets.

   A read set is a list of **keys**: a tenant, a type, and either an identifier or a condition over indexed fields.
3. **Change keys.** After a commit, the engine derives the change keys of the unit of work from its effects, not from the model:
   - the tenant;
   - the type;
   - the identifier;
   - the values of the indexed fields of each record written, with the old values when they changed.

   A change matches a read set key when the identifiers are equal, or when the old or new values satisfy the key's condition.
4. **Gateways.** Subscriptions live on **gateway** processes: `reasonrd gateway`, or `reasonrd` itself in a one-process setup.
   - A gateway keeps the subscribed queries with their parameters, the actor and their read sets, and reads the change feed (§2).
   - On a match, it reruns the query, with a debounce (`gateway.debounce`, 100 ms by default) and coalescing per query, parameters and actor scope. Many subscribers to the same board share one rerun.
   - It pushes the result, or for a page the changed rows and totals.
5. **Delivery.** Delivery is at most once and carries the feed position. A reconnecting client sends its last position and gets the current result. Nothing is buffered beyond the latest result.
6. **Limits:** subscriptions per connection and per tenant, and reruns per second per gateway. An over-limit subscription degrades to polling at `gateway.poll` (5 s).

## 2. The change feed port

Every engine kind already has the committed effect stream: the projection dispatcher and the outbox read it (RFC §31). The change feed reads the same stream, so **no broker is required**.

| Adapter | How | For |
|---|---|---|
| `memory` | In process | One `reasonrd`, tests |
| `postgres` | The gateway reads the effect stream of the main store by position. A `LISTEN/NOTIFY` on the commit channel wakes it, so there is no polling, and the read is one indexed range per batch | The stateless kind; tens of gateways |
| `kafka` | The effect stream is published to a topic, and gateways consume it | Many gateways, other regions |
| the kind's own | A kind that keeps its state in memory may stream committed entries to the gateways that connect to it | That kind's plan |

The port is `port.ChangeFeed`:

- `Subscribe(ctx, from Position) (<-chan ChangeBatch, error)`;
- a `ChangeBatch` is a position and the change keys of one or more units of work.

The change keys are computed once, when the effects are written, and stored with the stream entry, so a gateway does not decode effects. Redis and NATS adapters are possible later and not needed.

```yaml
# engine.yaml
changes: { type: postgres }                    # memory | postgres | kafka | a kind's own; the kind's default
gateway: { listen: ":8081", debounce: 100ms, poll: 5s }
```

## 3. Notifications to a role

A notification may be addressed to a role: `newBooking(rideId: id, to: role(dispatcher))`.

- It is delivered to every connected user of the role in the tenant, over the same gateways.
- The change feed carries it as an entry of its own.
- Like any notification it is not stored (RFC §13). A user who is not connected does not get it.
- In tests, `notification(newBooking(rideId: r1), to: role(dispatcher))` checks it.

## 4. Fan-out

`fanout(over: Unit.Offline(base: base), run: deliverAnnouncement(announcementId: id))` in a command:

1. **The arguments.** `over` is a call of a public or private query of the target type that returns a list or a page, and `run` is a private command of that type. Each result row must carry the record's identifier: a `select` whose value object has an `id` field of the type's identifier.
2. **When it runs.** It is recorded in the unit of work and starts after commit. It returns a `Fanout.Id`, which may be kept in a field.
3. **How it runs.** The engine pages the query by its index and runs the command on each row, each in its own unit of work, at least once with the key `(fanout id, row id)`.
   - **Partitioned.** The query is split by ranges of the index key; partitions run in parallel on any engine process, each under a lease.
   - **Resumable.** Each partition's cursor is stored, so after a crash it continues from the cursor.
   - **Back pressure.** A rate per tenant (`fanout.rate`, 1,000 units of work per second by default), and a priority below interactive commands.
4. **Progress.** Progress comes back to the calling aggregate as the built-in command `fanoutProgress(id, done, failed)`, if it declares one. A row whose command fails goes to the dead letter with its errors, and the fan-out continues.
5. **Cancelling.** `cancel(fanoutId)` stops it at the next row.
6. **Tests.** On `memory` a fan-out runs inside the step's cascade, so `then` sees its effects.

## 5. Decisions

| # | Decision |
|---|---|
| 1 | Live updates are reruns of queries matched by read sets, not messages written by commands |
| 2 | The change feed reads the engine's own committed effect stream; no broker is required |
| 3 | Gateways are stateless and scale out; a reconnect gets the current result |
| 4 | A fan-out is a set of units of work after commit, partitioned and resumable, with a key per row |

## 6. Stages

| Stage | Content | Done when |
|---|---|---|
| L1 | Compiler: `live:` in layouts, `to: role(r)`, `fanout`, `Fanout.Id`, `cancel(fanout)`, `fanoutProgress`; checks | Sema golden files |
| L2 | Engine: read sets in the interpreter's query execution, change keys at commit, `port.ChangeFeed` with the memory adapter, the gateway mode with subscriptions over SSE and WebSocket, debounce, limits; role notifications; fan-out runner with leases, cursors and the dead letter | Engine tests: a subscribed query reruns on a matching change and only then; fan-out resumes after a crash |
| L3 | Adapters: the `postgres` change feed with `LISTEN/NOTIFY`; the `kafka` feed; fan-out leases in PostgreSQL | Conformance of the change feed port on memory, PostgreSQL and Kafka |
| L4 | Web: live bindings with reconnects and row diffs; role notifications as toasts | UI tests: a second browser sees a change without a refresh |

## 7. Tests

- **Read set matching**: a change to an unrelated record does not rerun a query; a record moving out of a filter does.
- **Load**: 1,000 subscribers to one board and 100 commits per second. Reruns coalesce to at most 10 per second per gateway, and pushes stay under 200 ms.
- **Fan-out**: 100,000 rows in partitions; a crash in the middle; every row runs exactly once by key.
- **The taxi example**: the dispatcher board is live.
