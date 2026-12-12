# The ACD expression language

Applies to every `when`, `derive`, `definitions`, `required_when` and
`formula` in an ACD document.

**Weak on purpose.** A sponsor submits a document, and every expression in it
is foreign code running in someone else's scorer. The language can do nothing
that a real contest does not need: no `eval`, no library, nothing
Turing-complete underneath.

**ACD is declarative, never executive.** Where a contest seems to compute
something, the question is whether the computation can be **named** instead of
written out. That rule made the language smaller, not larger: points that look
computed are a declarative point form (section 5.2), not arithmetic.

---

## 1. Two grammars

One grammar decides, the other computes, and they share no construct.

### 1.1 Conditions — `when`, `definitions`, `required_when`, `derive`

Boolean only. There are no arithmetic operators and no ordering comparisons.

```ebnf
expr        = or_expr ;
or_expr     = and_expr , { "or" , and_expr } ;
and_expr    = not_expr , { "and" , not_expr } ;
not_expr    = [ "not" ] , comparison ;
comparison  = primary , [ compare_op , primary ] ;
compare_op  = "==" | "!=" | "in" ;
primary     = literal | path | call | "(" , expr , ")" ;
call        = ident , "(" , [ expr , { "," , expr } ] , ")" ;
path        = ident , { "." , ident } ;
literal     = number | string | list ;
list        = "[" , [ expr , { "," , expr } ] , "]" ;
string      = "'" , { character } , "'" ;
number      = [ "-" ] , digit , { digit } , [ "." , digit , { digit } ] ;
ident       = letter , { letter | digit | "_" | "-" } ;
```

`number` stays as a **literal** (`received.zone == 14`), even though nothing
is computed.

To the **right of `in`** stands a literal list (`worked.dxcc in ['K', 'VE']`)
or a **path whose value is a list** (`worked.call in me.team_members`). A
dataset name is **not** a value of the language; membership in a dataset is
the primitive [`is_in_dataset`](primitives/is_in_dataset.md).

### 1.2 The overall formula — `formula` only

The only place with arithmetic. It knows no paths, no comparisons and no
primitives.

```ebnf
formula_expr    = additive ;
additive        = multiplicative , { ( "+" | "-" ) , multiplicative } ;
multiplicative  = formula_primary , { ( "*" | "/" ) , formula_primary } ;
formula_primary = number | aggregate | "(" , formula_expr , ")" ;
aggregate       = "sum(qso_points)" | "count(multipliers)" ;
```

### 1.3 Lexical rules, for both grammars

- `letter` is `a` to `z` and `A` to `Z`; `digit` is `0` to `9`.
- Whitespace between tokens carries no meaning.
- `and`, `or`, `not` and `in` are reserved and are never an `ident`.
- An `ident` may contain `-`, because dataset names do (`cqww-countries`).
  The condition grammar has no minus operator, so this is never ambiguous; a
  `-` directly before a digit begins a negative `number` only where a
  `primary` is expected.
- A string is anything between two `'`. It cannot contain a `'`; there are no
  escapes.
- Neither grammar has comments; YAML has them.

## 2. Types

Four, no more: **string**, **number**, **boolean**, **list**.

Where a value comes from decides its type:

| Value | Type |
|---|---|
| an element or profile field of type `serial` or `number` | number |
| an element or profile field of any other type | string |
| a profile field with `multiple: true` | list of the field's type |
| `band`, `mode`, `time`, `me.call`, `me.category`, `me.dxcc`, `me.cont`, `worked.call` | string |
| `me.overlays` | list of string |
| a category dimension read through `me.` | string, `me.assisted` boolean |
| a `definitions` entry | boolean |
| `band_groups.X`, `mode_groups.X` | list of string |
| a `derive` target or a primitive call | the return type of the primitive's contract; `callsign` and `locator` are strings |

No date arithmetic. ISO 8601 durations (`PT10M`) are strings, and constraints
read them, not expressions.

Comparisons are type-strict: `'HB' == 14` is a **validation error**, not
`false`. It is caught statically in gate 2, never at run time.

## 3. Namespaces

A closed list. A path that begins with anything else is a validation error.

