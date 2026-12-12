# The three gates — and what the schema covers of them

A document is published once it passes three checks.

| Gate | Question | Who checks |
|---|---|---|
| **1 — editorial** | Is the rule source cited? Is an interpretation marked as an interpretation? | a human |
| **2 — static** | Is the document internally consistent, without executing it? | schema **plus linter** |
| **3 — dynamic** | Does the reference engine reproduce the hand-calculated conformance cases? | engine (not yet built) |

The rest of this file concerns gate 2, specifically its uncomfortable half.

---

## What the JSON Schema checks

Everything that can be decided by looking at **one** object:

- required fields and the structure of each block
- the **closed constraint catalogue** — an unknown `type` is an error, and
  so is an unknown field for a given type
- the **seven element types**, and which extra fields are permitted on which
  (`length` on `string`/`callsign`/`locator`, `vocabulary` on `enum`, …)
- `length` on `locator` only with the four ADIF levels 2, 4, 6, 8
- the **eight category dimensions** including their value space, and that a
  category carries no other key
- the **three point forms** and no others
- `enforcement: advisory` **without** `when`, and `reason` always
- `permission: restricted` **only with** `note`
- `window_type`, as soon as `window` is set
- `primitives` as objects **with** `version`
- `derive` only writes to `worked.*` or `qso.*`, and the value is exactly one
  call without nesting
- paths in `dupe`, `value_of` and `multipliers[].source` are two levels deep
  and begin with a known namespace

This is verified in **both** directions: all six contests and the union must
pass, and each case in `tests/mutations.yaml` breaks a real document in
exactly one way and must **fail**. The second half is the one with teeth — a
schema that accepts everything passes the first effortlessly.

## What a JSON Schema structurally cannot check

Everything that weighs **two parts** of the document against each other.
JSON Schema has no cross-references; these checks need a linter. They are
listed here in full so the gap is named and does not arrive later as a
surprise.

### References

1. Every `id` in `applies_to.ids`, `except.ids` and in a `by_category` is a
   category `id` — **after** expansion.
2. Every dimension value in an `applies_to` or `except` occurs in at least one
   category, after expansion. A selector that matches nothing is almost always
   a typo.
3. Every `vocabulary` name of an `enum` element or profile field is listed in
   `scoring.reference_data`.
4. Every dataset argument of a primitive call is listed in
   `scoring.reference_data`.
5. Every primitive that is called is listed in `primitives:` — with a version
   that exists in this repo's `primitives/`, and with the number of arguments
   its contract takes.
6. Every `band_groups.X` and `mode_groups.X` is declared in `operating`.
7. Every group name in `by_group` comes from **one** declaration block,
   either entirely from `band_groups` or entirely from `mode_groups`.
8. Every `me.X` in an expression is core, a derived location field, declared in
   `operator_profile`, or a `definitions` entry with `me` in `applies_to`
   (error); every declared profile field is read in an expression or sent in
   `exchange` (warning).
9. Every `qso.X` that is read — in an expression, in `dupe`, in `value_of` or
   as a multiplier source — is written by a `derive`.
10. Every `overlays[].id` and every `categories[].id` is unique, also after
    expansion.
11. `native_token` is unique within `categories` and within `overlays`, each
    on its own.
12. Two elements of the same exchange branch never share a `name`.
13. `cabrillo_name` is `null` exactly when `log_format` is not `cabrillo`.

### The expression language

14. Every `when`, `expr`, `required_when`, `derive` and `formula` parses
    against the expression grammar — the condition grammar for conditions, the
    arithmetic grammar for `formula`. The schema only sees a string.
15. Every path begins with a permitted namespace and is exactly two levels
    deep. `sender.` only in `exchange[].when`; `worked.`, `received.` and
    `qso.` nowhere in `exchange`; paths in `definitions[].expr` carry no prefix
    at all. Every path names a field that exists: `received.X` is an element
    of some exchange branch, `worked.X` is `call`, a `derive` target or a
    definition, `qso.X` is a `derive` target.
16. Comparisons are type-strict: `'HB' == 14` is an error, not `false`. Every
    expression's result type fits its position (`expression-language.md`,
    section 5).
17. `required_when` only reads the fixed core, the derived location fields,
    and `definitions` — never another declared profile field. This rules
    out cycles by construction, but still needs to be checked.
18. A `definitions` rule does not call another one.

### Combinatorics and completeness

19. `expand`: every `{placeholder}` names a dimension that **this** `expand`
    enumerates, and every dimension it enumerates is set through its own
    field (`power: "{power}"`).
20. `by_category`: every category appears at most once, and, without a
    `default`, at least once. No category has the id `default`.
21. If an expression in `scoring` reads a `me.*` path, the document carries
    at least **two** conformance cases, and their profiles differ in at
    least one of the `me.*` fields that is read. `exchange` does not count
    towards this. A field that is not given but derived counts as differing
    when its source differs: a category dimension when `category` differs,
    `dxcc`, `cont` and a derived profile field when `call` differs (or the
    field is given explicitly), a definition when any field it reads
    differs.
22. Warning if a dimension is set in some, but not all, categories.
23. Warning if a dimension has the same value in every category that sets it
    and no constraint selects on it.
24. Warning if two constraints of the same type contradict each other for
    the same category.

### Instance against definition

25. Does `start_utc` fall on the weekday and time of day of
    `schedule.window.start`, does `end_utc` fall on the weekday and minute of
    `schedule.window.end` at second 59, and does start plus `duration` lie
    one second after `end_utc`?

### Editorial — gate 1, not checkable by any machine

26. `reason` names a specific place in the rules.
27. Where a document resolves an ambiguity in its source, a `note` says that
    it is an **interpretation**.
28. An `advisory` entry has evidence in the rulebook and is not the author's
    opinion.

---

## Consequence

Checks 1 to 25 belong to the reference engine (its own repository, in Go),
which does not implement them yet.

Until then: the schema catches the shape errors, a human catches the rest,
and this list says exactly where the boundary runs.
