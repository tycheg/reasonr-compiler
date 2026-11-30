# Plan 0027: progress

| Stage | State |
|---|---|
| L1 | Partly done 2026-11-30. Done: `to: role(r)` on a notification and in a test's `notification(…, to: role(r))`; RFC §13 item 5. Not done: `live:`, `fanout`, `Fanout.Id`, `cancel(fanout)`, `fanoutProgress` |
| L2 | Partly done. Role notifications are addressed to the role's name. The app API's WebSocket and long polling subscribe a caller to its actor and to each of its roles; a caller with roles and no actor may subscribe too. The hubs deliver by the recipient's value, so no hub change was needed. Engine test model: `testdata/rolenotes`. Not done: read sets, change keys, `port.ChangeFeed`, gateways, the fan-out runner |
| L3, L4 | Not started |
