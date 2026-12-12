# Plan: the syntax refactoring — calls and annotations instead of words

| | |
|---|---|
| **Basis** | [Roadmap](../roadmap.md), item 37. The author's requirements of 2026-11-29: the language drifts towards wordiness and natural language. It should read like a programming language: calls, one way to mark a declaration, symbols for logic. This is done before the pilot (pilot roadmap item 13), while changing the language is cheap. The old syntax stops working at once |
| **Status** | Approved 2026-11-29; [progress](0025-syntax-progress.md) |
| **Branch** | `pilot-features` in every repository with `.rr` sources |

---

## 1. Goal

One release changes the surface of the language and nothing below it:

- every construct that reads as an English sentence becomes a call, an annotation, a method chain or a symbol;
- every `.rr` file in the repositories is migrated by `reasonr fmt --migrate`;
- every example compiles to the same bytecode as before.

The features of plans 0026–0032 are designed directly in the new syntax.

## 2. Principles

1. **A declaration is a keyword, a name, a signature and a body:** `keyword Name(params) Type`, then the body indented. Nothing follows the signature on its line.
2. **A mark is an annotation, `@name` or `@name(args)`.** It goes on the line above a declaration, or in front of a parameter or a short field. The language's annotations and those of modules (plans 0026, 0030) share this one syntax.
3. **Behavior is a call with named arguments:** `schedule(at:, run:)` as today, `cancel(timer)`, `forget(id)`, `delete(row)`.
4. **A search is a chain of methods on its source:** `[Order].where(…).sort(…).page(…).select(…)`.
5. **Conditions are expressions:** `&&`, `||`, `!`, `!in`, `== none`.
6. **Layout nodes are calls:** `Primitive(binding, prop: value)`, with children indented below.
7. **Positional arguments** are allowed only in built-in functions, annotations and layout nodes, where the callee fixes the meaning: `desc(placedAt)`, `@unique(phoneTaken)`, `Card(Order.Card)`. Commands, events, values, notifications and errors keep named arguments.
8. **The words that stay** are those programmers read as code: `let`, `if`, `else`, `for … in`, `while`, `return`, `break`, `continue`, `in` as an operator, and the declaration keywords. The test structure `test`, `given`, `when` and `then` stays too.

## 3. The changes

### 3.1. Declarations

| Today | New |
|---|---|
| `phone string? personal` | `@personal phone string?` |
| `pickup Route? personal(customer)` | `@personal(customer) pickup Route?` |
| `(phoneNumber string personal)` | `(@personal phoneNumber string)` |
| `name string was fullName` | `@was(fullName) name string` |
| `index byCustomer(customer, placedAt desc)` | `index byCustomer(customer, desc(placedAt))` |
| `index byPhone(phone) unique phoneTaken` | `@unique(phoneTaken)` above `index byPhone(phone)` |
| `command(accountant) create Issue(…)` | `@create` above `command(accountant) Issue(…)` |
| `check amount >= 0` | `check(amount >= 0)` |
| `feature tips "2026-10-02"` | `feature tips(since: date"2026-10-02")` |
| `exclude test "T" because "R"` | `exclude(test: "T", reason: "R")` |
| `actor Auth.User as Customer` (ACL) | `actor Customer = Auth.User` |
| `extend screen MyOrder` + `in Actions` | `extend MyOrder.Actions` |

### 3.2. Statements and expressions

| Today | New |
|---|---|
| `driverOnTheWay(orderId: id) to customer` | `driverOnTheWay(orderId: id, to: customer)`; `to` is a reserved argument of every notification |
| `delete offerTimer` | `cancel(offerTimer)` |
| `delete [martId]` | `delete(martId)` |
| `forget id` | `forget(id)` |
| `a and b`, `a or b`, `not a` | `a && b`, `a \|\| b`, `!a` |
| `x not in xs` | `x !in xs` |
| `x is none`, `x is not none` | `x == none`, `x != none`; flow typing works on them as on `is` today |
| `if not [x]` | `if ![x]` |

Precedence follows RFC §8.1: `!` is unary at the level of `-x`, and `&&` binds tighter than `||`. Both stay lazy. The words `and`, `or`, `not` and `is` are no longer reserved.

### 3.3. Searches

```rr
return [Order]
  .where(customer == me)
  .sort(desc(placedAt))
  .page(pageReq)
  .select(OrderRow(orderId: id, status: status, price: price, placedAt: placedAt))
```

The chain has these methods:

- `.where(expr)`, which may repeat; the conditions join with `&&`;
- `.sort(key, desc(key), …)`;
- `.page(req)` or `.limit(n)`;
- `.select(V(…))`, last.

