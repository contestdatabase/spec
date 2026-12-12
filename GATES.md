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
2. Every `vocabulary` name of an `enum` element is listed in
   `scoring.reference_data`.
3. Every dataset argument of a primitive call is listed in
   `scoring.reference_data`.
4. Every primitive that is called is listed in `primitives:` — and with a
   version that exists in this repo's `primitives/`.
5. Every group name in `by_group` comes from **one** declaration block,
   either entirely from `band_groups` or entirely from `mode_groups`.
6. Every `me.X` in an expression is declared in `operator_profile` (error);
   every declared field is read somewhere (warning).
7. Every `overlays[].id` and every `categories[].id` is unique, also after
   expansion.
8. `native_token` is unique within `categories` and within `overlays`, each
   on its own.

### The expression language

9. Every `when`, `expr`, `required_when` and `formula` parses against the
   expression grammar — the condition grammar for conditions, the
   arithmetic grammar for `formula`. The schema only sees a string.
10. Every path begins with a permitted namespace and is exactly two levels
    deep. `sender.` only in `exchange[].when`; `worked.`, `received.` and
    `qso.` nowhere in `exchange`.
11. Comparisons are type-strict: `'HB' == 14` is an error, not `false`.
12. `required_when` only reads the fixed core, the derived location fields,
    and `definitions` — never another declared profile field. This rules
    out cycles by construction, but still needs to be checked.
13. A `definitions` rule does not call another one.

### Combinatorics and completeness

14. `expand`: every `{placeholder}` names a dimension that **this** `expand`
    enumerates.
15. `by_category`: every category appears at most once, and, without a
    `default`, at least once.
16. If an expression in `scoring` reads a `me.*` path, the document carries
    at least **two** conformance cases, and their profiles differ in at
    least one of the `me.*` fields that is read. `exchange` does not count
    towards this.
17. Warning if a dimension is set in some, but not all, categories.
18. Warning if a dimension is set that no constraint distinguishes on.
19. Warning if two constraints of the same type contradict each other for
    the same category.

### Instance against definition

20. Does `start_utc` fall on the weekday named in
    `schedule.window.start.weekday`, does the time of day match, and does
    start to end add up to the stated `duration`?

### Editorial — gate 1, not checkable by any machine

21. `reason` names a specific place in the rules.
22. Where a document resolves an ambiguity in its source, a `note` says that
    it is an **interpretation**.
23. An `advisory` entry has evidence in the rulebook and is not the author's
    opinion.

---

## Consequence

Checks 1 to 20 are code that does not exist yet. They belong to the
reference engine, which will be written in Go; when it gets built is not yet
decided.

Until then: the schema catches the shape errors, a human catches the rest,
and this list says exactly where the boundary runs.