| Prefix | Content | Available in |
|---|---|---|
| `me.` | the operator profile ([`operator-profile.md`](operator-profile.md)) | everywhere |
| `worked.` | the other station: fields derived from its call | everywhere except `exchange` |
| `received.` | what was received in the exchange | everywhere except `exchange` |
| `qso.` | derived values **of the contact**, belonging to neither station alone | everywhere except `exchange` |
| `sender.` | whoever is sending: bound to `worked` for the received exchange, to `me` for the sent one | **only** in `exchange[].when` |
| `band_groups.` | lists declared in `operating.band_groups` | everywhere |
| `mode_groups.` | lists declared in `operating.mode_groups` | everywhere |

In addition there are three free-standing values of the QSO itself: **`band`**,
**`mode`**, **`time`**.

`mode` is the mode as the log records it, in ADIF spelling (`SSB`, `CW`);
`me.mode` is the category dimension, in ACD spelling (`ssb`). The two are
different vocabularies and are never compared directly: a rule about the
QSO's mode reads `mode` against `mode_groups` or a literal list.

Paths are exactly two levels deep (`worked.dxcc`). Nothing needs more.

`qso.` exists because some values belong to the pair: the distance between two
locators is a property neither of one station nor of the other.

## 4. Functions

Only what the document declares under `primitives:` can be called. There are
**no** built-in functions.

`sum(qso_points)` and `count(multipliers)` in `formula` are not calls but two
fixed names for two fixed quantities; they take no argument.

A document cannot define functions. Recursion is therefore ruled out by
construction.

There is no `floor`, no `round`, no string function. Rounding a computed value
is a rule of the sponsor, not a property of the computation, and it is
**declared** in the point form (section 5.2). If a contest ever needs more than
the language offers, the answer is a **new primitive** with a contract and test
vectors (section 7), never a stronger language.

## 5. Result type per position

| Position | Expects | Example |
|---|---|---|
| `exchange[].when` | boolean | `sender.dxcc == 'HB'` |
| `qso_valid[].when` | boolean | `worked.wve != me.wve` |
| `qso_points[].when` | boolean | `worked.cont != me.cont and band in band_groups.low` |
| `qso_points[].then`, `else` | **point form**, see 5.2 | `6` · `{ by_group: { low: 6, high: 3 } }` · `{ value_of: qso.qrb, round: floor, plus: 1 }` |
| `multipliers[].when` | boolean | `not is_maritime_mobile(worked.call)` |
| `derive` | one primitive call, see 5.1 | `resolve_country(worked.call, cty)` |
| `definitions[].expr` | boolean, see 5.3 | `dxcc in ['K', 'VE']` |
| `operator_profile[].required_when` | boolean | `not me.wve` |
| `formula` | number, grammar 1.2 | `sum(qso_points) * count(multipliers)` |

### 5.1 `derive`

**Exactly one primitive call**, with no arithmetic and no nesting. A derived
field is a lookup or a transformation, not a computation written out.

The target is `worked.*` or `qso.*`.

```yaml
derive:
  worked.dxcc: "resolve_country(worked.call, cty)"
  qso.qrb: "qrb(me.locator, received.locator)"
```

A test such as `worked.dxcc in ['K', 'VE']` does not belong here; it is a
named term, see 5.3.

### 5.2 Point forms — `then` and `else`

Three forms, told apart by a reserved key:

```yaml
# 1 — a number
then: 6

# 2 — a mapping over a declared group
then: { by_group: { low: 6, high: 3 } }

# 3 — a transformation of a derived value
then:
  value_of: qso.qrb
  round: floor
  plus: 1
```

Form 3 contains **no expression**. `value_of` takes a path and nothing else;
the other keys come from a closed vocabulary:

| Key | Values |
|---|---|
| `value_of` | a path, usually into `qso.` |
| `round` | `floor` \| `ceil` \| `nearest` |
| `plus` | a number |

There is no `times`; no contest needs it.

The evaluation order of form 3 is fixed, because `floor` at a kilometre
boundary otherwise tips by a whole point: **first `value_of`, then `round`,
then `plus`.**

Form 2 keeps the two axes of a point table apart: the rule list carries the
case distinction (which kind of contact), the mapping carries the band logic.
Flattened into a plain rule list, a table of four rules becomes seven, and its
structure disappears.

