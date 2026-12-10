## 6. Lexis and syntax

### 6.1. Rules

- Blocks are set by indentation. A new block opens with an indent of **exactly 2 spaces** more than its parent; it may close at any of the open levels. Tabs are forbidden.
- **Declarations have no colons.** A declaration starts with a keyword (`entity`, `command`, `event`, `query`…) or a field name, and the body follows below, indented.
- **A colon is used only to pass arguments:** `driverAssigned(driverId: driverId)`. The only exception is a map literal `["a": 1]`.
- A field or parameter is declared as `name Type`, with its marks as annotations in front of it: `driver Driver.Id?`, `(@personal phoneNumber string)` (§6.5).
- One statement per line. A long expression may wrap inside parentheses.
- `#` starts a comment to the end of the line. `##` is a doc comment for the next declaration; it goes to the documentation, `explain` and LSP hints. Interface texts — §22.11.

Why not real YAML: in YAML, expressions, conditions and loops become strings without types and without clear errors. ReasonR takes the visual structure of YAML, but its grammar is its own and strict (see [§28.2](09-compiler-engine.md#282-grammar-ebnf-abridged)).

### 6.2. Naming conventions

| What | Style | Example |
|---|---|---|
| Entities, actors, projections, value objects, enumerations, external systems, apps, screens, primitives | `PascalCase` | `Order`, `OrderMart`, `OrderCard` |
| **Public** commands and queries | `PascalCase` | `Cancel`, `MyOrders` |
| **Private** commands and queries | `camelCase` | `assignDriver`, `info` |
| Fields, parameters, events, notifications, errors, indexes, rules, roles, variables, enumeration values | `camelCase` | `driverAssigned`, `admin` |

The visibility of a command or query is set by the case of its first letter; there are no `public` and `private` modifiers. The compiler checks the naming style; a violation is an error.

### 6.3. Literals

| Type | Examples |
|---|---|
| Integers | `0`, `42`, `1_000_000` |
| Fractions (`decimal` or `float`, by context) | `10.50`, `0.3` |
| Strings | `"text"`, interpolation `"Order {orderId}"`; literal braces — `{{` and `}}`; escapes `\" \\ \n \t \u{…}` |
| Booleans | `true`, `false` |
| No value | `none` |
| Duration | `500ms`, `30s`, `5m`, `2h`, `1d` |
| Date and time | `date"2026-10-02"`, `timestamp"2026-10-02T12:00:00Z"` |
| List or set (by context) | `[a, b, c]`, `[]` |
| Map | `["a": 1, "b": 2]`, `[:]` |

### 6.4. Keywords

**Reserved** — cannot be names:

```
aggregate entity actor value enum projection external role app screen primitive texts migration test
extend command event notification error query rule request index
let if else for in while break continue return delete forget
none true false new
```

**Contextual** — keywords only in their position; elsewhere they are ordinary names:

```
id check on fake feature acl
after hasErrors now today me caller schedule cancel self all
given when then matches contains excludes clock exclude
default back binds part children params inputs screens field input
```

The logical operators are symbols (`&&`, `||`, `!`), so `and`, `or`, `not` and `is` are ordinary names.

For example, `page` is a method of a search (`.page(pageReq)`) and the type `page<T>`, but may be a field name. Built-in values (`id`, `now`, `me`…) cannot be redeclared as a field, parameter or variable.

### 6.5. Annotations

A mark of a declaration is an **annotation**: `@name` or `@name(arguments)`. It goes on the line above the declaration, or in front of a parameter or a short field on the same line. Several annotations may share a line. The language's own annotations are:

| Annotation | On | Meaning |
|---|---|---|
| `@personal`, `@personal(subject)` | fields, parameters | Personal data (§20) |
| `@was(oldName)` | fields, parameters, enum values, commands, queries | The old name for clients of earlier API versions (§31.3.1) |
| `@unique(error)` | indexes | A unique index and the error on a violation (§10.2) |
| `@create` | commands | A create command (§10.3) |
| `@title("…")` | apps, screens, commands, events, errors, notifications | The title (§22); of a command, an event, an error or a notification — its text for people with its parameters in braces (§14) |
| `@language(code)`, `@platforms(…)`, `@auto` | apps | The base language, the platforms, the automatic UI (§22.2) |
| `@feature(name, …)` | tests | Feature flags turned on in the test (§23.4) |

An annotation the declaration does not allow is error E0023. Modules and the engine adapters may declare their own annotations: they carry meaning only, and the engine configuration decides how they are built.

```rr
actor Customer
  id uuid
  @personal phone string?

  @unique(phoneTaken)
  index byPhone(phone)

  @create
  command(admin) Register(@personal phoneNumber string)
    registered(phoneNumber: phoneNumber)
```

The syntax of v0.2 — trailing words such as `personal`, `unique phoneTaken`, `create`, `and`, `is none`, search sections without dots — is error E0022, and `reasonr fmt --migrate` rewrites it.

---

## 7. Type system

### 7.1. Primitives

| Type | Default | Description |
|---|---|---|
| `int` | `0` | 32-bit signed integer |
| `bigint` | `0` | 64-bit signed integer |
| `float` | `0` | 64-bit IEEE 754. Not for money; the linter warns |
| `decimal` | `0` | Fixed-point decimal: 128 bits, 18 digits after the point (up to 20 before it) |
| `string` | `""` | UTF-8 |
| `bool` | `false` | |
| `uuid` | the zero UUID | |
| `date` | `date"0001-01-01"` | Calendar date |
| `time` | `00:00` | Time of day |
| `timestamp` | `timestamp"0001-01-01T00:00:00Z"` | A moment in time (UTC) |
| `duration` | `0s` | Duration |
| `bytes` | empty | Binary data of limited size |

**`decimal` arithmetic.** The value is a 128-bit integer divided by 10¹⁸. `+` and `-` are exact; `*` and `/` round the result to 18 digits after the point, half to even (banker's rounding); `round(x, n)` rounds to `n` digits half away from zero, as in accounting: `round(2.345, 2) == 2.35`, `round(-2.345, 2) == -2.35`. Going out of range is an overflow ([§7.5](#75-rules)).

### 7.2. Composite and built-in types

| Type | Default | Description |
|---|---|---|
| `list<T>` | `[]` | Ordered list (array) |
| `set<T>` | `[]` | Set |
| `map<K, V>` | `[:]` | Map |
| `T?` | `none` | Optional type |
| `page<T>` | — | A page of query results (`items list<T>`, `next string?`; a numbered page has `total int` and no `next`) |
| `PageRequest` | `size 20` | A page request (`size int`, `cursor string?`, `number int?`: a numbered page instead of the cursor's) |
| `<Entity>.Id` | **none** | The identifier type of an entity: `Order.Id`, `Driver.Id` |
| `Timer.Id` | **none** | Timer identifier |

All collections are **immutable**. Operations return a new collection: `items.with(x)`, `items.without(x)`, `prices.put(k, v)`.

`set` and `map` keep **insertion order**: `for`, `.first`, `.last`, `.keys` and `.values` follow it. `with` of an existing element and `put` of an existing key do not move it; `without` removes the element. Equality of sets and maps does not depend on order.

### 7.3. Default values

Any field of an entity or projection without an explicit `= value` gets the default value of its type:

- an enumeration — its first declared value;
- a value object — all its fields with their defaults;
- **identifiers** (`Order.Id`, `Timer.Id`) have **no** default, so a field of such a type is always optional (`Driver.Id?`) and defaults to `none`. The language has no zero identifiers;
- if a type has no default (a value object with an identifier field or with a violated `check`), the field must be `T?` or have an explicit `= value`. The compiler checks this.

### 7.4. Identifier types

An identifier type is formed from the entity name with a dot: `Order.Id`, `Driver.Id`. It is **nominal**: `Order.Id` and `Driver.Id` are incompatible even if both hold a `uuid`. So `[orderId]` unambiguously points to an `Order` entity.

### 7.5. Rules

- **No implicit conversions** except lifting `T` → `T?`. `int + decimal` is a compile error. Conversions are explicit: `decimal(x)`, `int(x)`, `string(x)`, and between an identifier type and its base identifier: `OrderMart.Id(orderId)`, `Order.Id(martId)` (see [§16](02-language-queries.md#16-projections)).
- **No `null`.** Only `T?` can have no value, written as `none`.
- **Flow typing (smart cast).** After `if x == none` that exits with `return`, and inside an `if x != none` branch, the variable `x` has type `T`. Narrowing works for entity fields too, because fields do not change within a command.
- **Structural equality** for value objects, collections and identifiers.
- **Overflow and division by zero** are an execution fault, not a business error. The effects are not applied; the client gets `internalError`, the developers get a trace.

---

## 8. Expressions and built-in values

### 8.1. Operators (by decreasing precedence)

| Operator | Description |
|---|---|
| `.` `?.` `()` `[ ]` | Field or method access, safe call, call, entity access |
| `-x` `!x` | Unary |
| `*` `/` `%` | Multiplicative |
| `+` `-` | Additive; for `string` — concatenation, `timestamp + duration` — a shift in time |
| `??` | Default for an optional: `name ?? "—"` |
| `==` `!=` `<` `<=` `>` `>=` `in` `!in` `== none` `!= none` | Comparisons |
| `&&` | Logical AND (lazy) |
| `\|\|` | Logical OR (lazy) |

### 8.2. Built-in values

| Name | Type | Where | Description |
|---|---|---|---|
| `id` | `<Entity>.Id` | commands, events | The identifier of the current entity |
| `now` | `timestamp` | commands, queries | The time fixed by the engine for the root command; one for the whole unit of work |
| `today` | `date` | commands, queries | The date of `now` |
| `after` | entity snapshot | commands | The state of the current entity with the events the command has already raised (see [§11.5](#115-fields-after-and-state-visibility)) |
| `hasErrors` | `bool` | commands, queries | Whether the current command, including nested calls, has errors |
| `me` | `<Actor>.Id` | methods with access `(<Actor>)` | The identifier of the calling actor |
| `caller` | `Caller` | commands, queries | `caller.roles set<string>` |
| `new T.Id` | `T.Id` | commands, screens, tests | A new identifier by the entity's strategy |

### 8.3. Standard library

Functions are **pure**; the set is fixed and grows only through a PR to the language code.

- conversions: `int()`, `bigint()`, `float()`, `decimal()`, `string()`;
- numbers: `abs`, `min`, `max`, `round(x, digits)`, `floor`, `ceil`;
- strings: `.length`, `.trim()`, `.lower()`, `.upper()`, `.startsWith()`, `.contains()`, `.matches(regex)`;
- collections: `.count`, `.isEmpty`, `.contains(x)`, `.with(x)`, `.without(x)`, `.first`, `.last`, `.at(i)`, `.get(k)`, `.put(k, v)`, `.keys`, `.values`, `.sum`; `.first`, `.last`, `.at` and `.get` return an optional value;
- time: `.date`, `.addDays(n)`, `.between(a, b)`, `duration.seconds`.

Details:

- `.matches(regex)` matches the **whole** string; `.length` is the number of Unicode characters;
- `.between(a, b)` includes both bounds; `list.without(x)` removes every element equal to `x`;
- `int(x)` and `bigint(x)` of a `float` or `decimal` drop the fraction; a failed conversion (`int("x")`, out of range) is an execution fault;
- `round(x, n)` of an integer with `n < 0` rounds to tens, hundreds… away from zero; for `float`, an infinite or NaN result and division by zero are an execution fault;
- `string(x)` and interpolation print an enumeration by the value name, an identifier by its content, a duration in the largest exact unit (`90s`, `2h`), a value object as `Type(field: value, …)`;
- an argument of a public command or query that the client omits gets the parameter's default; without one — the error `invalidArgument(path, "required")`. `PageRequest` defaults to `size 20`; the page size is 1 to 100.

---

## 9. Enumerations and value objects

### 9.1. Enumerations

```rr
## Order status
enum OrderStatus
  searching     ## looking for a driver (the default)
  offered       ## the offer is sent to a driver
  assigned      ## the driver is on the way
  completed     ## the ride is over, waiting for payment
  paid
  unpaid
  cancelled
  noDrivers
```

The default is the first value. When the type is clear from the context, a value is written without a prefix (`status = searching`), otherwise in full: `OrderStatus.searching`.

If a value's short name matches a field, parameter or variable name, they take precedence. If an enumeration with that value is also expected there, the compiler reports an ambiguity and asks for the full name: `DriverStatus.free`.

### 9.2. Value objects

1. Immutable.
2. All fields are public.
3. May have methods that **return** primitives or value objects. Methods are pure: `let`, `if`, `for`, `return` are available, but no effects.
4. May have `check` invariants. If an API argument violates an invariant, the client gets `invalidArgument`. If an invariant is violated inside logic, it is an execution fault.

```rr
enum Currency
  rub
  usd

value Money
  amount decimal
  currency Currency

  check(amount >= 0)

  times(k decimal) Money
    return Money(amount: round(amount * k, 2), currency: currency)

value GeoPoint
  lat float
  lon float

  check(lat >= -90 && lat <= 90)
  check(lon >= -180 && lon <= 180)
```

A method is declared as `name(parameters) ResultType`, a field as `name Type`. A value object is created by a call with named arguments: `Money(amount: 100, currency: rub)`.

---

## 10. Aggregates and entities

### 10.1. Structure

```rr
aggregate <Name>
  id <strategy or type>

  [@personal[(<subject>)]] <field> <Type> [= value]
  ...

  [@unique(<error>)]
  index <name>(<field> | desc(<field>), ...)

  [@create]
  command[(<access>)] <name>(<parameters>)
  event <name>(<parameters>)
  notification <name>(<parameters>)
  error <name>[(<parameters>)]
  query[(<access>)] <name>(<parameters>) <ResultType>
  rule <name>(<parameters>) <ResultType>
```

An **aggregate** is a model of a real object in its bounded context: an order, a driver, an account, a shift. It is also a consistency boundary: public commands and queries belong to the aggregate; inside are the root and inner entities (§10.7). An aggregate refers to other aggregates by identifier. There is no top-level `entity` (E1419): `entity` is an inner entity of an aggregate. An actor (`actor`, §19) is an aggregate that is a user of the system. Below, "entity" means an aggregate, an actor or an inner entity unless stated otherwise.

### 10.2. Identifier and uniqueness

| Declaration | Identifier type | Who sets it |
|---|---|---|
| `id uuid` | `Order.Id` over `uuid` (v7) | The client or `new Order.Id` |
| `id sequence` | `Invoice.Id` over `bigint`, incremental | The engine: `new Invoice.Id` or a create command (§10.3) |
| `id string` | `Customer.Id` over `string` | The caller (a natural key) |
| `id ShiftKey` | Composite, a value object | The caller |
| `id Order.Id` (projections only) | `OrderMart.Id` based on `Order.Id` | The conversion `OrderMart.Id(orderId)` |

```rr
value ShiftKey
  driverId Driver.Id
  day date

aggregate Shift
  id ShiftKey            # composite identifier, type Shift.Id
  startedAt timestamp?
```

The identifier of a type keyed by its caller is made of its key: `Shift.Id(ShiftKey(driverId: d, day: today))`, `Company.Id("main")`. The key's type is the one in the `id` line, and the call is allowed wherever an identifier is used, so a counter row (§15.9) or a singleton is addressed from code. A `uuid` or a `sequence` is not a key: those identifiers are issued with `new` (E0216).

**Uniqueness** is declared on an index: `unique` and the name of the error the client gets on a violation.

```rr
actor Customer
  id uuid
  @personal phone string?

  @unique(phoneTaken)
  index byPhone(phone)

  error phoneTaken
```

- Uniqueness is checked against the state **after** the unit of work. If two entities get the same value, the unit of work is rejected with `phoneTaken` and its effects are not applied.
- `none` values do not take part in uniqueness.
- Composite uniqueness: `@unique(nameTaken) index byOwnerName(owner, name)`.
- The error may have parameters named after the index fields (the last path segment); the engine fills them with the values.
- Unique indexes may be declared on projections as well.
- How to enforce uniqueness (a unique database index, a lock, a separate table) is up to the engine.

### 10.3. Existence and entity access

**An entity exists if at least one event has happened to it.** An identifier always refers to an entity, but an entity to which nothing has happened does not exist, and its fields have default values. So an aggregate whose identifier the caller chooses (`uuid`, `string`, composite) is created by its first command.

A **create command** is for an aggregate whose identifier the engine issues (`id uuid` or `id sequence`): `@create command(access) Name(…)` (E1424). The client calls it without an identifier — `POST /api/Billing.Invoice/Issue`; the engine issues an identifier by the strategy, runs the command on the new aggregate and returns the id in the response: `{"status":"accepted","id":"42",…}`. If an aggregate with the issued id already exists, the `alreadyExists` error arises by itself. In tests, the test chooses the identifier itself, as with `new`: `[a1].Open().as(c1)`; through the test mode API — `POST /api/{Type}/{id}/{Command}`. In the UI, a create command form has no target.

```rr
aggregate Invoice
  id sequence

  @create
  command(accountant) Issue(amount Money)            # POST /api/Billing.Invoice/Issue — no id
    issued(amount: amount)
```

| Form | Where | Meaning |
|---|---|---|
| `[x]` | commands | An opaque reference `Ref<T>?`: `none` if the entity does not exist or `x` is `none`. It can check existence and call a command, but not read fields |
| `[x]` | queries of its own type | `T?`: the record with fields |
| `if [x]` / `if ![x]` | everywhere | Short for `if [x] != none` / `if [x] == none` |
| `[x].cmd(...)` | commands | A command call. If the entity does not exist, the command starts with default fields — **that is how entities are created**. `x` must not be optional |
| `[x]?.cmd(...)` | commands | A call **only if the entity exists**. If it does not or `x` is `none`, nothing happens and there is no error |
| `[Order]` | queries of its own type | All entities of the type — a search source |
| `[stop]`, `[Stop]` | commands and rules of the aggregate | The inner entity record `Stop?` and all its records `list<Stop>` (§10.7) |
| `[martId]` | projection queries | A projection row: `OrderMart?` (`martId` has type `OrderMart.Id`) |
| `[OrderMart]` | projection queries | All projection rows — a search source |
| `delete(martId)` | commands | Delete a projection row |

The short form `if [x]` is allowed **only** for entity and projection access. Other optional values need an explicit `== none` / `!= none`, so that `if balance` does not become a trap.

**Access or list.** A one-element `[a]` may be either entity access or a list literal. The type decides:

1. `[Order]` (a type name) — a search.
2. If a collection (`list`, `set`) is expected there — a literal: `exclude: [d1]`, `status in [searching]`.
3. Otherwise, if the element is an entity or projection identifier (`Order.Id`, `OrderMart.Id`, optional included) — access: `if [id]`, `[driver]?.releaseOrder(...)`.
4. In every other case — a list literal.

```rr
command(self) SignUp(@personal phoneNumber string)
  if [id]                          # the entity already exists
    alreadyRegistered()
    return
  signedUp(phoneNumber: phoneNumber)

command(customer, support) Cancel(reason string)
  ...
  [candidate]?.withdrawOffer(orderId: id)    # candidate is Driver.Id?; if none, nothing happens
  [driver]?.releaseOrder(orderId: id)
```

`[id]` inside the entity's own command tells whether the entity existed **when the command started**.

### 10.4. Fields

- Fields are **private**. Only commands, events, queries and rules of the same entity read them.
- Fields change **only in events**.
- A default is set explicitly (`blocked bool = false`) or comes from the type ([§7.3](#73-default-values)).
- Personal data is marked with the `personal` attribute (see [§20](03-systems-access-ui.md#20-personal-data-and-crypto-shredding)).

### 10.5. Indexes

Indexes are declared in entities and projections. Queries search only by them ([§17](02-language-queries.md#17-queries)). An index field may be a path into a value object.

```rr
index byCustomer(customer, desc(placedAt))
index byStatus(status, car.carClass)
@unique(plateTaken)
index byPlate(car.plate)
```

**Semantic annotations** (plan 0026) say what a type or an index is for, never how it is built: `@recent` (queried mostly by the newest records), `@append` (written once, rarely changed) and `@large` (grows without bound) on an aggregate or an actor, and `@recent` on an index. The schema keeps them, and the engine's configuration chooses the physical plan. They take no arguments (E1290); an annotation no engine knows is a warning (W1290), not a change of behavior. A module or a context declares its own: `annotation near(radius duration, exact bool?)` is used as `@near(radius: 5m)` in its bounded context and as `@Geo.near(radius: 5m)` elsewhere. Its arguments are named literals of the declared types (E1291), and the schema keeps the annotation by its full name with them. A store's `plans` in `engine.yaml` choose how an annotated index is built:

```yaml
stores:
  main:
    type: postgres
    plans:
      recent: { using: brin }              # every @recent index
      Dispatch.Unit.byCell: { using: hash } # one index
```

`reasonrd check --plans` prints the plan of each index.

### 10.6. Methods

| Method | Who calls it | Purpose |
|---|---|---|
| `command` | API, UI, other commands, timers | Business logic. Returns nothing |
| `event` | Only commands of this entity | Changes fields. Returns nothing |
| `notification` | Only commands of this entity | A message to the client |
| `error` | Only commands and queries of this entity | An error message |
| `query` | API, UI, other queries | Reading; returns a value object |
| `rule` | Commands and queries of this entity | A pure function an extension may override ([§21](03-systems-access-ui.md#21-multitenancy-and-extensions)) |

### 10.7. Inner entities

An **inner entity** is a part of an aggregate with its own identity inside it: a route stop, an invoice line, an offer to a driver. It is declared with the aggregate's name, usually in its own file, so the aggregate file does not grow too large:

```rr
# taxi/contexts/Dispatch/trip.offer.rr — in full in §25.4
entity Trip.Offer
  id sequence                      # offer number within the trip: 1, 2, 3…
  driver Driver.Id?
  outcome OfferOutcome

  command close(result OfferOutcome)
    closed(result: result)

  event closed(result OfferOutcome)
    outcome = result
```

- The aggregate is an `aggregate` or `actor` of its own bounded context (E1420). Inside the aggregate, the inner entity's short name refers to it: `Offer`, `Offer.Id`; outside — `Trip.Offer`.
- The identifier is unique within the aggregate: `uuid`, `string`, a value object or `sequence` — the number following the largest in the aggregate (`new Offer.Id`).
- It has fields, private commands, events, errors and rules. No public commands or queries, no indexes (E1421): the client calls the aggregate, and the aggregate calls its inner entities.
- It is addressed only inside its aggregate (E1422): commands, rules and reactions of the aggregate and its inner entities read `[offer]` (an `Offer?` record), enumerate `for o in [Offer]` and call `[offer].close(…)`, `[new Offer.Id].open(…)`. Queries do not read it: a query has no aggregate instance.
- Only the aggregate and its inner entities store and pass its identifier — fields, events, parameters and results (E1423); a value object may contain it, but such a value in another aggregate is an error: an inner entity is not addressable from outside.
- **It is stored in the aggregate document**: the aggregate field `Offer` is a map id → state. Its events are events of the aggregate, `Trip.Offer.closed(id: 1, result: accepted)`, with its id as the first argument: projections, the bus and state folding see them. A unit of work commits the aggregate together with its inner entities.

### 10.8. An aggregate in several files

A large aggregate may be declared in parts across several files of its bounded context, like a partial class: `aggregate Order` in `order.rr` and `order.admin.rr` is one aggregate, members in file order. The `id` line is in one of the parts; a repeated member is an error, as in a single declaration.

---

## 11. Commands

### 11.1. Public and private

| Name | Visibility | Who may call it |
|---|---|---|
| Capitalized: `Cancel` | Public | API, UI, other commands, timers |
| Lowercase: `assignDriver` | Private | Only other commands (of its own or another entity) and timers |

Access to a public command is given in parentheses ([§19](03-systems-access-ui.md#19-access-roles-and-actors)):

```rr
command(admin) Register(driverName string, driverCar Car)        # role admin
command(self) GoOnline()                                         # the actor itself
command(customer, support) Cancel(reason string)                 # the order's customer || role support
command Ping()                                                   # any authenticated caller
command offerOrder(orderId Order.Id, pickup GeoPoint)             # private
```

### 11.2. What a command can do

| # | Capability | Syntax |
|---|---|---|
| 1 | Call a command of its own entity | `searchAgain(skipped: driverId)` |
| 2 | Access any entity by identifier and call its command | `[driverId].offerOrder(...)`, `[driver]?.releaseOrder(...)` |
| 3 | Check that an entity exists | `if [orderId]`, `if ![target]` |
| 4 | Create an entity — call a command on a new id | `[new Order.Id].place(...)` |
| 5 | Raise an event of the current entity | `driverAssigned(driverId: driverId)` |
| 6 | Send a notification | `orderPlaced(orderId: id)`, addressed: `... to customer` |
| 7 | Raise an error | `offerNoLongerValid()` |
| 8 | Write a whole projection row (upsert) | `OrderMart(id: OrderMart.Id(id), status: status, placedAt: placedAt)` |
| 9 | Delete a projection row | `delete(martId)` |
| 10 | Schedule a timer | `let t = schedule(at: now + 20s, run: expireOffer(driverId: d))` |
| 11 | Delete a timer | `cancel(offerTimer)` |
| 12 | Send a request to an external system | `Matching.findDriver(orderId: id, ...)` |
| 13 | Crypto-shred a subject's data | `forget(id)` |
| 14 | Declare a local variable | `let total = price.times(2)`, `let perKm decimal = 30` |
| 15 | Assign a local variable | `total = total.times(0.9)` |
| 16 | Read (but not change) arguments and fields | `if status == offered` |
| 17 | Call a rule | `perKmRate(requestedClass: requestedClass)` |
| 18 | Branches and loops | `if` / `else if` / `else`, `for x in xs`, `while`, `break`, `continue`, `return` |
| 19 | Check for errors | `if hasErrors` |
| 20 | See the state after events | `after.balance` |

What a command **cannot** do: change fields directly, read fields of other entities, call queries, wait for an external system's answer, return a value.

### 11.3. Calls and the naming rule

- A call to another entity uses a dot and named arguments: `[driverId].appointOrder(orderId: orderId)`. A command of its own entity is called without a prefix: `appointOrder(orderId: orderId)`.
- Names of **fields**, **parameters** and **local variables** must not coincide. Then `driver = driverId` reads unambiguously: the field on the left, the argument on the right.
- As a statement, `Type(...)` means only a projection upsert. A value object constructor on its own line (`Money(amount: 1, currency: rub)`) is a "value not used" error.

### 11.4. Errors

An error **does not stop** a command by itself: it is added to the error list. So all validation errors can be collected at once:

```rr
if sum <= 0
  invalidSum(sum: sum)
if frozen
  accountFrozen(accountId: id)
if hasErrors
  return
```

- `return` stops the command.
- Errors of nested calls, including calls to other entities, go to the same list. After a call, `if hasErrors` can skip unneeded work.
- **An error cannot be caught or cancelled.** If there is at least one error in the end, the engine applies none of the effects, and the client gets the error list. The client may be a person, an external system or a timer.
- A forgotten `return` is no disaster: the effects are not applied anyway.

If one entity must react to a situation in another without cancelling everything, the other entity **calls a command** of the first. Errors are addressed to the client.

### 11.5. Fields, `after` and state visibility

- **Fields inside a command are a snapshot** taken when it starts. They do not change until the command ends, even after events are raised. Conditions check the "before" state, and the code is easier to review.
- **`after`** is a snapshot with the events this command has already raised applied. It checks "after" invariants:

```rr
withdrawn(amount: sum)
if after.balance < -overdraft
  insufficientFunds(available: balance + overdraft)
  return
```

- A **nested call** of a command of the same entity, reentrant included (A → B → A), starts from the current state with every event raised so far applied. This is normal behavior.
- Fields of **other** entities are not available in commands. Another entity can be reached only through its commands, and only its existence can be checked.

### 11.6. External requests and splitting commands

A command cannot wait for an external system's answer. The request leaves after commit, and the answer arrives as **a separate call of a public command** ([§18](03-systems-access-ui.md#18-external-systems)). So:

- if the logic needs an external request midway, the command splits in two: "before the request" and "reaction to the answer";
- if data from an external system is needed **before** the command starts, the client gets it through the external integration service and calls the command with the data ready.

---

## 12. Events

1. Assign entity fields the values of arguments or **pure expressions** of arguments and current fields.
2. Are raised from a command by name with named arguments: `orderAppointed(orderId: orderId)`.
3. Event argument names must not coincide with entity field names.
4. An event body consists **only of assignments** to fields; it may be empty, and then the event just records a fact. An event cannot use `if`, loops, calls, rules, `now` or `new`. So an event is deterministic and replayable.
5. Event arguments need not go to fields (for example, `reason` or `at`): they stay part of the event, and the engine decides what to do with them.

```rr
event placed(customerId Customer.Id, orderRoute Route, requestedClass CarClass, orderPrice Money, at timestamp)
  customer = customerId
  route = orderRoute
  carClass = requestedClass
  price = orderPrice
  placedAt = at
  status = searching

event driverSkipped(driverId Driver.Id)
  declinedBy = declinedBy.with(driverId)
  candidate = none
  status = searching
```

> **Decision.** The original rule "events assign fields the values of arguments" is extended to pure expressions (`declinedBy.with(driverId)`). Otherwise every event would have to carry the whole collection.

---

## 13. Notifications

1. Are sent to the client after commit.
2. Are not stored.
3. By default the recipient is the initiator of the root command.
4. An addressed notification: `to: <actor id>`. If the expression is `none`, the notification is not sent.
5. A notification to a role: `to: role(dispatcher)` reaches every connected user of the role in the tenant (plan 0027). A test checks it with `notification(newBooking(rideId: r1), to: role(dispatcher))`.
6. Purpose: tell the client the result of a command.

```rr
notification orderPlaced(orderId Order.Id, price Money)
notification driverOnTheWay(orderId Order.Id)

orderPlaced(orderId: id, price: orderPrice)        # to the initiator
driverOnTheWay(orderId: id, to: customer)            # to the order's customer (customer is Customer.Id?)
newBooking(orderId: id, to: role(dispatcher))        # to every connected dispatcher
```

A notification without `to` in a command that only a timer can call gives a **compiler warning**: such a command has no human initiator.

**Delivery** is the engine's job (§31.3). Notifications to the initiator come back with the command response. Notifications to other actors go over a subscription channel: in the default engine, WebSocket or long polling. If the recipient is not connected, the notification is not delivered. Long polling keeps a short buffer of the actor's latest notifications in server memory (up to 100, up to 60 s) so they are not lost between two polls. It is a delivery buffer, not storage: after a server restart it is empty.

The engine may also publish notifications to the bus (§31, setting `bus.notifications`): right after commit, to their own channels, without delivery guarantees — like the subscription, this is not storage.

---

## 14. Errors

1. Are sent to the client.
2. Are not stored.
3. May have arguments.
4. Purpose: tell the client that a business rule was broken while running a command or query.

```rr
error offerNoLongerValid
error cannotCancel(currentStatus OrderStatus)
```

**Texts for people.** `@title("…")` above an error, a notification, an event or a command is what people read, its parameters in braces; a placeholder that is not a parameter is E0714:

```rr
aggregate Driver
  id uuid
  callSign string

  @title("Approve the driver as {withCallSign}")
  command(admin) Approve(withCallSign string)
    if !withCallSign.matches("[0-9]{{1,5}}")
      badCallSign(callSign: withCallSign)
      return
    approved(withCallSign: withCallSign)

  @title("Approved as {withCallSign}")
  event approved(withCallSign string)
    callSign = withCallSign

  @title("{callSign} is not a call sign: one to five digits")
  error badCallSign(callSign string)
```

- An error's or a notification's title is its text in the interface, in the apps' base language; `texts` blocks translate it (§22.11).
- An event's title is the `text` of its row in the aggregate's history (§11).
- A command's title reads its call in a test report: `admin: Approve the driver as 120` above the step as written (§27). The command's label in the interface stays its layout string or text.
- Without a title, the name reads in words: `noRates` — "No rates".

**Built-in errors:**

| Error | When |
|---|---|
| `forbidden` | The caller failed the access check |
| `invalidArgument(path string, rule string)` | An API argument failed typing or a `check` |
| `alreadyExists` | A create command (`create`, §10.3): an aggregate with this identifier already exists |
| `internalError` | An execution fault (a bug) |

The engine may add its own infrastructure-level errors.

---

## 15. Timers

A timer is set by the **built-in command** `schedule`. It is the only command that returns a value — the timer identifier:

```rr
let timer = schedule(at: now + 20s, run: expireOffer(driverId: driverId))
offerSent(driverId: driverId, timer: timer)      # keep the timer id in the entity through an event
```

1. Arguments: the run time `at` and a command `run` of the current entity (public or private).
2. `schedule` returns a `Timer.Id`. If the timer may need deleting, its id is kept in a field through an event.
3. Deletion: `cancel(<Timer.Id or Timer.Id?>)`. Cancelling a timer that has fired or was cancelled, or `none`, is allowed — nothing happens.
4. An entity may have any number of timers.
5. Purpose: deferred execution of commands, spreading load, replacing jobs.
6. A timer also sets the deadline of an external request: it is passed as a `timeout Timer.Id` parameter (§18). The timer's command is the reaction to the system not answering, and deleting the timer (the answer arrived) stops the request retries.

Where timers are stored and how they fire is up to the engine.

---

### 15.1. State machines

An enumeration field may be a **state machine** (plan 0031): the states are its values, and the machine says which states each one may go to.

```rr
enum JobStatus
  searching
  offered
  assigned
  confirmed
  done
  cancelled

aggregate Job
  id uuid
  status JobStatus
  pickupAt timestamp
  reminders int

  machine(status, [
    searching: [offered, assigned, cancelled],
    offered: [searching, assigned, cancelled],
    assigned: [confirmed, searching, cancelled],
    confirmed: [done, cancelled],
  ])
  group(open, [searching, offered])
  timeout(offered, after: 31s, go: searching)
  timeout(assigned, at: pickupAt - 15m, run: remind())
  timeout(searching, every: 20s, run: remind())

  on enter(assigned)
    reminded()

  @when(confirmed)
  command(admin) Finish()
    finished()
```

1. **`machine(field, transitions)`** — `transitions` is a map: a state and the states it may go to. A state that is not a key is final. A type may have several machines, one per enumeration field (a ride's life cycle and its payment). `start: [states]` after the map names the states a record may be created in (`machine(payment, [authorizing: [authorized, declined]], start: [cash, account, authorizing])`): a record created in another is `wrongTransition(machine, from: "", next)`; without it a record may be created in any state. A state no transition leads to from the start states (or from the first state, without `start:`) is warning W1270; a field that is not an enumeration field of the type is E1270; an unknown state is E1271.
2. **A transition** is the change of the field that a command makes: its state at the end of the command against the state the machine last handled. A transition the map does not allow is the built-in error `wrongTransition(machine, from, next)`, and the unit of work is cancelled. A private command that only the type's own commands call by name does not end a transition: its caller does, at its own end; one that a timer, a fan-out, a reaction or another record calls does. A command that raises no event on a record not created yet creates nothing.
3. **`@when(state)`** above a command runs it only in the listed states: `@when(confirmed)`, `@when(status: [booked, assigned])` or `@when(booked, assigned)` (the states of one machine are alternatives), `@when(status: confirmed, payment: authorized)` for several machines. In another state the command gives the built-in error `wrongState(machine, current)` before its body.
4. **`timeout(state, when, what)`** — entering the state sets the timer, leaving it cancels it, so no timer identifiers are kept by hand (E1273 for wrong arguments):
   - when: `after: duration` from entering the state, `at: timestamp` from the fields, `every: duration` while in the state;
   - what: `run: command(…)` — a command of the type; `go: state` — a transition by the built-in event `<field>TimedOut(from, next)`.
5. **`on enter(state)`, `on leave(state)`** are reactions to a transition: they run after the command that made it and may raise events, call commands, notify, send requests and set timers.
6. **`group(name, [states])`** names a set of states usable wherever a state is: in `machine`, `timeout`, `@when`, `on enter`.
7. **`match`** is a statement over an enumeration value; arms list values, `else` covers the rest, and without `else` every value must be covered (E1272):

```rr
command remind()
  match status
    searching, offered, assigned
      reminded()
    else
      return
```

A machine compiles into the constructs above (fields, events, private commands, timers and reactions), so the engine runs it like any other model.

### 15.2. Time zones and aggregate history

**Time zones** (plan 0028). `zone` is an IANA time zone name: its literal is `zone"America/Chicago"`, and its default is UTC. A command parameter of type `zone` is checked on input (`invalidArgument`). `time"09:30"` is a time-of-day literal.

| Function | Result |
|---|---|
| `at.dateIn(z)`, `at.timeIn(z)`, `at.hourIn(z)` | the local date, time and hour of a timestamp |
| `at.weekdayIn(z)`, `day.weekday` | the ISO weekday: 1 is Monday, 7 is Sunday |
| `day.at(t, z)` | the instant of a local date and time. A time in a gap moves forward; a time in an overlap is the first instant |
| `day.addMonths(n)`, `day.month` | months clamped to the month's end; the first day of the month |

The zone database is built into the engine, so results depend only on the engine version.

**Aggregate history.** A query of an aggregate or an actor reads its events newest first:

```rr
value RideEvent
  name string
  at timestamp
  args map<string, string>

aggregate Ride
  id uuid
  fare decimal

  query(dispatcher) History(rideId Ride.Id, pageReq PageRequest) page<RideEvent>
    return history(rideId, pageReq)

  query(dispatcher) Recent(rideId Ride.Id) list<RideEvent>
    return history(rideId, 20)
```

- The row is a value type with any of these fields:
  - `name`, the event;
  - `text`, the event's `@title` with its arguments, or its name in words (§14);
  - `at`, the time of the unit of work;
  - `args`, the arguments as text: a string as it is, other values in canonical JSON.

  Other fields are E1276. Outside such a query, history is E1275.
- Personal arguments read as empty.
- The engine reads the history it keeps: the event store of `events:` (`port.EventHistory`), written after commit — a query with `after` waits until it has the events of that position, so a caller sees the events of its own command; without `events:`, the events the memory store keeps per entity.

**Files** (plan 0028). The type `file` is an uploaded file. It has `id`, `name`, `media` and `size bigint`.
- A client uploads the content with `POST /api/files?name=…`, giving `Content-Type`, and gets the file's token. A command takes the token as a `file` argument.
- The engine checks that the tenant has the file and replaces the token's name, type and size with the stored ones. A command takes a file the caller uploaded, or one a query showed them, passed back with its link's signature (`id~signature`, which a client sending the file object it got does by itself); an unknown file or another caller's upload is `invalidArgument(path, "file")`.
- A query returns a file. The API gives it as `{id, name, media, size, url}`: `url` is the link to its content, `/api/files/{id}?tenant=…&t=…`, which the engine signs for an hour. So whoever may read the query may read the file, scopes and permissions included; the id alone reads nothing, credentials or not. The processes of a deployment sign with a key of `integrations.auth`.
- An upload no command took within a day is deleted.
- `files:` in `engine.yaml` names a directory for the content; without it, the content stays in memory.
- In tests, `file(name: …, media: …, size: …)` makes a file without content.

### 15.3. Scopes

A **scope** (plan 0029) restricts what the calls of an actor see and change. It is a top-level declaration of a bounded context naming the actor and the type it restricts:

```rr
value EmployeeAccess
  all bool
  bases set<string>

actor Employee
  id uuid
  bases set<string>
  everything bool

  query access(employeeId Employee.Id) EmployeeAccess
    let e = [employeeId]
    return EmployeeAccess(all: e?.everything ?? false, bases: e?.bases ?? [])

aggregate Driver
  id uuid
  base string
  active bool

## Employees see the active drivers of their bases
@default
scope EmployeeDrivers(me Employee) Driver
  let a = Employee.access(employeeId: me)
  if a.all
    return true
  return base in a.bases && active
```

1. **The body** is pure, like a query. It reads by identifier only, through `[x]`, queries and ACL queries; a search is E1250. `me` is the caller's identifier. A private query such as `Employee.access` is how a record answers a scope without exposing its fields.
2. **The result** is `true` (everything), `false` (nothing) or a **filter**: conditions joined by `&&`, each comparing a field of the type with a constant the body computed (`==`, `!=`, `<`, `<=`, `>`, `>=`, `field in values`, a bool field, `!field`). Every filter return has the same conditions (E1251).
3. **Where it applies.** For a caller of the actor type:
   - every search on the type gets the filter's conditions;
   - `[id]` of a record outside the filter is `none`;
   - a command on an existing record outside the filter gives `forbidden`.

   Timers, ACL reactions and migrations are not restricted.
4. **`@default` scopes** apply to every caller of the actor type and join with `&&`. The other scopes are **granted**:
   - a configurable actor holds them in the field `scopes set<Scope>` of its `grants` query;
   - the granted scopes a caller holds join with `||`, then with the defaults by `&&`;
   - when a type has granted scopes for the actor type and the caller holds none of them, it sees nothing.

   The engine runs a scope once per call and type.

**Configurable roles.** An actor marked `@configurable` (plan 0029) gets its permissions from data. It declares the private query `grants(actorId Actor.Id)`, whose value has `permissions set<Permission>` and, optionally, `scopes set<Scope>` (E1253). The model keeps the roles as records, for example a `Role` aggregate with its permissions and a set of roles on the actor. The engine admits a configurable actor's call when the access in parentheses passes and the method's permission, or a group that holds it, is among its grants. Otherwise the call is `forbidden`.

**`Permission` and `Scope`** are built-in types, strings at run time:

- a `Permission` is written as the path of a public command or query that a configurable actor may call: `Driver.Suspend`, or `Drivers.Driver.Suspend` from another context. The compiler checks it (E1254);
- `permissions(DriverAdmin, [Driver.Suspend, Driver.Reinstate])` names a group, and `DriverAdmin` is a `Permission` that holds each of them. A group lists permissions, not other groups;
- a `Scope` is written as the name of a scope: `North`, or `Drivers.North` (E1255);
- on input, the API accepts only the model's permissions, groups and scopes;
- the schema lists the permissions and the groups. A released API version keeps them, so `reasonr check` reports a removed one (E1108). A renamed command keeps its old permission through `@was`.

```rr
permissions(DriverAdmin, [Driver.Suspend, Driver.Reinstate])

test "A dispatcher suspends drivers"
  given
    [dispatcher].Define(roleName: "Dispatcher", rolePermissions: [DriverAdmin], roleScopes: [North]).as(admin)
```

The standard traits give this shape ready-made (plan 0029). `aggregate Role(std.Role<admin>)` gives a role `name`, `permissions set<Permission>` and `scopes set<Scope>`, with the commands `Define`, `Grant`, `Revoke`, `GrantScope` and `RevokeScope` for the role or actor in angle brackets. `actor Employee(std.HasRoles<Role, admin>)` gives the actor `roles`, its own `ownScopes`, the commands `AssignRoles`, `GrantOwnScope` and `RevokeOwnScope`, and the `grants` query that joins its roles' permissions and scopes with its own. A context that uses them gets the value `RoleGrants`.

### 15.4. Traits

A **trait** (plan 0030) is a named part of an aggregate or an actor:
- fields, indexes, commands, events, notifications, errors, queries and rules;
- machines (§15.1).

A type includes traits in order after its name. A trait may be generic and may include other traits. Inside a trait, `Self` is the including type:

```rr
role admin

value ColorRow
  name string
  archived bool

trait Archivable
  archived bool

  command(admin) Archive()
    archivedSet(flag: true)

  event archivedSet(flag bool)
    archived = flag

trait Named
  name string

  command(admin) Rename(to string)
    if !valid(text: to)
      badName()
      return
    renamed(to: to)

  event renamed(to string)
    name = to

  error badName

  rule valid(text string) bool
    return text != ""

trait Catalog<Row>(Archivable, Named)
  query(admin) Details(itemId Self.Id) Row
    let x = [itemId]
    return Row(name: x?.name ?? "", archived: x?.archived ?? false)

aggregate Color(Catalog<ColorRow>)
  id uuid

  rule valid(text string) bool
    return text.length >= 3
```

Traits expand at compile time. The schema, the API contract and the bytecode see the expanded type, so the runtime never sees a trait. A name is declared once, by the type or by one trait (E1261). A rule is the exception: the type's rule overrides the trait's, as an extension does (§21.2).

A trait is declared in a bounded context, which alone includes it, or in the project's `traits/` part (§23), which every bounded context includes by name. A project's trait is expanded in the including type's bounded context, so one `Archivable<Who>` serves the reference data of every context with that context's roles and errors.

### 15.5. prepare

A command reads nothing in its unit of work: it runs in microseconds. What it needs from other records, it reads in a **`prepare`** block, its first statement (plan 0026):

```rr
role clerk

value Price
  amount int

aggregate Tariff
  id uuid
  base int

  query rateOf(tariffId Tariff.Id) Price
    let t = [tariffId]
    return Price(amount: t?.base ?? 0)

aggregate Ride
  id uuid
  fare int

  command(clerk) Book(tariff Tariff.Id)
    prepare
      let p Price = Tariff.rateOf(tariffId: tariff)
    priced(amount: p.amount)

  event priced(amount int)
    fare = amount
```

1. **When it runs.** The engine runs `prepare` in its admission phase: after authentication and the caller's scopes, before the unit of work. It runs for a call from the API, a test or a timer. Another command cannot call a command with `prepare` inside its unit of work (E1231).
2. **What it may do.** Whatever a query does: read by identifier and call the queries of its own bounded context, and the ACL queries (§23.2) for other contexts. It sees the command's parameters and `me`: the command's actor, as in its body — a caller who acts as it through an ACL (`actor Rider = Auth.User`) is that actor with the same identifier.
3. **The values.** Each top-level `let` of `prepare` declares its type (E1231). The command's body sees these values, read-only. The engine passes them to the command as the parameter `_prepared`, which clients do not pass. So a retry and a replay run the same unit of work.
4. **Snapshots, not locks.** Prepared values are read before the unit of work. Invariants stay with the aggregate that owns the data.
5. **Errors.** An error `prepare` raises is the command's error, and nothing runs.

### 15.6. External queries

An external system may declare **queries** besides requests (plan 0026). The engine calls them synchronously:

```rr
role clerk
role geocoder

value Place
  label string

external(geocoder) Geocoder
  @cache(1h)
  query suggest(text string) list<Place>

aggregate Booking
  id uuid
  pickup string

  command(clerk) Book(address string)
    prepare
      let found list<Place> = Geocoder.suggest(text: address)
    booked(at: found.first?.label ?? address)

  event booked(at string)
    pickup = at
```

1. **Where.** An external query is called from queries and `prepare` (§15.5), never from a command body, a reaction, a rule or an event (E0303).
2. **The call.** The engine sends `POST {url}/queries/{System}/{query}` to the system's integration, with the arguments in JSON and the engine's JWT. The deadline is 2 seconds. A timeout, a non-2xx status or an answer that does not fit the declared type is the built-in error `unavailable(system)`, which the calling query raises.
3. **`@cache(duration)`** keeps the answer per tenant and arguments in the engine process.
4. **Fakes.** A fake implements a query with a body, like a query's; it reads the fake's fields, which the test's setup commands set (zero before them). Tests run the fake.
5. **In layouts.** A primitive's query parameter may bind an external query: `address(SuggestInput(suggest: Geocoder.suggest(text: text), key: label))`. The app API answers it through the integration, and only for a binding of the caller's screen; the model API never does.

### 15.7. Native modules

A **native module** (plan 0030) declares types and functions in ReasonR whose bodies are Go code the engine links:

```rr
native H3
  ## An H3 cell: its index in hexadecimal, such as 8928308280fffff
  type Cell
  ## The cell of a point at a resolution, 0 (largest) to 15
  cell(lat float, lon float, res int) Cell
  ## The cells within k steps of a cell, the cell included
  ring(origin Cell, k int) set<Cell>
```

- A call is `H3.cell(lat: …, lon: …, res: 9)`, checked by the declaration. It is allowed wherever the standard library is, except in an event, which replays (E1260).
- **A native type** is opaque: `H3.Cell` outside the declaration, `Cell` inside it. A value compares with `==` and `in`, may be a field, an index key, a parameter, or a set or map element, and is its canonical string at run time. It does not mix with `string`.
- The functions are pure and deterministic. A Go package registers their bodies with `reasonr.RegisterNative("H3.cell", fn)`, and each type's check of its canonical string with `reasonr.RegisterNativeType("H3.Cell", valid)`. The API accepts only valid values of a native type.
- The engine checks at start that every declared function is linked. A binary links a module's package as one of its plugins (plan 0022) or as a binary plugin (plan 0024).
- Nearby search is an ordinary `in` over an index: `.where(cell in H3.ring(origin: here, k: 2))`.

A module with native code is a ReasonR module with its declarations and a Go package that registers the bodies:

```go
package native

import reasonr "github.com/tycheg/reasonr-compiler"

func init() {
	reasonr.RegisterNative("Earth.distanceKm", func(_ *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		return reasonr.Float(distanceKm(x[0].Float(), x[1].Float(), x[2].Float(), x[3].Float())), nil
	})
}
```

The standard `reasonrd` links no native module: the binary of the project's platform does, or an official `reasonrd` loads the package as a binary plugin.

### 15.8. Fan-out

`fanout(over: Unit.offline(atBase: base), run: deliver(text: body))` in a command runs a command on each row of a query (plan 0027, E1280), such as an announcement to every offline driver:

1. `over` is a query of a type of the same bounded context that returns `page<Row>` and takes a `PageRequest`; `Row` has a field of the type's identifier.
2. `run` is a command of that type, usually private, with every argument passed. The arguments of both are evaluated when the command runs.
3. After the command commits, the engine reads the query page by page (100 rows), as the system, and runs `run` on each row's record in its own unit of work, through a timer. So rows run in parallel, a failed row does not stop the others, and a crash resumes from the timers.
4. In tests, the fan-out runs when the clock moves: `when clock(+1s)`.
5. **A run.** `let r = fanout(…)` gives the run's `Fanout.Id`, a string the command may keep in a field. `cancelFanout(r)` in a command of the same type stops the run before its next page; a new run of the same `fanout` statement replaces the old one, which stops the same way.
6. **Progress.** When the type declares `command fanoutProgress(fanoutId Fanout.Id, done int, failed int)`, each page calls it with the rows started so far. A row whose command fails is a failed timer, which the timers' dead letter keeps.

`pageRequest(size: n, cursor: c)` builds a page request in code; the cursor may be left out.

### 15.9. Counters

A counter is an ordinary aggregate whose commands add to its numeric fields (plan 0032); the compiler infers it with no syntax.

- **A commutative event** assigns only `f = f + e` or `f = f - e`, where `f` is a numeric field and `e` reads only the event's parameters. The schema lists the fields it adds to (`increments`).
- **A blind write** is a command that only raises commutative events of its type from its parameters and literals: it reads no field, loads nothing and checks nothing. The schema marks it (`blind`).
- **How it runs.** On a store that applies increments (the memory store, and the kind that keeps its state in memory), the engine does not load the counter: the events run over the default state with the counted fields at zero, and the store adds the result to the stored fields with no version check, so concurrent writes to a hot counter never conflict. On other stores, or when the unit does more than change the counter, a blind write runs as any command.
