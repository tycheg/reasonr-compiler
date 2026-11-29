# Plan: access — scopes and configurable roles

| | |
|---|---|
| **Basis** | [Roadmap](../roadmap.md), item 37. The author's requirements of 2026-11-29 for the pilot (Fareline):<ul><li>attribute-based access that is computed very fast;</li><li>a restriction reads the actor and, by identifier, other records without exposing their fields;</li><li>in the end it reduces to an expression over those values, joined to a search's `where` with `and`;</li><li>several restrictions apply to a user and to a role;</li><li>extensions may add them;</li><li>roles are configurable at runtime for chosen actors only (employees), with the visibility of screen parts and the availability of commands and queries;</li><li>a command runs in 1–10 µs.</li></ul> |
| **Status** | Approved 2026-11-29; [progress](0029-access-progress.md) |
| **Syntax** | Plan [0025](0025-syntax.md) |
| **Branch** | `pilot-features` |

---

## 1. Scopes

A **scope** is a top-level declaration of a bounded context. It names the actor it applies to and the type it restricts, an aggregate, an actor or a projection of the same context:

```rr
## Drivers of the employee's bases, from their own base and their roles
scope EmployeeDrivers(me Employee) Driver
  let s = staffBases(employee: me)          # an ACL query (plan 0026) of this context
  if s.all
    return true
  return base in s.bases

## A member sees only the rides of their account
@default
scope OwnAccount(me Member) Ride
  let m = memberAccount(member: me)
  return account == m.account
```

### 1.1. The body

1. It is pure, like a query: `let`, `if`, `for` over a set or a list, `return`.
2. **It reads only by identifier**:
   - `[x]` of its own context's types;
   - private and public queries of its context, and ACL queries of other contexts.

   No search, `[Type]` or `.where()` (E1250), directly or through a query it calls. The compiler follows the calls.
3. **A private query is how a record answers a scope without exposing its fields.** `Employee.access(employeeId: me)` returns a value object with only what scopes need. A lowercase query is already callable only from other queries; now it is callable from scopes and `prepare` too.
4. **The engine limits the reads** of one body to `access.scopeReads` (64 by default). When more would be needed, the source should keep the answer materialized, such as an employee's effective bases kept up to date by the unit of work that changes a role.

### 1.2. The result: a filter

The body returns a **filter**: an expression of type `bool`.

- Its bare names are fields of the restricted type.
- Every other value is a constant computed by the body: `base in s.bases`, `account == m.account`, `true`, `false`.
- It may use `&&`, `||`, `!`, comparisons, `in` and `!in` over fields of the type (E1251 otherwise).
- The compiler warns (W1240, plan 0026) when a filter's fields are covered by no index.

### 1.3. Where it applies

| Where | How |
|---|---|
| A search on the type (`[Driver].where(…)`) in any query | The filter is joined with the search's `where` by `&&`, so the database applies it |
| `[id]` of the type in a query or a scope | `none` for a record outside the filter |
| A command on the aggregate | The filter is evaluated against the aggregate's fields before the body; false gives `forbidden` |
| A create command | It is evaluated against the fields after the command's events; false cancels it with `forbidden` |
| Projections | As searches and `[id]` |
| ACL reactions, timers, migrations, fakes | Not applied: there is no caller |

### 1.4. Combining

- **`@default` scopes** for an actor type apply to every caller of that type, joined with `&&`. Each is a limit.
- **The other scopes are granted**: by a configurable role (§2) or to one actor. A caller's granted scopes for a type are joined with `||`, because each shows more. The result is joined with the defaults by `&&`.
- If a type has granted scopes for the caller's actor type and the caller has none of them, the filter is `false`.
- A type with no scopes for the caller's actor type is not restricted.
- A caller with a role only (no actor) is not restricted by scopes.

### 1.5. Where it runs: the admission phase

A unit of work never reads (plan 0026).