> The keys of a `by_group` mapping are group names from **one** declaration
> block: either all from `band_groups` or all from `mode_groups`. A mixture is
> a validation error; a name declared in both blocks would otherwise be
> ambiguous.

A plain number is the short form for "the same in every group".

### 5.3 `definitions` — named terms

A rulebook defines terms in its glossary and uses them in several places. ARRL
DX defines "W/VE station" and needs it four times: who may work whom, who
sends what, what a multiplier is, and for the entrant's own side.

```yaml
definitions:
  wve:
    applies_to: [me, worked]
    expr: "dxcc in ['K', 'VE']"
```

The name becomes available under every prefix listed in `applies_to`:
`me.wve` and `worked.wve`. Inside `expr`, paths carry **no** prefix; they are
bound when evaluated — the same mechanism as `sender.` in `exchange`, the other
way round.

A named expression gives the language **no new capability**. Everything it
says may already stand in any `when`; it only gives a name to what would
otherwise be written out four times and drift apart.

`definitions` is **purely boolean** (grammar 1.1) and must not call another
definition. Recursion is ruled out here too.

> A `definitions` name is **local to its document**. A consumer may infer
> nothing from the name and must read the definition.

The evidence comes from one sponsor: ARRL DX defines "W/VE station" through two
DXCC entities, while ARRL Sweepstakes means a **different** set by the same
words — Hawaii is a DX station in ARRL DX and a full participant in
Sweepstakes. A shared collection of names would have silently done the wrong
thing exactly here.

## 6. Evaluation

- **Total.** Every expression terminates. There are no loops, no recursion, no
  back references.
- **Free of side effects.** An expression reads, it never writes. Two
  evaluations with the same input give the same result.
- **Order in `qso_points` and `exchange`:** the first matching rule wins, and
  the search stops there.
- **Absent values:** three-valued. A comparison with an absent operand yields
  `unknown`, not `false`, and `unknown` propagates through `and`, `or` and
  `not`. A rule matches only on exactly `true`. In full in
  [`absent-values.md`](absent-values.md); for `qso_valid` see also
  [`qso-validity.md`](qso-validity.md).

## 7. What the language deliberately cannot do

Assignment · loops · recursion · user-defined functions · lambdas · regular
expressions · string concatenation · dynamic field access (`worked[x]`) ·
import · file or network access · anything with a side effect · **arithmetic
and ordering comparisons outside `formula`** · aggregates over the log (see
`on_exceed` in [`constraint-catalogue.md`](constraint-catalogue.md)).

If a contest needs one of these, the answer is a **new primitive** — code in
the reference engine, with a contract and test vectors in this repository —
and not a stronger language.

## 8. Static checks

Gate 2 checks expressions without ever evaluating them: checks 4 to 9 and 14
to 18 in [`GATES.md`](GATES.md). Check 8 is the reason the operator profile
is declared rather than collected from the expressions: only then can the two
be held against each other.

## 9. Evidenced by

Every feature exists because a hand-transcribed contest needs it.

| Feature | forced by |
|---|---|
| `==`, `!=`, paths, string literals | helvetia |
| `and`, `in`, group access | cq-wpx-ssb |
| primitive call in `when` | cq-ww-ssb (maritime mobile) |
| second argument to a primitive | cq-ww-ssb (two country lists) |
| `by_group` as a point form | cq-wpx-ssb (points are a table) |
| namespace `qso.` | iaru-r1-145mhz (the distance belongs to the pair) |
| transformation point form | iaru-r1-145mhz (`floor` + 1) |
| named terms (`definitions`) | arrl-dx-ssb ("W/VE station", used four times) |
| arithmetic in `formula` | all six (`sum * count`) |
| lookup instead of `in` over a dataset | arrl-ss-ssb (85 sections) |
| document-local names | arrl-dx-ssb against arrl-ss-ssb |
| **arithmetic outside `formula`** | **nowhere — struck** |
| **`<`, `<=`, `>`, `>=`** | **nowhere — struck** |

## 10. Open

- **`ceil` and `nearest`** are the only unevidenced values in this document.
  A rounding vocabulary with one value is none, so they stay until a version
  decides to keep or strike them.
