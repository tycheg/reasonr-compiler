# Plan 0030: progress

| Stage | State |
|---|---|
| X1 | Traits done 2026-11-30: `trait Name[<T>][(Traits)]`, inclusion `aggregate X(A, B<C>)` on aggregates and actors, generic traits, `Self`, nested traits, rules overridden by the type, E1261, RFC §15.4. `reasonr explain` shows the expanded type. Native modules are done 2026-11-30, RFC §15.7:
- `native Name` with functions over the existing types, called by named arguments; E1260 in an event;
- a native call lowers to an intrinsic site named by the function (`Func = NoFunc`), and the VM calls the body from `reasonr.RegisterNative`;
- the schema lists the declared natives (`Schema.Natives`), and `reasonrd` refuses to start with one that is not linked.

Native types are done 2026-11-30: `type Cell` in a native declaration is the opaque type `H3.Cell`, a string at run time with the format `native:H3.Cell`. It compares, indexes and searches by `in` like any value, does not mix with `string`, and the API checks its canonical string by the module's registered check. The schema lists the native types (`Schema.NativeTypes`) |
| X2 | Done 2026-11-30 except the memory hash plan: the registry, the start check, and linking a module's package as a manifest plugin or a binary plugin, since a native package registers itself in `init`. The engine no longer links a `Geo` of its own: `internal/natives/geo` and its geohashes are removed. Engine test model: `testdata/natives`, whose native module `Grid` the test registers. Not done: the memory hash plan, which the configuration of plan 0026 names |
| X3 | Done 2026-11-30 as local repositories, not yet on GitHub: `reasonr-h3` wraps `github.com/uber/h3-go/v4` v4.6.0 with cgo (cells, rings, parents, children, polygon to cells, centers, resolution, grid distance), and `reasonr-geo` gives distances, bearings, containment and areas in Go. Each has a test project that runs on `reasonrd` with its package linked. 2026-12-08: both moved into the pilot's repository `pilot-geo` (the native modules `Earth`, formerly `Geo`, and `H3`), and the standard `reasonrd` no longer links H3. The standard traits `std.Role` and `std.HasRoles` are in the compiler's `std` (plan 0029) |

## How traits expand

`internal/module/traits.go` expands traits before scopes and machines. For each including type, it takes the trait's member source text and substitutes `Self` and the type parameters as whole identifiers, outside strings and comments. It then parses the result as a generated file (`<file>#<Type> traits.rr`) in the type's bounded context. Each type gets its own copy of the members, so the type checker and the lowering see ordinary members.

## Deviations

1. **Scopes and screens in traits are not supported yet.** A trait holds members of a type, including machines.
2. **The standard traits are not written yet.** `Archivable`, `Named`, `Catalog`, `std.Role` and `std.HasRoles` are planned in the compiler's `std` like `std/ui.rr`, not in a separate `reasonr-std` repository.
3. **A diagnostic inside an included member points to the generated file.** That file names the type and its traits, not the trait's own position.