Inside them, bare names are record fields, as today. A chain line starts with `.`, so a chain wraps without parentheses. Plan 0026 adds `.filter()` and `.totals()`.

### 3.4. Apps, screens and primitives

| Today | New |
|---|---|
| `app(Staff, admin) Admin "Admin" auto` with `language en`, `platforms web` inside | `@title("Admin") @language(en) @platforms(web) @auto` above `app(Staff, admin) Admin` |
| `screen MyOrder(orderId Order.Id) "Order"` | `@title("Order")` above `screen MyOrder(orderId Order.Id)` |
| `default Customer.Id EntityPicker(search: …)` | `default(Customer.Id, EntityPicker(search: …))`; likewise `default(id, …)`, `default(enum, …)`, `default(value, …)`, `default(set<enum>, …)` |
| `Form Customer.OrderTaxi(orderId: new)` with a child `on done MyOrder` | `Form(Customer.OrderTaxi(orderId: new), onDone: MyOrder)`; `onDone: back` |
| `Confirm Order.Cancel if status in [searching, offered]` | `Confirm(Order.Cancel, visible: status in [searching, offered])` |
| `Edit Order.LeaveTip "Tip" if tips and status == paid` | `Edit(Order.LeaveTip, label: "Tip", visible: tips && status == paid)` |
| A field node `price Money "Price" if shown` | `price(Money, label: "Price", visible: shown)`; a bare `price` stays |
| A part node `Actions`, a primitive without arguments `Menu` | stays |
| `binds page<Row>` in a primitive | `binds(page<Row>)` |
| `part Filters binds params` | `part Filters(params)` |
| `children binds Row` | `children(Row)` |
| `event done` in a primitive | stays; the layout writes it as the property `onDone:` |

The properties of a node:

- `label:` is the text, a key of the texts files (RFC §22.11);
- `visible:` is the display condition;
- `on<Event>:` is a transition, one per event of the primitive;
- the primitive's own parameters are named arguments, as today.

### 3.5. Tests

| Today | New |
|---|---|
| `[c1].SignUp(phoneNumber: "…") as c1` | `[c1].SignUp(phoneNumber: "…").as(c1)` |
| `Order.Card(orderId: o1) as c1 matches (status: assigned)` | `Order.Card(orderId: o1).as(c1).matches(status: assigned)` |
| `error offerNoLongerValid` | `error(offerNoLongerValid)`; with arguments `error(cannotCancel(currentStatus: paid))` |
| `notification driverOnTheWay(orderId: o1)` | `notification(driverOnTheWay(orderId: o1))`; `to:` for another actor |
| `request Matching.findDriver(…)` | `request(Matching.findDriver(…))` |
| `time offset +60s`, `time passes 20s` | `clock(+60s)` |
| a `feature tips` line | `@feature(tips)` above `test "…"` |

## 4. The grammar

The new RFC §28.2 grammar replaces these productions; the rest stay.

```ebnf
decl          = { annotation } ( roleDecl | enumDecl | valueDecl | entityDecl | projectionDecl | featureDecl
              | externalDecl | fakeDecl | aclDecl | appDecl | screenDecl | primitiveDecl | defaultDecl
              | textsDecl | migrationDecl | testDecl | extendDecl | excludeDecl | letStmt ) ;
annotation    = "@" ident [ "." ident ] [ "(" [ arg { "," arg } ] ")" ] ;
arg           = [ ident ":" ] expr ;
featureDecl   = "feature" ident "(" "since" ":" expr ")" NL ;
excludeDecl   = "exclude" "(" "test" ":" string "," "reason" ":" string ")" NL ;
checkDecl     = "check" "(" expr ")" NL ;
member        = { annotation } ( fieldDecl | indexDecl | commandDecl | eventDecl | notificationDecl
              | errorDecl | queryDecl | ruleDecl ) ;
fieldDecl     = ident type [ "=" expr ] NL ;
indexDecl     = "index" ident "(" indexKey { "," indexKey } ")" NL ;
indexKey      = path | "desc" "(" path ")" ;
commandDecl   = "command" [ access ] ident params NL block ;
param         = { annotation } ident type [ "=" expr ] ;
actorAs       = "actor" ident "=" ident "." ident NL ;
extendDecl    = "extend" TypeName [ "." TypeName ] NL INDENT { member | onDecl | node } DEDENT ;
appDecl       = "app" access TypeName NL [ INDENT { defaultDecl | node } DEDENT ] ;
defaultDecl   = "default" "(" ( type | "id" | "enum" | "value" | "set" "<" "enum" ">" ) "," TypeName [ args ] ")" NL ;
screenDecl    = "screen" TypeName [ params ] NL INDENT { node } DEDENT ;
node          = ( TypeName | ident ) [ "(" [ nodeArg { "," nodeArg } ] ")" ] NL [ INDENT { node } DEDENT ] ;
nodeArg       = binding | ident ":" ( expr | binding | "back" ) ;
primItem      = "binds" "(" bindKind ")" NL | "children" "(" partKind ")" NL
              | "part" TypeName [ "(" partKind ")" ] NL | "event" ident [ params ] NL ;
callStmt      = [ ref ( "." | "?." ) | TypeName "." ] ident args NL ;
deleteStmt    = "delete" "(" expr ")" NL ;          (* a projection row *)
searchExpr    = "[" TypeName "]" { "." searchCall } ;
searchCall    = ( "where" | "sort" | "page" | "limit" | "select" ) "(" [ expr { "," expr } ] ")" ;
testDecl      = "test" string NL INDENT { letStmt } [ "given" steps ] [ "when" steps ] [ "then" checks ] DEDENT ;
step          = callExpr [ ".as" "(" accessName ")" ] NL | "clock" "(" expr ")" NL | letStmt ;
check         = callExpr [ ".as" "(" accessName ")" ] ".matches" "(" args ")" NL
              | ( "error" | "notification" | "request" ) "(" expr [ "," "to" ":" expr ] ")" NL | expr NL ;
expr          = (* §8.1 with "&&", "||", "!", "!in"; "and", "or", "not", "is" removed;
                   cancel(t), forget(x) as built-in calls *) ;
```

