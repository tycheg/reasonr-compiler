# Plan: optional search conditions, `value?`

| | |
|---|---|
| **Basis** | The author's question on the guide (2026-12-12): why `.where` and `.filter` are two, and a syntax to leave a condition out of the expression when its value is not given, as one would in C# |
| **Status** | Done 2026-12-12, unreleased (0.7.4); the author approved the proposal in the conversation |
| **Repositories** | `reasonr-compiler`, `reasonr-docs`, `reasonr-docs-ru`, `reasonr-skills`, `pilot-model`, `pilot-docs` |

---

## 1. The problem

A list screen has filters a user may leave empty: a doctor, a status, "from 14:00". Today a search says so with `.filter(doctor: ofDoctor)`: an equality, or `in` for a list, dropped when the value is `none`. It has three faults:

- **Only equalities.** "From a date" or "a sum from" cannot be optional: `.filter` has no ranges.
- **Two methods, two syntaxes**: `.where(doctor == x)` and `.filter(doctor: x)` say the same thing differently, and readers ask why there are two.
- **The obvious way is the wrong one.** `.where(ofDoctor == none || doctor == ofDoctor)` is how other languages write it (Entity Framework emits `@p IS NULL OR DoctorId = @p`), and it is the "catch-all query" every database handles badly: one plan for both cases, so no index.

C# has no syntax for it: people compose `if (x != null) q = q.Where(…)` or write a `WhereIf(cond, predicate)` helper.

## 2. The syntax

**`value?`** after an optional value in a condition of `.where`: when the value is `none`, the condition is dropped before the search.

```rr
query(receptionist) Visits(onDay date, ofDoctor Doctor.Id?, withStatuses list<Status>?, since timestamp?, pageReq PageRequest) page<VisitRow>
  return [Appointment]
    .where(day == onDay && doctor == ofDoctor? && status in withStatuses? && startsAt >= since?)
    .sort(startsAt)
    .page(pageReq)
    .select(…)
```

- Any operator: `==`, `in`, `<`, `<=`, `>`, `>=`; the value may stand on either side (`since? <= startsAt`).
- **Explicit.** A value that may be `none` without `?` is E0504: write `?` to drop the condition, check the value before the search when it must be there, or compare the field with `none` to find the records that have none. A condition is dropped only where its author wrote `?`, so a forgotten value never widens a search silently. E0504 has **no automatic fix**: in the pilot all three cases were "the records of the asker's account", where `?` would have shown every account's records to an asker without one; they now check the account first.
- **E0514**: `?` on a value that is never `none` (the fix removes it), on the field's side, or outside a search's `.where`.
- **`.filter` is E0513**, with a fix that rewrites it into `.where`: `.filter(doctor: ofDoctor, status: withStatuses)` → `.where(doctor == ofDoctor? && status in withStatuses?)`; a constant value gets no `?` (`.filter(archived: false)` → `.where(archived == false)`).
- **`x == none || field == x`** in `.where` stays E0501 (no "or"), and its fix is `field == x?`.
- A text search, `.where(byWords.matches(term))`, already matches everything for an empty term, as before.

## 3. How it runs

Nothing new below the checker: a condition with `?` is the optional condition `.filter` lowered to (`ir.Cond.Optional`), and the interpreter drops it when its value is `none` before it hands the search to the store; the store never sees it, so the index is chosen for the conditions that remain. The planner's index choice and W1240 treat it as `.filter`'s were treated.

## 4. Stages

| Stage | What |
|---|---|
| O1 | The compiler: `ast.OptionalExpr`, its parsing, printing and types; E0504, E0513 with its fix, E0514, the "or none" fix of E0501; explanations; `# want` tests; the cheat sheet, the recipes, the rules |
| O2 | The models: the pilot's `.filter`s rewritten by the fix, the clinic's, the skills' |
| O3 | The documentation: lesson 2.6 (one method, with examples), the queries page, the RFC's searches, the why page; Russian |
| O4 | Released with 0.7.4 |

## 5. Progress

Done 2026-12-12 on branches `where-optional` (on top of `tools-mcp`), unpushed: compiler (O1, with explanations and `# want` tests), engine (its filters model now has an optional range, `seats >= atLeast? && atMost? >= seats`), skills, pilot-model (34 `.filter`s rewritten by the fix; the three E0504 cases check the account first; the robot's searches name their ring of cells), pilot-docs, reasonr-docs and reasonr-docs-ru (lesson 2.6 rewritten, with a test of a range and an E0504 example). Checked: the compiler's and the engine's tests, the pilot's 676 + 680 tests on memory and through the API, the documentation checks with the local tools, the clinic and the five evaluations. pilot-docs' GitHub links still name v0.7.3 with the new lines: they move to v0.7.4 with the release.
