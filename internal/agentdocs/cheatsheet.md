# ReasonR in brief

A cheat sheet of the language for writing a model: the syntax, the catalog and what the language does not have. The full description is the [RFC](https://github.com/tycheg/reasonr-docs/blob/main/06-specification/rfc/README.md) (§ numbers below); the work loop and the tools are in [AGENTS.md](../AGENTS.md). Every `rr` block here parses (`go test ./internal/parser`), and the example in §3 passes `reasonr check` and its tests.

## 1. Lexis

- Blocks are indented by **exactly 2 spaces**; no tabs. One statement per line; a long expression wraps inside parentheses, a trailing comma allowed.
- **No colons in declarations**: `name Type`, `command(admin) Cancel(reason string)`. A colon only passes an argument (`cancelled(why: reason)`) or writes a map (`["a": 1]`).
- `#` is a comment, `##` documents the next declaration for people (`explain`, LSP, OpenAPI, the title of an MCP tool); `@mcp("…")` describes a public command or query for an agent.
- Names: types, apps, screens, primitives, **public** commands and queries — `PascalCase`; fields, parameters, events, errors, notifications, indexes, rules, roles, variables, enum values, **private** commands and queries — `camelCase`. Visibility is the case of the first letter; there is no `public`.
- Literals: `1_000`, `10.50`, `"Ride {rideId}"` (interpolation; literal braces `{{ }}`, so a regex is `"[0-9]{{1,5}}"`), `true`, `none`, `30s` `5m` `2h` `1d`, `date"2026-10-02"`, `timestamp"2026-10-02T12:00:00Z"`, `time"09:30"`, `zone"America/Chicago"`, `[a, b]`, `["k": 1]`, `[:]`.
- Logic is `&&`, `||`, `!`, `in`, `!in`, `== none`; `and`, `or`, `not`, `is` are ordinary names.
- **Annotations** go above a declaration or in front of a parameter (§6.5):

| Annotation | On |
|---|---|
| `@sensitive`, `@sensitive(subject)` | fields, parameters (sensitive data: personal data, tokens, secrets, §20) |
| `@unique(error)`, `@text`, `@recent` | indexes |
| `@create` | a command whose id the engine issues (`id uuid`/`sequence`) |
| `@when(state, …)`, `@when(field: [a, b])` | a command allowed only in those states of a machine |
| `@title("…{param}…")` | apps, screens; commands, events, errors, notifications — their text for people (§14) |
| `@mcp("…")`, `@mcp(hidden)` | public commands, queries and their parameters: the description for an agent, or kept from agents (§31.3.2) |
| `@sorts(name: [keys], …)` | a query: the orders a caller picks |
| `@cache(1h)` | an external query |
| `@was(old)` | a renamed published name (§31.3.1) |
| `@default` | a scope applied to every caller |
| `@configurable` | an actor whose permissions are data |
| `@language(en)`, `@platforms(web)`, `@auto` | apps |
| `@feature(flag)` | tests |
| `@recent`, `@append`, `@large` | aggregates: hints for the store |

## 2. Types and expressions

| Type | Notes |
|---|---|
| `int` (32-bit), `bigint`, `decimal` (money), `float` | no implicit conversions: `decimal(x)`, `int(x)`, `string(x)` |
| `string`, `bool`, `uuid`, `bytes` | |
| `date`, `time`, `timestamp`, `duration`, `zone` | `timestamp + duration`; zones §15.2 |
| `T?` | the only nullable form; `none`; checked before use |
| `list<T>`, `set<T>`, `map<K, V>` | immutable; `set` and `map` keep insertion order |
| `Order.Id`, `Timer.Id`, `Fanout.Id` | nominal ids; no default, so an id field is `T?` |
| `page<T>`, `PageRequest` | `page.items`, `.next`, `.total`, `.totals`; `PageRequest` is `size 20` by default |
| `file` | `id`, `name`, `media`, `size`; tests make one with `file(name:, media:, size:)` |
| `Permission`, `Scope` | strings at run time: `Driver.Suspend`, a scope name |

- Operators by precedence: `.` `?.` `()` `[]` → `-x` `!x` → `*` `/` `%` → `+` `-` → `??` → comparisons, `in`, `!in` → `&&` → `||`.
- Built-in values: `id`, `now`, `today`, `me` (the calling actor), `caller.roles`, `after` (the entity with this command's events applied), `hasErrors`, `new T.Id`.
- Functions: `int`, `bigint`, `float`, `decimal`, `string`, `abs`, `min`, `max`, `round(x, n)`, `floor`, `ceil`, `pageRequest(size:, cursor:)`.
- Strings: `.length`, `.trim()`, `.lower()`, `.upper()`, `.startsWith(s)`, `.contains(s)`, `.matches(regex)` (the whole string).
- Collections: `.count`, `.isEmpty`, `.contains(x)`, `.with(x)`, `.without(x)`, `.first`, `.last`, `.at(i)`, `.get(k)`, `.put(k, v)`, `.keys`, `.values`, `.sum`; `.first`/`.last`/`.at`/`.get` are optional.
- Time: `.date`, `.addDays(n)`, `.between(a, b)`, `duration.seconds`, `at.dateIn(z)`, `.timeIn(z)`, `.hourIn(z)`, `.weekdayIn(z)`, `day.at(t, z)`, `day.addMonths(n)`, `day.month`, `day.weekday`.
- Optionals: `x?.field`, `x ?? fallback`; after `if x == none` + `return`, `x` is `T` (smart cast).

## 3. A model in one file

A flat module (`*.rr` at the root) is one unnamed bounded context. In a project the same declarations go into `src/contexts/<Context>/`.

```rr
# ride model: roles, an enum, values, an actor, an external system, an aggregate
role admin
role dispatcher
role matching

enum RideStatus
  booked
  assigned
  completed
  cancelled

value Money
  amount decimal
  currency string

  check(amount >= 0)

  times(k decimal) Money
    return Money(amount: round(amount * k, 2), currency: currency)

value RideRow
  rideId Ride.Id
  rider string
  status RideStatus
  bookedAt timestamp

value RideCard
  rider string
  status RideStatus
  fare Money
  driver Driver.Id?

value RideEvent
  name string
  text string
  at timestamp

value DriverOption
  driverId Driver.Id
  name string

actor Driver
  id uuid
  name string
  ride Ride.Id?

  index byName(name)

  command(admin) Hire(driverName string)
    if [id]
      alreadyHired()
      return
    hired(driverName: driverName)

  command take(rideId Ride.Id)
    took(rideId: rideId)

  event hired(driverName string)
    name = driverName

  event took(rideId Ride.Id)
    ride = rideId

  error alreadyHired

  query(dispatcher, admin) Find(text string?) list<DriverOption>
    return [Driver]
      .sort(name)
      .limit(50)
      .select(DriverOption(driverId: id, name: name))

external(matching) Matching
  request findDriver(rideId Ride.Id, timeout Timer.Id)

## A ride from booking to the end
aggregate Ride
  id uuid
  rider string
  fare Money?
  status RideStatus
  driver Driver.Id?
  bookedAt timestamp
  search Timer.Id?

  machine(status, [
    booked: [assigned, cancelled],
    assigned: [completed, cancelled],
  ])
  timeout(booked, after: 10m, go: cancelled)

  index byStatus(status, desc(bookedAt))
  index byBookedAt(desc(bookedAt))
  @unique(riderBusy)
  index byRider(rider)

  @create
  @title("Book a ride for {riderName}")
  command(dispatcher, admin) Book(riderName string, price decimal)
    if riderName.trim() == ""
      nameRequired()
    if price <= 0
      badPrice(price: price)
    if hasErrors
      return
    let t = schedule(at: now + 60s, run: searchAgain())
    booked(name: riderName.trim(), amount: Money(amount: price, currency: "USD"), at: now, timer: t)
    Matching.findDriver(rideId: id, timeout: t)
    rideBooked(rideId: id)

  command searchAgain()
    if status == booked
      let t = schedule(at: now + 60s, run: searchAgain())
      searching(timer: t)

  @when(booked)
  @title("Assign {driverId}")
  command(matching) DriverFound(driverId Driver.Id)
    if ![driverId]
      unknownDriver()
      return
    cancel(search)
    assigned(to: driverId)
    [driverId].take(rideId: id)

  @when(booked, assigned)
  command(dispatcher, admin) Cancel(reason string)
    cancelled(why: reason)

  @title("Booked for {name}")
  event booked(name string, amount Money, at timestamp, timer Timer.Id)
    rider = name
    fare = amount
    bookedAt = at
    search = timer

  event searching(timer Timer.Id)
    search = timer

  @title("Assigned")
  event assigned(to Driver.Id)
    driver = to
    status = assigned

  @title("Cancelled: {why}")
  event cancelled(why string)
    status = cancelled

  notification rideBooked(rideId Ride.Id)

  @title("Enter the rider's name")
  error nameRequired
  @title("{price} is not a price")
  error badPrice(price decimal)
  error unknownDriver
  error riderBusy
  error notFound

  ## The rides, newest first
  @sorts(newest: [desc(bookedAt)], oldest: [bookedAt])
  query(dispatcher, admin) Board(withStatus RideStatus?, order RideBoardSort?, pageReq PageRequest) page<RideRow>
    return [Ride]
      .where(status == withStatus?)
      .sort(order)
      .page(pageReq)
      .totals(status)
      .select(RideRow(rideId: id, rider: rider, status: status, bookedAt: bookedAt))

  query(dispatcher, admin) Card(rideId Ride.Id) RideCard
    let r = [rideId]
    if r == none
      notFound()
      return
    return RideCard(
      rider: r.rider,
      status: r.status,
      fare: r.fare ?? Money(amount: 0, currency: "USD"),
      driver: r.driver,
    )

  query(dispatcher, admin) History(rideId Ride.Id, pageReq PageRequest) page<RideEvent>
    return history(rideId, pageReq)
```

What the example shows:

- **Fields change only in events**; an event body is assignments only (no `if`, calls, `now`, `new`). Event parameters must not share names with fields, nor command parameters with fields or variables (E0103).
- **An error does not stop a command**: collect them, then `if hasErrors` / `return`. Any error at the end cancels every effect of the unit of work; errors cannot be caught.
- **A command may**: raise its events, call its own commands (`searchAgain()`), call another entity's command by id (`[driverId].take(…)`, `[x]?.cmd(…)` only if it exists), create an entity by calling a command on a new id, check existence (`if [x]`, `if ![x]`), notify (`rideBooked(…)`, `to: actorId`, `to: role(dispatcher)`), raise errors, `schedule`/`cancel` timers, send external requests, write or `delete` a projection row, `forget(id)`, `fanout(…)`. **It may not**: read another entity's fields, call a query, wait for an answer, return a value.
- **Access** in parentheses, any one passes: a role, an actor type (`me` is its id), `self`, a field holding the caller (`customer`); none — any authenticated caller.
- **A query** returns a value object, `list<V>` or `page<V>`, reads its own type (`[id]` is the record, `[Ride]` the search source) and calls other types' queries; no effects. Every path ends with `return value` or an error and a bare `return`.
- **A state machine** (§15.1): `machine(field, [state: [next…]])` (`, start: [states]` — the states a record is created in), `timeout(state, after:|at:|every:, go: state|run: cmd())`, `on enter(state)`, `on leave(state)`, `group(name, [states])`, `@when`; a wrong move is `wrongTransition`, a guarded command in another state `wrongState`; the change is checked at the end of a command called from outside the type. `match value` with arms of values and `else`.
- **History** (§15.2): a query returning rows with `name`, `text` (the event's `@title`), `at`, `args` from `history(id, pageReq)` or `history(id, n)`.

## 4. Searching

```rr
# a Ride with a field base and an index @text byWords(rider) assumed
query(dispatcher) Waiting(fromBase Base.Id?, term string?, pageReq PageRequest) page<RideRow>
  return [Ride]
    .where(status == booked)
    .where(byWords.matches(term))
    .where(base == fromBase?)
    .sort(desc(bookedAt))
    .page(pageReq)
    .select(RideRow(rideId: id, rider: rider, status: status, bookedAt: bookedAt))
```

- `.where(field op expr)` — `&&` of comparisons of a record field with an expression of parameters; repeated `.where` join with `&&`. No `||` (E0501), no `!=` (E0503), no field-to-field comparison (E0501).
- `value?` — an optional condition: `.where(base == fromBase? && bookedAt >= since? && status in withStatuses?)` drops each condition whose value is `none` before the search (a list screen's empty filter). A value that may be `none` without `?` is E0504 (compare with `none` to find the records without one); `.filter(field: value)` is gone (E0513, the fix rewrites it).
- `.where(byWords.matches(term))` — word-prefix search over an `@text index byWords(name)` with one key.
- `.sort(keys)` or `.sort(order)` with an `@sorts` enum parameter (`<Type><Query>Sort`; a table header sorts by a column named like an order, `<name>Desc` reverses it).
- `.page(pageReq)` (a page, by cursor or by `number`) or `.limit(n ≤ 100)` (a list) is required (E0505, E0506); `.totals(enumField)` after `.page` counts by value; `.select(V(...))` comes last, bare names are record fields.
- Indexes: `index byX(a, desc(b))`, a path into a value allowed. The planner picks one; W1240 warns when none covers the search (`where` equalities first, then the sort keys; one index serves both directions).

## 5. More declarations

```rr
## A row per ride, written whole by the entity that has the data
projection RideMart
  id Ride.Id
  rider string
  status RideStatus
```

- **Projection** (§16): `[martId]`, `[RideMart]` in its queries; upsert from a command `RideMart(id: RideMart.Id(id), rider: rider, status: status)` passing every non-optional field (E0305); `delete(martId)`.
- **Inner entity** (§10.7): `entity Trip.Offer` in its aggregate's context; private commands, events, errors, rules only; addressed inside the aggregate as `[offer]`, `[Offer]`, `[new Offer.Id].open(…)`. No machine or timeout of its own: the aggregate schedules a timer that names the inner id (`schedule(at: now + 31s, run: offerExpired(offerId: o))`).
- **Identifier strategies**: `id uuid`, `id sequence`, `id string`, `id KeyValue` (composite, made as `Shift.Id(ShiftKey(…))`). A `uuid`/`sequence` id comes from `new` or `@create`, never from a key (E0216).
- **Rule**: `rule perKm(cls RideStatus) decimal` — a pure function of the entity an extension may override.
- **Prepare** (§15.5): the first statement of a command; typed `let`s read by id, own-context queries and ACL queries, external queries; the body sees them read-only.

```rr
command(clerk) Book(tariff Tariff.Id)
  prepare
    let p Price = Tariff.rateOf(tariffId: tariff)
  priced(amount: p.amount)
```

- **External system** (§18): `external(role) System` with `request name(params[, timeout Timer.Id])` (fire after commit, the answer is a public command of that role) and `query name(params) Result` (synchronous, only from queries and `prepare`, `@cache`). **Fake** in `*.fake.rr`: `fake System` with fields, events, setup commands, request bodies that call model commands and query bodies that read the fields.
- **Native module** (§15.7): `native H3` with `type Cell` and `cell(lat float, lon float, res int) Cell`; called as `H3.cell(…)`.
- **Fan-out** (§15.8): `fanout(over: Unit.offline(atBase: base), run: deliver(text: body))`.
- **Timers**: `let t = schedule(at: now + 20s, run: expire())`, keep `t` in a field through an event, `cancel(t)`.
- **Traits** (§15.4): `trait Archivable<Who>` with fields, commands, events, errors, queries, machines; `aggregate Color(Archivable<Staff>)`; `Self` is the including type; project traits live in `src/traits/`.
- **Feature flag** (§23.4): `feature tips(since: date"2026-11-07")`; read as a `bool` (`if tips`), not in events; one flag per condition; tests switch it on with `@feature(tips)`.
- **Scopes** (§15.3): a pure body returning `true`, `false` or `&&`-joined field conditions over the type.

```rr
## Employees see the drivers of their bases
@default
scope EmployeeDrivers(me Employee) Driver
  let a = Employee.access(employeeId: me)
  if a.all
    return true
  return base in a.bases
```

- **Configurable roles**: `@configurable actor Employee(std.HasRoles<Role, admin>)` with `aggregate Role(std.Role<admin>)` (commands `Define`, `Grant`, `Revoke`, `GrantScope`, `RevokeScope`; `AssignRoles` on the actor); `permissions(DriverDesk, [Driver.Suspend, Driver.Reinstate])` names a group.
- **Sensitive data** (§20): `@sensitive` on the field and on every parameter it comes through, optional types, `forget(id)`.

## 6. Bounded contexts and ACLs

- Layout: `src/contexts/<Context>/` (model, `*.acl.rr`, screens, its own primitives, tests, fakes, `texts.*.rr`), `src/apps/<App>/app.rr`, `src/primitives/` (shared), `src/traits/`, `src/extensions/<name>/`. Folders inside a context only group files (the suffix is the kind); convention: `context.rr`, `model/`, `screens/`, `primitives/`, `acl/`, `tests/`, `demo/`, `perf/`, `i18n/`.
- A primitive that names a context's type is that context's own (`contexts/Booking/primitives/ride.rr`: `primitive RideMap binds(Trip)`, full name `Booking.RideMap`), seen only by its screens; a shared one in `src/primitives/` names no context type (E1425).
- A context's names are `Context.Type`; another context's model is visible **only in this context's ACL** (E1407). Roles are shared by the project.

```rr
# contexts/Drivers/organization.acl.rr: Drivers keeps its own copy of the bases
acl Organization
  actor Staff = Organization.Employee

  ## A base opened in Organization is a base drivers may work at
  on Organization.Base.opened
    [Base.Id(id)].record(baseName: baseName)

  ## The bases an employee reaches, as Drivers knows bases
  query staffBases(staffId Staff.Id) StaffBases
    let r = Organization.Employee.reach(employeeId: Organization.Employee.Id(staffId))
    return StaffBases(all: r.all, bases: r.bases)
```

- `on Source.Type.event` runs in the same unit of work (its error cancels the source command); the body sees the event's arguments and the source `id`.
- `actor X = Source.Actor` — the source caller acts as this context's actor with the same id.
- An ACL query translates the source's query results into own types; own queries, scopes and `prepare` call it by name, a command body may not.
- Translate an id 1:1 as `Ride.Id(id)` (only in ACLs and tests), a value with an own constructor, an enum by value names `CarClass(cls)`.

## 7. Interface

```rr
@title("Rides")
screen Rides
  Table(Ride.Board, onOpen: RidePage)
    Columns
      bookedAt
      rider
      status(StateBadge)
    RowActions
      Confirm(Ride.Cancel, label: "Cancel")

@title("Ride")
screen RidePage(rideId Ride.Id)
  Card(Ride.Card, live: true)
    rider
    status
    fare
    Actions
      Edit(Ride.Cancel)
  Timeline(Ride.History)
    text
    at

@title("Dispatch") @language(en)
app(dispatcher, admin) Dispatch
  default(Driver.Id, EntityPicker(search: Driver.Find(text: text), label: name))
  Menu
    Rides
```

- A layout line is a **primitive** `Table(Query, props)`, a **field** `rider` or `status(StateBadge)` (its primitive, else the type's default), or a **part** `Columns`, `Actions`, `RowActions`, `Filters`. Properties: `label: "…"`, `visible: cond`, `onOpen:`/`onDone: Screen` or `back`, the primitive's parameters. No styles, no loops, no expressions beyond conditions.
- **Binding** (§22.4): an argument comes from an explicit value, else the same-named value of the nearest scope (row → data → screen parameters, `me`), else an input; a command's target is the only `X.Id` in scope, else `me`, else a picker. In `app(Auth.User, Riders.Rider)` the caller is the user acting as the rider, so `me` targets the user's commands too (`Confirm(User.Leave)`). Name a query's value fields like the command's parameters, so an edit form fills itself.
- Access is the model's: a node whose method the caller may not call is hidden; `@when` hides a command in a state it does not allow.
- **Catalog** (`internal/std/ui.rr`, §22.8):

| Group | Primitives |
|---|---|
| Navigation | `Menu` (search and pins by the runtime), `MenuGroup(collapsed)`, `Tabs`, `Link`, `Toolbar`, `Row`, `Stack`, `Section` |
| Data | `Table<Row>(size, live, tone, pages)`, `List<Row>`, `Card<V>`, `Timeline<Row>`, `Chart<Row>(label, amount)`, `Map(…, fill)` (fill: the rest of the screen), `RouteMap`, `ZoneMap`, `CellMap`, `PolygonEditor`, `With<V>` (a query's data for the nodes inside, shown nowhere: a form inside starts from it), `OpenAs<V>(inApp, user, label)` (opens the app in a new tab acting as that user) |
| Field display | `Text`, `Tag`, `DateTime`, `StateBadge`, `Stepper`, `Countdown`, `KpiTile`, `Color`, `FileLink`, `Gallery`, `AudioPlayer`, `Fields`, `Items` |
| Commands | `Form`, `Edit` (button + dialog), `Confirm`, `Button` |
| Input | `TextInput`, `NumberInput`, `Checkbox`, `Select`, `MultiSelect`, `DateInput`, `TimeInput`, `DateTimeInput`, `WhenInput` (now, or a later day and time; empty is now), `DurationInput`, `ZoneInput`, `CountryInput`, `PhoneInput`, `ColorInput`, `MoneyInput`, `FileInput`, `FilesInput`, `PermissionTree`, `ScopeInput`, `WeekScheduleInput`, `Group`, `ListInput`, `EntityPicker<R, K>(search, key, label)` (opens on click; a key may be a code), `SuggestInput<R, K>(suggest, key, label)` (free text with suggestions) |

- An identifier input needs a picker: `default(Type.Id, EntityPicker(search: Type.Find(text: text), label: name))` in the app, the context or `src/primitives/`; `label`/`key` default to the first string field / the only field of the key type.
- **Texts** (§22.11): `@title` and layout strings are the base language; `texts de` blocks translate (`Ride.cancelled "Storniert: {why}"`, `RideRow.rider "Fahrgast"`); without a text a name reads in words.

```rr
texts en
  RideRow.rider "Rider"
  RideStatus.booked "Booked"
```

## 8. Tests

```rr
let r1 = new Ride.Id
let d1 = new Driver.Id

test "A dispatcher books a ride and the robot assigns a driver"
  given
    [d1].Hire(driverName: "Maria").as(admin)
    [r1].Book(riderName: "Emma", price: 12.50).as(dispatcher)
  when
    [r1].DriverFound(driverId: d1).as(matching)
  then
    Ride.Card(rideId: r1).as(dispatcher).matches(status: assigned, driver: d1)
    Ride.History(rideId: r1).as(admin).contains(text: "Booked for Emma")

test "A booking needs a rider and a price"
  when
    [r1].Book(riderName: " ", price: 0).as(dispatcher)
  then
    error(nameRequired())
    error(badPrice(price: 0))

test "A ride nobody takes is cancelled after 10 minutes"
  given
    [r1].Book(riderName: "Emma", price: 12.50).as(dispatcher)
  when
    clock(+10m)
  then
    Ride.Board().as(dispatcher).contains(rideId: r1, status: cancelled)
```

- `given`: public commands, `clock(±d)`, `let`, `for`, `while`, `if`; `when`: one command, one query or `clock`; `then`: `error(e(...))` (the set must match exactly), `notification(n(...), to: x)`, `request(System.req(...))` (contains), `Query(...).as(who).matches(field: v)`, `.contains(…)` / `.excludes(…)` over rows; after a `when` query — bare `matches`/`contains`.
- `.as(role | actorIdVariable)`; a fake is set up without `.as`: `Matching.Setup(…)`. A create command's id is the test's: `[r1].Book(…)`.
- Top-level `let`s are shared by the module's test files, which load in path order: a fixture can use only lets of earlier files (E0201) — put shared ones in an early file.
- Helpers: `file(name: "a.jpg", media: "image/jpeg", size: 1000)`, `faker.name()`, `.phone()`, `.pick(list)`, `.int(a, b)`, `.date(from, to)`; `range(n)`.
- `@invariant` above an error: it guards an invariant no public calls break; `--coverage model` asks no test for it (and lists it if a test gets it).
- A race between a command's `prepare` and its unit of work: `meanwhile` right after the `when` command (one with `prepare`, E0806) — its steps run as given steps in between, then the command's unit of work runs on what `prepare` read; `then` checks the guard it hits.
- Runs: `reasonrd test [--driver memory,api,web] [--coverage] [-v] [--run regex] <module>`; `--driver manual [--mode given|steps] [--ui build] [--notes run.md]` serves a checklist where a person picks any test and clicks each step through the apps (plan 0036); `--ui` serves the apps' own UI build; `-v` prints each step by its command's `@title`. Demos are `demo "Name"` with the steps as the body in `*.demo.rr`, load tests `*.perf.rr`.

## 9. What the language does not have

| Not there | Instead |
|---|---|
| `null`, implicit conversions, `int + decimal` | `T?` with `none`; `decimal(x)` |
| A conditional expression (`c ? a : b`, `if` as a value) | `let x = a` then `if c` / `x = b` |
| Lambdas, `map`/`filter`/`reduce`, list sorting, `replace`, `split`, `join`, `substring`, `indexOf` | `for` loops and `with`; a search with `.sort`; normalize text at input; a native module (§15.7) |
| Generics, inheritance, interfaces in business code | traits; generics only in primitive declarations |
| Exceptions, `try`/`catch`, cancelling an error | errors are collected and cancel the unit of work; another entity reacts through a command |
| Changing a field outside an event; `if`/calls/`now`/`new` in an event | raise an event with the computed values as parameters |
| Reading another entity's fields in a command; calling a query from a command or a rule (E0217, E0303) | `prepare` with a private query; pass the data as arguments; a field copy kept by events or an ACL |
| A query reading another type's records (E0510) | that type's query (often private) returning a value |
| A command returning a value; waiting for an external answer | a notification to the initiator; split into request + answer command |
| Deleting an aggregate | a flag (`removed`, `archived`); `forget(id)` for sensitive data; `delete` only for projection rows |
| Bulk updates, joins, `||` in a search, unbounded searches | one record per command (`fanout` for many); a projection for cross-entity search; `page` or `limit ≤ 100` |
| Top-level `entity`, `public`/`private`, tabs, `and`/`or` words | `aggregate`/`actor`, name case, 2 spaces, `&&`/`||` |
| A field, parameter and variable with one name (E0103) | distinct names: `driver = driverId` |
| Another context's types or calls outside the ACL (E1407) | the ACL: reactions, actors, ACL queries, id translation |
| Styles, sizes, loops, arbitrary expressions in a layout | primitives and their parameters; order a new primitive |
| Raw HTTP, SQL, files on disk, clocks, randomness in the model | external systems, the engine's stores, `file`, `now`, `new`, `faker` in tests only |

## 10. Diagnostics worth knowing

E0010 unnamed argument · E0103 name collision · E0201 unknown name · E0216 an id built from a non-key · E0217 a command reads another entity's field · E0219 an optional used unchecked · E0301/E0302 a field changed outside an event · E0303 a query, an external query or a rule called where it may not be · E0305 a projection row not written whole · E0501–E0510 search rules · E0705/E0706 an ambiguous or mistyped binding · E0714 a text placeholder that is not a parameter · E1231 `prepare` misuse · W1240 no index covers a search · E1270–E1273 machines · E1407 a foreign context outside the ACL · E1419 top-level `entity` · E1424 a create command on an id the caller sets. `reasonr diag explain <code>` explains each with a fix.
