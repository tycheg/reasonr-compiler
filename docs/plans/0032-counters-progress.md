# Plan 0032: progress

Not started, deferred on 2026-11-30.

Counters already work as ordinary aggregates. An ACL reaction adds to a counter aggregate in the unit of work of the business command, at O(1), with no aggregation in the database. What the plan adds is an optimization for a hot row on the stateless kind: blind writes that skip the load and the version check. That needs increments in the unit of work's entity changes and in every store's commit:
- memory;
- PostgreSQL, over the `jsonb` state;
- MongoDB;
- the kind that keeps its state in memory.

On that last kind, hot counters are already cheap.
