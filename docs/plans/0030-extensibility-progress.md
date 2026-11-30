# Plan 0030: progress

| Stage | State |
|---|---|
| X1 | Traits done 2026-11-30: `trait Name[<T>][(Traits)]`, inclusion `aggregate X(A, B<C>)` on aggregates and actors, generic traits, `Self`, nested traits, rules overridden by the type, E1261, RFC §15.4. `reasonr explain` shows the expanded type. Native declarations are not started |
| X2 | Not started (natives) |
| X3 | Not started: `reasonr-h3`, `reasonr-geo` and the standard traits |

## How traits expand

`internal/module/traits.go` expands traits before scopes and machines. For each including type, it takes the trait's member source text and substitutes `Self` and the type parameters as whole identifiers, outside strings and comments. It then parses the result as a generated file (`<file>#<Type> traits.rr`) in the type's bounded context. Each type gets its own copy of the members, so the type checker and the lowering see ordinary members.

## Deviations

1. **Scopes and screens in traits are not supported yet.** A trait holds members of a type, including machines.
2. **The standard traits are not written yet.** `Archivable`, `Named`, `Catalog`, `std.Role` and `std.HasRoles` are planned in the compiler's `std` like `std/ui.rr`, not in a separate `reasonr-std` repository.
3. **A diagnostic inside an included member points to the generated file.** That file names the type and its traits, not the trait's own position.