The built-in annotations of this plan:

- `@personal`, `@personal(path)` and `@was(name)` on fields and parameters;
- `@unique(error)` on indexes;
- `@create` on commands;
- `@title(text)` on apps and screens;
- `@language(code)`, `@platforms(…)` and `@auto` on apps;
- `@feature(name)` on tests.

An unknown annotation is an error in this release. Plan 0026 opens annotations to modules and adapters.

## 5. Decisions

| # | Decision |
|---|---|
| 1 | **The old syntax is rejected at once.** There are no outside users. The compiler of the new release reports an old construct with error E0022 "the old syntax: run `reasonr fmt --migrate`" |
| 2 | **`reasonr fmt --migrate`** keeps the current parser as `internal/legacy` (the parser of v0.2 with its AST) and prints the AST in the new syntax with the new printer. Comments are carried over by position, as `fmt` does today. It is idempotent: a file already in the new syntax is printed unchanged. `--migrate` also rewrites `.rr` blocks in Markdown files given as arguments |
| 3 | **The AST is extended, not reworked:** `Annotations []Annotation` on declarations, members and parameters. The old flags (`Personal`, `Was`, `Unique`, `Create`, `Desc`) are filled from annotations by the parser, so `sema` and `lower` do not change. Layout node properties fill the same fields the old trailing parts filled (label, condition, transitions) |
| 4 | **The check of the migration** is the bytecode hash. For every model in the repositories, `reasonr build` before and after `--migrate` gives the same program hash: bytecode, schema, UI program and API contract |
| 5 | **The order**: the compiler with `--migrate`; then the compiler's own `.rr` files (examples, testdata, `std/ui.rr`) and the RFC; then the engine's test models, the web tests, the auth module, the dist integration tests and the pilot model; then the LSP and the VS Code grammar |
| 6 | Diagnostic positions move with the syntax. Golden files of diagnostics are regenerated, and their codes and messages are compared, not their columns |

## 6. Stages

| Stage | Content | Done when |
|---|---|---|
| S1 | The lexer (`@`, `&&`, `\|\|`, `!`, `!in`), the new parser, the AST annotations, the printer, `internal/legacy` and `fmt --migrate` | The parser and format golden files in the new syntax; `--migrate` of every compiler `.rr` gives the same hash |
| S2 | The compiler's `.rr` files, the Go tests with model sources in strings, `std/ui.rr`, the RFC chapters and their example models (`cd docs && go test . -update`) | `make check` of the compiler |
| S3 | The other repositories: the engine's test models and Go strings, the web tests, the auth module, dist, the pilot model; the LSP (completion of annotations and chain methods) and `editors/vscode` | `make check` in each repository; the pilot's tests pass |

## 7. Tests

- **Parser golden files**: every production in the new syntax, and the errors with E0022 for each old construct.
- **Format golden files**: wrapping of long chains, annotations, nodes.
- **`--migrate`**: every `.rr` file of the repositories migrated, and the hash compared with the old build. Idempotence: a second run changes nothing.
- **The fuzz corpora** of the parser and the formatter are migrated, and the fuzz tests run on the new syntax.
- **The LSP**: hover, completion, rename and go-to-definition on the new constructs.
