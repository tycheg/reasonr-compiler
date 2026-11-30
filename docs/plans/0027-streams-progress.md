# Plan 0027: progress

| Stage | State |
|---|---|
| L1 | Partly done 2026-11-30. Done: `to: role(r)` on a notification and in a test's `notification(…, to: role(r))`, RFC §13 item 5; and `live: true` on `Table`, `List` and `Card` (`std/ui.rr`). The taxi dispatch board is live. Not done: `fanout`, `Fanout.Id`, `cancel(fanout)`, `fanoutProgress` |
| L2 | Partly done. Role notifications are addressed to the role's name. The app API's WebSocket and long polling subscribe a caller to its actor and to each of its roles; a caller with roles and no actor may subscribe too. The hubs deliver by the recipient's value, so no hub change was needed. Engine test model: `testdata/rolenotes`. Live screens, in a simpler form than §1:
- after a unit of work that changes records, the kernel sends the tenant a change signal with the position through the notification hub;
- a client that asks for it (`/api/ws?changes=1`, long polling with `changes=1`) gets `{"change": position}`;
- the web runtime rereads a live screen at most once a second, with `after` set to the latest position.

Not done: read sets and change keys, so every change rereads every live screen of the tenant; also `port.ChangeFeed`, gateways, the fan-out runner |
| L3 | Not started |
| L4 | Partly done: live screens reread on change signals (runtime test "rereads a live screen after a change signal"); role notifications reach the shell as messages. Row diffs are not done |
