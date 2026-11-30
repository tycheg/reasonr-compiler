# Plan 0030: progress

| Stage | State |
|---|---|
| X1 | Traits done 2026-11-30: `trait Name[<T>][(Traits)]`, inclusion `aggregate X(A, B<C>)` on aggregates and actors, generic traits, `Self`, nested traits, rules overridden by the type, E1261, RFC §15.4. `reasonr explain` shows the expanded type. Native modules are done 2026-11-30, RFC §15.7:
- `native Name` with functions over the existing types, called by named arguments; E1260 in an event;
- a native call lowers to an intrinsic site named by the function (`Func = NoFunc`), and the VM calls the body from `reasonr.RegisterNative`;
- the schema lists the declared natives (`Schema.Natives`), and `reasonrd` refuses to start with one that is not linked.

Not done: native types (an opaque cell type) |
| X2 | Partly done: the registry and the start check. The standard module `Geo` (reasonr-engine `internal/natives/geo`) is linked into every engine through the kernel. Engine test model: `testdata/natives` (nearby drivers by cell). Not done: linking a module's own native package through manifests and plugins; the memory hash plan |
| X3 | Partly done: `Geo` with `distanceKm`, `cell` and `ring` over geohashes, not H3. H3 itself needs cgo or a port and is not done; nor are the standard traits |

## How traits expand

`internal/module/traits.go` expands traits before scopes and machines. For each including type, it takes the trait's member source text and substitutes `Self` and the type parameters as whole identifiers, outside strings and comments. It then parses the result as a generated file (`<file>#<Type> traits.rr`) in the type's bounded context. Each type gets its own copy of the members, so the type checker and the lowering see ordinary members.

## Deviations

1. **Scopes and screens in traits are not supported yet.** A trait holds members of a type, including machines.
2. **The standard traits are not written yet.** `Archivable`, `Named`, `Catalog`, `std.Role` and `std.HasRoles` are planned in the compiler's `std` like `std/ui.rr`, not in a separate `reasonr-std` repository.
3. **A diagnostic inside an included member points to the generated file.** That file names the type and its traits, not the trait's own position.
