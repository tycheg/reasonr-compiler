# Plan 0028: progress

| Part | State |
|---|---|
| Time zones | Done 2026-11-29. Added the `zone` type and the literals `zone"America/Chicago"` and `time"15:04"`. Functions: `dateIn`, `timeIn`, `weekdayIn`, `hourIn`, `date.at` (a gap moves forward, an overlap takes the first instant), `addMonths`, `month`, `weekday`. The zone database is embedded. Zone input is checked in the codec (`Type.Format: zone`) and in the VM's argument rules (`zone`). Engine test model: `testdata/zones` |
| History | Done 2026-11-30. `history(id, pageReq)` returns `page<Row>` and `history(id, n)` returns `list<Row>`, in a query of the aggregate's own type; E1275, E1276; RFC §15.2. Engine: the optional `reasonr.HistoryEnv` with `kind.History`; the memory store reads the events each row keeps; `port.EventHistory` reads `ev_events` by `ev_events_entity` on PostgreSQL. Covered by the port conformance (`RunEvents`) and the engine test model `testdata/history` |
| Files | Partly done 2026-11-30, see the list below. Not done: `@file(kind, max:)` limits, links signed with an expiry, the TTL sweeper and removal with the last reference, personal files encrypted with the subject's key, the S3 adapter, the web primitives |

## Deviations

1. **Weekdays are numbers.** They are ISO numbers, 1 for Monday to 7 for Sunday, not a built-in enum `Weekday`. A built-in enum would need a schema type in every model.
2. **The default zone is held as an empty name.** The schema default is `UTC`, and the functions read `""` as UTC.
3. **A history row is a model value type.** It is not a built-in `HistoryRow`. The engine fills its fields by name: `name` (not `event`, a reserved word), `at` and `args`.
4. **Fields not done:** `by` (the caller) and `text`. The caller is not carried through the outbox into the event log yet; until then a model that needs it passes the actor as an event argument.
5. **Personal arguments always read as empty.** The event log keeps them sealed and does not decrypt them on reading, even before `forget`.
6. **Only the aggregate's own events.** Events of inner entities are not included.
7. **No history on MongoDB yet.** It has no `port.EventHistory`, so a history query fails there with an error.

## Files: what is done

- The type `file` is a string `id|media|size|name` at run time (`model.File`, `Format: file`), with the properties `id`, `name`, `media` and `size`; in tests, `file(name:, media:, size:)`.
- The API:
  - `POST /api/files` uploads and gives the token;
  - a query's file is the object `{id, name, media, size}`;
  - `GET /api/files/{id}` serves the content to an authenticated caller of the tenant.
- The kernel checks a command's file arguments against `kind.FileStore` and replaces their metadata with the stored ones. The store is in memory, or in a directory set by `files:` in `engine.yaml`.
- Engine tests:
  - `TestFiles`: upload, a forged size, an unknown file, download;
  - `TestStores`: memory and a directory, path traversal;
  - the test model `testdata/files`.

## Files: access (2026-12-04)

The deviation is closed: a file is read by the link a query gave, not by its id.

- A query's file is `{id, name, media, size, url}`. `url` is `/api/files/{id}?tenant=…&t=<expiry>.<mac>`, signed by the engine (package `internal/filelink`, HMAC-SHA256 over the tenant, the id and the expiry, an hour by default) with a key of `integrations.auth`, so every process of a deployment checks it; without that key, a random key of the process. The codecs write it through `FileURL` (`codec.Options`, `jsonv.Codec`) for a response to a tenant.
- `GET /api/files/{id}` serves the content only with a valid link, credentials or not: an `<img>` loads it, and the scopes and permissions of the query decide who reads a file.
- `kind.FileStore` keeps who uploaded a file (`kind.FileOwner`: the subject and the roles). A command takes a file the caller uploaded, or a shown one passed back as `id~signature` (`model.FileSigned`): the JSON decoder adds the signature of a file object's `url`, and the web runtime's `fileToken` does the same. Another caller's upload by its token is `invalidArgument(path, "file")`.
- The store marks a file a command took (`Attach`); the api role sweeps every hour the uploads no command took within a day (`Sweep`).
- Engine tests: `TestFiles` (the link, a download by id refused, another caller's upload refused, a shown file passed back), `TestStores` (owner, attach, sweep), `TestLinks`; compiler: `jsonv.TestFiles` (the link written, its signature read back).

Personal files (`@personal file`, encrypted with the subject's key and gone with `forget`) wait for T5, when call recordings come.
