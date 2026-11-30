# Plan 0027: progress

| Stage | State |
|---|---|
| L1 | Partly done 2026-11-30. Done: `to: role(r)` on a notification and in a test's `notification(…, to: role(r))`, RFC §13 item 5; and `live: true` on `Table`, `List` and `Card` (`std/ui.rr`). The taxi dispatch board is live. `fanout(over:, run:)` is done as a lowering (`internal/module/fanout.go`, RFC §15.8, E1280), with no engine change:
- the statement sets a timer of a generated step command of the calling type;
- the step reads a page of 100 rows in its `prepare` and calls a generated arm command on each row's record, then sets a timer of itself for the next page;
- the arm sets a timer of the run command, so each row runs in its own unit of work, in parallel, and a crash resumes from the stored timers.

Engine test model: `testdata/fanout`, 150 records over two pages. Two additions came with it: the built-in `pageRequest(size:, cursor:)`, and W1004 no longer warns about a loop over a page's items, which its size bounds.

Runs are done 2026-12-01: `let r = fanout(…)` gives the run's `Fanout.Id` (a string), `cancelFanout(r)` stops it before its next page, and a type's `fanoutProgress(fanoutId, done, failed)` hears of each page. The type keeps the running run's id in a generated field, and a step of another run returns. Not done: the rate per tenant; a failed row is a failed timer, which the timers' dead letter keeps |
| L2 | Partly done. Role notifications are addressed to the role's name. The app API's WebSocket and long polling subscribe a caller to its actor and to each of its roles; a caller with roles and no actor may subscribe too. The hubs deliver by the recipient's value, so no hub change was needed. Engine test model: `testdata/rolenotes`. Live screens, in a simpler form than §1:
- after a unit of work that changes records, the kernel sends the tenant a change signal with the position through the notification hub;
- a client that asks for it (`/api/ws?changes=1`, long polling with `changes=1`) gets `{"change": position}`;
- the web runtime rereads a live screen at most once a second, with `after` set to the latest position.

Read sets are done by type:
- the compiler gives each public query its read set in the schema (`MethodInfo.Reads`): the stored types it searches, loads or reads the history of, through the queries it calls;
- a change signal names the changed types (`{"change": N, "types": […]}`);
- the screen data carries the union of its live nodes' read sets (`reads`), and the runtime rereads a screen only when a changed type is among them.

A change of any record of a type rereads every screen that reads the type: the keys are types, not records. `port.ChangeFeed` is done 2026-11-30 over the notification hub: `Changes(ctx)` delivers each committed unit's changed types, those of other instances through the hub's link. The kernel's admission cache follows it (plan 0029). Live queries are done 2026-12-01: `GET /api/{Type}/{Query}` with `Accept: text/event-stream` streams the result and reruns it when the change feed brings a change of a type the query reads (engine `httpapi/live.go`); subscribers of one query, arguments and caller share a debounced rerun, and beyond `ingress[].live.max` a subscription polls. Engine test `TestLive`. Not done: a separate `reasonrd gateway` process, row diffs of a page |
| L3 | Not started |
| L4 | Partly done: live screens reread on change signals (runtime test "rereads a live screen after a change signal"); role notifications reach the shell as messages. Row diffs are not done |

## Deviations

- **`cancelFanout`, not `cancel`.** `cancel(timer)` cancels a timer, and the lowering runs before types are known, so cancelling a fan-out has its own name. `Fanout.Id` is a string.
- **`done` counts the rows started**, not the rows whose command finished: each row runs in its own unit of work later.
- **Every HTTP ingress is a gateway.** Live queries are served by the instances that serve the API, which the change feed reaches; there is no separate `reasonrd gateway` process, and the settings are `ingress[].live`, not a `gateway` section.