1. **The body runs in the admission phase**, before the unit of work, as `prepare` does. The engine caches the filter's constants per actor and scope, keyed by the versions of the records the body read, and the change feed (plan 0027) invalidates them. In the steady state admission reads nothing.
2. **The unit of work evaluates only the filter.** The constants travel in the unit of work input (`Scopes`, RFC §30.3), are journaled with it, and the filter is a few comparisons over the aggregate's fields.
3. **Freshness.** The constants are a snapshot at admission, like an access token's claims. The filter is checked against the aggregate's current state.

### 1.6. Extensions and modules

An extension may add scopes, including `@default` ones, which is how a customer adds its own restriction. A module may declare scopes for its own types.

## 2. Configurable roles

1. **An actor opts in:** `@configurable actor Employee`. Only such actors get roles as data. Others keep static roles and the access in parentheses.
2. **Permissions.** Each public command, query and screen part that the actor's access admits becomes a **permission**, named by its path:
   - `Drivers.Driver.Suspend`;
   - `Booking.Ride.Active`;
   - `Office.Board.Actions`, for an app, a screen and a part.

   A context may name groups: `permissions(DriverAdmin, [Driver.Suspend, Driver.Reinstate])`. The built-in enumeration `Permission` lists them. The set is part of the API contract, so removing one is a breaking change (plan 0012).
3. **The standard module's traits** (plan 0030):
   - `aggregate Role(std.Role)` gives a role `name`, `permissions set<Permission>` and `scopes set<Scope>`, with the commands `Grant`, `Revoke`, `GrantScope` and `RevokeScope`. `Scope` is the built-in enumeration of the context's granted scopes.
   - `actor Employee(std.HasRoles)` gives the actor `roles set<Role.Id>`, its own `scopes set<Scope>`, and the commands to assign them.

   A role's own fields, such as its bases, are what the scopes read.
4. **The check:**
   - For a configurable actor, a call is allowed when the access in parentheses passes **and** the permission is in the actor's effective set. The effective set is the union of the roles' permissions.
   - The engine keeps the effective permissions and scopes per actor, updated in the unit of work that changes a role or an assignment. A check is one set lookup at admission.
5. **The UI.** The app API returns the caller's permissions. The runtime hides screen parts and actions without the permission, and the menu shows only the screens with a permitted query.
6. **Tests.** `.as(e1, role: dispatcher)` gives an actor a role written in `given`. Then:
   - on `api`, a call without the permission gives `forbidden`;
   - on `web`, the action is absent.

## 3. Decisions

| # | Decision |
|---|---|
| 1 | A scope is a top-level declaration of an actor and a type; it reads by identifier only and returns a filter |
| 2 | Defaults join with `&&`; granted scopes join with `\|\|`, then with the defaults by `&&` |
| 3 | Bodies run at admission and are cached; the unit of work evaluates only the filter |
| 4 | Configurable roles are data built on standard traits; permissions are generated from the model and are part of the contract |

## 4. Stages

| Stage | Content | Done when |
|---|---|---|
| A1 | Compiler: `scope`, `@default`, the body checks (E1250, E1251), the filter's lowering to a parameterized search condition and a command check; `@configurable`, `Permission`, `Scope`, `permissions(…)`; the contract | Sema golden files; the taxi example restricts the admin board by a scope |
| A2 | Engine: admission runs scope bodies with a cache invalidated by the change feed; the unit of work input `Scopes`; filters joined to searches on memory and in the port (`port.Search` gets the scope condition); command checks; effective permissions | Engine tests on memory; conformance of scoped searches on PostgreSQL and MongoDB |
| A3 | Web: the caller's permissions in the app API, hidden parts and actions, the menu | UI tests with roles |

## 5. Tests

- **Scopes**:
  - a default and two grants;
  - no grant gives nothing;
  - a command on a record out of scope gives `forbidden`;
  - `[id]` out of scope gives `none`;
  - a scope added by an extension.
- **Performance**: a command with a scope runs within 1 µs of the same command without one, on memory, with the cache warm.
- **Roles**: a role made in `given` grants and revokes a command, a query, a screen part and a scope.
