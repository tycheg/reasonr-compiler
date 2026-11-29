# Plan: aggregate history, time zones and files

| | |
|---|---|
| **Basis** | [Roadmap](../roadmap.md), item 36. The author's requirements of 2026-11-29 for the pilot (Fareline): a dispatcher sees who assigned, cancelled or changed a ride; regions have time zones, and days, working hours and schedules are local; driver documents and call recordings are files |
| **Status** | Approved 2026-11-29; [progress](0028-history-time-files-progress.md) |
| **Syntax** | Plan [0025](0025-syntax.md) |
| **Branch** | `pilot-features` |

---

## 1. Aggregate history

`history(id)` in a query of the aggregate's own type is a search over the aggregate's events, newest first:

```rr
query(Employee) History(rideId Ride.Id, pageReq PageRequest) page<HistoryRow>
  return history(rideId)
    .page(pageReq)
    .select(HistoryRow(event: event, at: at, by: caller, args: args))
```

1. **The record.** It has these fields:
   - `event string`: the event's name, with the inner entity for its events (`Offer.closed`);
   - `at timestamp`: the unit of work's `now`;
   - `caller Caller`: the actor's type and identifier, or the role, or `timer`, `system(name)` or `migration`;
   - `args map<string, string>`: the arguments printed as `string(x)` prints them;
   - `text string`: the event's text from the texts files for the caller's language, with the arguments substituted (RFC §22.11), or the name when there is no text.
2. **Filters**: `.where(event in [...])`, and `.where(at >= from)` as a range.
3. **Personal arguments.** After `forget`, personal arguments read as `none` and print as empty.
4. **Storage.** The engine keeps the history it already stores, the event log of the aggregate. The kind decides how. The stateless kind reads the event log table by aggregate, and the memory adapter keeps it per aggregate.
5. **In the UI**, `Timeline(Ride.History(rideId: id))` in the standard catalog.

## 2. Time zones

1. **The type `zone`**: an IANA time zone name, checked on input (`invalidArgument`). Its literal is `zone"America/Chicago"`, and its default is `zone"UTC"`.
2. **Functions:**
   - `at.dateIn(z) date`, `at.timeIn(z) time`, `at.weekdayIn(z) Weekday`, `at.hourIn(z) int`;
   - `date.at(t time, z zone) timestamp`, with the usual rules at a transition: a gap moves forward, an overlap takes the first;
   - `date.addMonths(n)`, `date.month` (the first day of the month), `date.weekday`.
3. **The built-in enum `Weekday`**: `monday` … `sunday`.
4. **Determinism.** The zone database is the one built into the engine binary (Go's embedded tzdata), versioned with the engine. A unit of work's results depend only on it.
5. **The UI** shows a `timestamp` in the zone a node names (`DateTime(at, zone: zone)`) or in the viewer's browser zone.

## 3. Files

1. **The type `file`**: a value with `id`, `name string`, `media string`, `size bigint`. A field or parameter limits it with an annotation: `@file(image, max: 10MB)`. The kinds are:
   - `image`: JPEG, PNG and WebP;
   - `document`: PDF;
   - `audio`: MP3, WAV and Ogg;
   - `any`.

   `@personal` on a file encrypts its content with the subject's key, and `forget` makes it unreadable.
2. **Uploading.** A client uploads with `POST /files` (multipart, the app API and the public API) and gets a token. A command takes the token as a `file` argument. The engine checks the token (signed, short-lived, for this tenant and caller), the kind, the size and the media type, and the file becomes the command's.
   - A file that no command takes within `files.ttl` (24 h) is removed.
   - A file is removed with the last field that refers to it, and with the tenant.
3. **Reading.** A query returns `file`, and the API gives it as `{name, media, size, url}`. The `url` is short-lived and signed (`files.linkTtl`, 10 min).
4. **The port `files`** stores the content: `Put`, `Get`, `Delete`, `Link`. It has a `filesystem` adapter and an `s3` adapter (S3, MinIO, R2). Personal files are encrypted before `Put` with the subject's data key from the `kms` port.
5. **Integrations.** An integration service uploads with its JWT and passes the token in its answer command, for example a call recording.
6. **Tests.** A test makes a file with `file(name: "license.jpg", media: "image/jpeg", size: 1000)`. On `memory`, a test file needs no content.
7. **The UI**: `FileInput`, `Gallery` and `AudioPlayer` in the standard catalog.

## 4. Decisions

| # | Decision |
|---|---|
| 1 | History is a built-in search over the event log, not a projection the model writes |
| 2 | Time zones use the zone database built into the engine; a zone value is an IANA name |
| 3 | A file is a value carried by commands; its content is in the `files` port; a command takes an upload token, never bytes |

## 5. Stages

| Stage | Content | Done when |
|---|---|---|
| H1 | Compiler: `history`, `HistoryRow`, `Caller`; `zone`, the functions, `Weekday`; `file`, `@file`, the checks | Sema golden files; the bank example shows an account's history |
| H2 | Engine: history over the event log on memory and PostgreSQL, texts; time functions in the interpreter; the `files` port with filesystem and S3 adapters, upload tokens, links, the TTL sweeper, encryption of personal files | Engine and conformance tests |
| H3 | Web: `Timeline`, `DateTime` with a zone, `FileInput`, `Gallery`, `AudioPlayer` | UI tests |

## 6. Tests

- **History**: every caller kind; an inner entity's events; after `forget`.
- **Time zones**: around both daylight saving transitions in `America/Chicago`; `weekdayIn` across midnight.
- **Files**:
  - an upload taken by a command;
  - a token reused by another tenant, or after expiry, is rejected;
  - a personal file is unreadable after `forget`;
  - S3 against MinIO in Docker.
