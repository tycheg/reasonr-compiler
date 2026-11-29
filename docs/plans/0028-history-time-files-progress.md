# Plan 0028: progress

| Part | State |
|---|---|
| Time zones | Done 2026-11-29. Added the `zone` type and the literals `zone"America/Chicago"` and `time"15:04"`. Functions: `dateIn`, `timeIn`, `weekdayIn`, `hourIn`, `date.at` (a gap moves forward, an overlap takes the first instant), `addMonths`, `month`, `weekday`. The zone database is embedded. Zone input is checked in the codec (`Type.Format: zone`) and in the VM's argument rules (`zone`). Engine test model: `testdata/zones` |
| History | Not started. Design note: the rows are a model value type whose fields are a subset of `event`, `at`, `by`, `args`, `text`, and the engine reads them through an optional `port.EventHistory` |
| Files | Not started |

## Deviations

1. **Weekdays are numbers.** They are ISO numbers, 1 for Monday to 7 for Sunday, not a built-in enum `Weekday`. A built-in enum would need a schema type in every model.
2. **The default zone is held as an empty name.** The schema default is `UTC`, and the functions read `""` as UTC.
