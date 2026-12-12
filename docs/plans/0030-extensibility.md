# Plan: extensibility — native modules and traits

| | |
|---|---|
| **Basis** | [Roadmap](../roadmap.md), item 42. The author's requirements of 2026-11-29 for the pilot (Fareline):<ul><li>H3 indexes for positions, bookings and zones, searched in memory;</li><li>such specific things are added without changing the language;</li><li>a project or a module declares its own idioms instead of the language growing a construct for each.</li></ul> |
| **Status** | Approved 2026-11-29; [progress](0030-extensibility-progress.md) |
| **Syntax** | Plan [0025](0025-syntax.md) |
| **Branch** | `pilot-features` |

---

## 1. Native modules

A module (RFC §23.3) may contain **native code in Go** beside its ReasonR sources.

1. **The declaration.** A module declares the functions and types in ReasonR, and their bodies are in Go:

   ```rr
   # github.com/tycheg/reasonr-h3: src/h3.rr
   native H3
     ## An H3 cell
     type Cell
     ## The cell of a point at a resolution 0–15
     cell(point GeoPoint, res int) Cell
     ## The cells within k steps
     ring(cell Cell, k int) set<Cell>
     parent(cell Cell, res int) Cell
     cells(polygon list<GeoPoint>, res int) set<Cell>
   ```

   A native type is opaque: a value with equality, hashing and a canonical string, carried as a 64-bit integer or bytes. It may be a field, an index key, a parameter, or a set or map element.
2. **The Go side** lives in the module's `native/` directory:
   - a package that registers its functions with `runtime.RegisterNative("H3.cell", fn)`;
   - its types register with `runtime.RegisterNativeType("H3.Cell", codec)`;
   - the functions take and return interpreter values through the runtime package's value API (`reasonr-compiler/runtime`).
3. **Purity.** Native functions must be pure and deterministic.
   - They are allowed wherever the standard library is, except in events (E1260), as for rules.
   - They are versioned with the module, and a change of results is a new major version.
   - The compiler type-checks calls by the declaration; the engine checks at start that every declared native function is registered.
4. **Linking.**
   - A distribution's manifest names the module's `native` package (plan 0022), or `reasonr-build --host` builds it as a binary plugin (plan 0024).
   - The test runner and `reasonrd` link the native packages of the project's modules, or load their plugins. The compiler alone does not need them: `reasonr check` type-checks, and `reasonr test` runs in the platform image.
5. **Search** by a native type is an ordinary search: `.where(cell in H3.ring(cell: c, k: 2))` is an `in` over an index. The physical plan is the configuration's (plan 0026): `Dispatch.Unit.near: { using: hash }` is a hash index from a cell to the records, which the memory adapter and kinds that keep their state in memory answer from memory.
6. **The first modules**, in their own repositories:
   - `reasonr-h3`: cells, rings, parents, children, polygon to cells, a cell's center;
   - `reasonr-geo`: `distance`, `bearing`, `contains(polygon, point)`, `area`.

## 2. Traits

1. **A `trait`** is a named, optionally generic, part of an aggregate or actor. It may hold:
   - fields, indexes, commands, events, notifications, errors, queries and rules;
   - machines (plan 0031) and scopes (plan 0029);
   - screens with the trait's type as a parameter.
2. **Including traits.** `aggregate VehicleColor(Archivable, Named)` includes them in order, the way a class lists its bases; `actor Employee(std.HasRoles)` does the same for an actor.
3. **Generic traits.** `trait Catalog<Row>` takes type parameters, given at the inclusion: `aggregate VehicleColor(Catalog<ColorRow>)`. Inside a trait, `Self` is the including type and `Self.Id` its identifier.
4. **Overriding.** A trait may declare `rule`s with default bodies, and the including aggregate overrides them as an extension does (RFC §21.2). Members are not overridden otherwise: a name clash is an error (E1261).
5. **Where traits live.** In a bounded context, or in a module's context. A trait is used by its full name across contexts only through a module; within a project, a trait belongs to its context like a type.
6. **The standard traits**, in the module `github.com/tycheg/reasonr-std`:
   - `Archivable`: `archived`, `Archive`, `Restore`;
   - `Named`: `name`, `Rename`, a `byName` index;
   - `Catalog<Row>`: `Archivable` and `Named`, `List` and `Details`;
   - `std.Role` and `std.HasRoles` (plan 0029).
7. **Checks.**
   - `reasonr explain VehicleColor` prints the aggregate with its traits expanded.
   - The schema, the API contract and the bytecode see the expanded aggregate, so traits change no runtime.
   - Diagnostics inside an included member name both the trait's position and the inclusion.

```rr
trait Archivable
  archived bool

  command(admin) Archive()
    if archived
      alreadyArchived()
      return
    archivedSet(value: true)

  command(admin) Restore()
    archivedSet(value: false)

  event archivedSet(value bool)
    archived = value

  error alreadyArchived

aggregate VehicleColor(Archivable, Named)
  id uuid
```

## 3. Decisions

| # | Decision |
|---|---|
| 1 | Specific capabilities (H3, geometry) come as native modules: ReasonR declarations with Go bodies, pure, linked like adapters |
| 2 | Searching by native values is an ordinary `in` over an index; the hash plan is the configuration's |
| 3 | Traits expand at compile time; the runtime never sees them |
| 4 | The standard traits are a module, not language |
| 5 | `reasonr-h3` wraps `github.com/uber/h3-go` with cgo (the author, 2026-11-30); `reasonrd` is already built with cgo for plugins |

## 4. Stages

| Stage | Content | Done when |
|---|---|---|
| X1 | Compiler: `native` declarations, native types in the type system, codegen calls to natives, E1260; `trait`, inclusion, generics, `Self`, overriding rules, E1261, `explain` | Sema golden files; a test module with a native function |
| X2 | Runtime and engine: `RegisterNative`, native type codecs in the record codec and the indexes, the start check, linking through manifests and plugins; the memory adapter's hash plan | Engine tests with a native module; a binary plugin with a native module |
| X3 | Modules: `reasonr-h3` (over `github.com/uber/h3-go`, with cgo), `reasonr-geo`, `reasonr-std` | Their own tests; the taxi example uses `Catalog` |

## 5. Tests

- **Native modules**:
  - a call in a command, a query and an index key;
  - a call in an event is rejected;
  - a missing registration fails the start.
- **H3**: rings and cells against the reference values of H3; the nearest records by ring on memory and PostgreSQL.
- **Traits**:
  - expansion with a clash;
  - a generic trait;
  - an overridden rule;
  - the same bytecode as the hand-written aggregate.
