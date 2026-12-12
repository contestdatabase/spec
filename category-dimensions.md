# Category dimensions

Defines what belongs in `categories` and what in `constraints`.

Without a rule, the same fact lands on a different side in each contest:
cluster use is a constraint in one, a dimension with its own ranking in
another. A logging program reading three ACD documents would need three code
paths for the question "may I use the cluster here?" — exactly what the format
is meant to prevent.

---

## 1. The rule

Three sentences.

**(1) A category dimension says only against whom an entry is ranked.** It
never says what is permitted.

**(2) What is permitted stands only in `constraints`.** Always, in every
contest, without exception — even where the same fact is already a dimension.

**(3) If a dimension restricts what is permitted, the restriction is a
constraint with `applies_to` on the dimension value.** Not a property of the
category.

On (2): CQ WW does not rank assisted and non-assisted entries separately
*instead of* having a cluster rule, but *in addition* to it. The contest has
both. A document that makes `assisted` a dimension and drops the cluster rule
leaves a logger to guess from the category name what it may do — domain
knowledge outside the document.

## 2. The dimensions

A closed list. A dimension is a property the **entrant states when
submitting**. The usual sign of that is a `CATEGORY-*` header in Cabrillo, but
the sign is not the thing (see below).

Values follow the Cabrillo specification of the WWROF,
<https://wwrof.org/cabrillo/cabrillo-v3-header/>.

| ACD field | Cabrillo header | permitted values |
|---|---|---|
| `operator` | `CATEGORY-OPERATOR` | `single-op`, `multi-op`, `checklog` |
| `band` | `CATEGORY-BAND` | `all`, `160m` … `241g`, `light`, `vhf-3-band`, `vhf-fm-only` |
| `mode` | `CATEGORY-MODE` | `cw`, `digi`, `fm`, `rtty`, `ssb`, `mixed` |
| `power` | `CATEGORY-POWER` | `high`, `low`, `qrp` |
| `assisted` | `CATEGORY-ASSISTED` | `true`, `false` (Cabrillo: `ASSISTED` / `NON-ASSISTED`) |
| `transmitters` | `CATEGORY-TRANSMITTER` | `one`, `two`, `limited`, `unlimited`, `swl` |
| `station` | `CATEGORY-STATION` | `distributed`, `fixed`, `mobile`, `portable`, `rover`, `rover-limited`, `rover-unlimited`, `expedition`, `hq`, `school`, `explorer` |
| `time` | `CATEGORY-TIME` | `6-hours`, `8-hours`, `12-hours`, `24-hours` |

The order of this table is normative: it is the order in which `expand`
enumerates ([`document-structure.md`](document-structure.md), section 1).

ACD writes the values in lower case, Cabrillo in upper case. The mapping is
mechanical and is not decided per document.

**Informed by Cabrillo, not bound to it.** Cabrillo's vocabularies change: for
`CATEGORY-OVERLAY` alone, `YOUTH` was added in 2021, `OVER-50` was removed and
`YL` added in 2023. A value that ACD documents carry must not disappear because
another body tidies its list. A change in Cabrillo is a **reason** to review the
ACD list, never an automatic import.

**A dimension is set when the entrant states it**, even if every entrant states
the same value and the dimension separates no ranking. `mode: ssb` therefore
stands in every category of a single-mode contest, because the submission
header asks for it; `station: fixed` stands nowhere, because nobody states it.
A constant dimension is conspicuous, not wrong: gate 2 warns about a constant
dimension that no constraint selects on.

`CATEGORY-OVERLAY` is the ninth header, but it has a block of its own in the
model, because an overlay can change rules and a dimension never does.

Anything not in this table is no dimension. `remote`, for example, is ranked
separately by none of the contests and stays a pure constraint.

### The entrant's statement is the measure, not a log format

The IARU Region 1 VHF contest submits **EDI** (REG1TEST), not Cabrillo. Its
header field `PSect` carries a single token chosen by the sponsor — `SOLP`
folds operator count and power class into four characters — from which the
dimensions cannot be derived and which cannot be built from them. The mapping
ACD → Cabrillo is mechanical, ACD → EDI is not.

The list is therefore grounded in the **entrant's statement**; Cabrillo and EDI
are two forms of the same statement. Two fields carry the difference:

```yaml
identity:
  log_format: edi            # cabrillo | edi

categories:
  - id: so-lp
    operator: single-op
    power: low
    native_token: SOLP       # what goes into PSect or CATEGORY-*
```

`native_token` stands only where the mapping is **not** mechanical. A Cabrillo
contest omits it, because its headers follow from the dimensions; an EDI
contest writes it, because nobody could guess `SOLP`. It is an output detail and
never an input to scoring — no expression may read it.

ARRL Sweepstakes ranks school-club entries by kind of institution (HCAT.4.1),
and there is no header for that. It is not a counterexample: the institution
type stands in no header, no log and no entry form. The sponsor derives it from
what it knows about the institution and groups its results accordingly. How a
sponsor groups results is not a statement of the contest document.

### Overlays

An overlay `id` is **free ACD vocabulary**, like a category `id`. What goes
into the submission header is said by `native_token` — the same field with the
same meaning as on a category.

```yaml
overlays:
  - id: classic
    native_token: CLASSIC        # mechanical, could be omitted
  - id: limited-antennas
    # no native_token: the sponsor names none
```

A missing `native_token` means there is no value for this overlay in the log
format. ARRL's Limited Antennas overlay is such a case: neither the Cabrillo
specification nor ARRL's own rules name a header value. That is a **true
statement about the world**, and preferable to an invented
`LIMITED-ANTENNAS` a log robot would reject. It also makes documents immune to
Cabrillo's tidying: had `over-50` been an `id`, its removal would have broken
documents.

(`LIMITED`/`UNLIMITED` exist in Cabrillo, but on `CATEGORY-TRANSMITTER` — a
different field, and in ACD already the dimension `transmitters`.)

## 3. `applies_to` and `except` are selectors

For sentence (3) to be writable at all, a constraint must be able to name a
dimension value. Category ids alone do not do it: CQ WW's non-assisted entries
are 21 ids.

```yaml
applies_to:
  ids: [m2]            # explicit category ids
  operator: single-op  # or any dimension name from section 2
  power: [high, low]   # a list is an OR within the key
```

- Several keys are combined with **AND**.
- Without `applies_to`, the constraint applies to all categories.
- `except` has the same form and is subtracted afterwards.

An object rather than a plain list, because in `[single-op]` one cannot see
whether `single-op` is an id or a dimension value. Today that does not collide;
tomorrow a category is named so.

### A selector compares what is declared, nothing else

In IARU Region 1 the five sections SO, MO, SO-LP, MO-LP and 6H **do not
partition the entrants**. A single operator with 100 W may choose SO or SO-LP;
6H is open to single and multi operators alike. `so` therefore sets no `power`,
and `6h` no `operator`.

Does `applies_to: { power: low }` match the category `so`?

> **No.** A selector compares **declared** values. A category that does not set
> a dimension is matched by no selector over that dimension — neither by
> `applies_to` nor by `except`.

The other reading is more intuitive and therefore the dangerous one: `so` is
open to all powers, so also to low, so a low-power constraint would apply
there. On the merits that is wrong — the antenna restriction is part of the
definition of the **section** SO-LP and does not apply to a 100 W entrant in SO.

There is no `power: any`. It would cost every dimension an extra value that no
log format knows, and create a second way of saying nothing. Instead, gate 2
warns when a dimension is set in some but not all categories — the rare case
in which "open to all" and "forgotten" look the same, and which a human should
look at.

**A selector is not an expression.** It is data matching; the three-valued
logic of [`absent-values.md`](absent-values.md) does not apply to it. Absence
never matches, in either direction, not through `except` either.

## 4. Written out: CQ WW

```yaml
categories:
  - id: so-{power}-ab
    label: "Single Operator All Band {power}"
    operator: single-op
    assisted: false        # ranking only
    expand: { power: [high, low, qrp] }
  - id: soa-{power}-ab
    label: "Single Operator Assisted All Band {power}"
    operator: single-op
    assisted: true
    expand: { power: [high, low, qrp] }

constraints:
  - type: qso_alerting
    applies_to: { assisted: false }
    permission: forbidden
  - type: qso_alerting
    applies_to: { assisted: true }
    permission: permitted
```

Two entries instead of one, because the contest really has two rules here. A
logger looks up its category and gets the answer without knowing what
"assisted" means.

The redundancy between `assisted: false` and `permission: forbidden` is
intended. They are two statements — ranking and permission — that happen to
coincide here. Gate 2 can hold them against each other and warn when they
contradict.

## 5. Values keyed by category

Some property of an exchange element depends on the **sender's** category:

- **cq-wpx-ssb:** whether the serial number runs per band or per contest is
  decided by the entrant's own category.
- **arrl-ss-ssb:** the precedence the entrant *sends* follows from its own
  category. Rule 4.2 prints the table: `Q` for single operator QRP, `A` for
  low, `B` for high, `U` for all three unlimited classes, `M` for both multi
  classes, `S` for school club.

One mechanism carries both: `by_category` is a wrapper that may stand wherever
a scalar stands otherwise.

```yaml
exchange:
  - send:
      - name: precedence
        type: enum
        vocabulary: ss-precedence
        value: { by_category: { so-qrp: Q, so-low: A, so-high: B,
                                sou-qrp: U, sou-low: U, sou-high: U,
                                ms-low: M, ms-high: M, school: S } }

      - name: serial
        type: serial
        start: 1
        scope: { by_category: { default: per_contest, multi-two: per_band } }
```

It is **pure data** — a map from category id to a value, no expression, no
call. The key `default` applies to every category not named; it is therefore
reserved and cannot be a category id.

**A wrapper, not one special field per property.** An `X_by_category` per
property grows with every new property, and each needs schema rules of its own.
The wrapper needs them once: where a scalar is permitted, `{ by_category: … }`
is permitted too.

**Not `derive`.** `derive` is exactly one primitive call and stays so. A lookup
table is no call, and putting it there would blur the line between looking up
and computing.

**Not reversible, on purpose.** Six precedence letters cover nine categories,
because `U` and `M` each fold several power classes. A receiving station
**cannot** reconstruct the other station's category from its precedence.
`by_category` is a mapping away from the category, never towards it.

## 6. Obligations are constraints

"Multi-two must record in the log which transmitter made the QSO" says nothing
about against whom an entry is ranked; it is an obligation. By sentence (2) it
is a constraint:

```yaml
- type: required_log_fields
  applies_to: { ids: [multi-two] }
  fields: [transmitter]
```

## 7. What is explicitly not a constraint

`power_classes` stays where it is. The wattage behind `high` is not a rule with
a scope but the definition of a dimension value — the role `band_groups` and
`mode_groups` play for theirs. A reference, not a constraint.

## 8. `eligibility` — who may enter

Some conditions are not operating rules but conditions for entering a category
at all. ARRL Sweepstakes' school club may only be operated by students, faculty
and staff of the institution (HCAT.4.2).

> `eligibility` stands on a **category** and on an **overlay**, with the same
> meaning: prose about a property of the **person**, not of the operation.

```yaml
- id: school
  label: "School Club"
  operator: multi-op
  station: school
  eligibility: >
    operated only by currently enrolled students, faculty and staff of the
    institution; alumni may participate but not alone (HCAT.4.2)
```

What the entrant may *do* is a constraint. What the entrant must *be* is
`eligibility`. Everything a scorer could check belongs on the first side;
`eligibility` is prose by construction and never evaluated, the same level as
`advisory`. The campus requirement of the same category is no question about a
person and therefore a constraint (`location_region` in
[`constraint-catalogue.md`](constraint-catalogue.md)).

## 9. Static checks

The schema enforces the dimension list, the value space of each dimension, and
that a category carries no key other than `id`, `label`, `note`, `expand`,
`eligibility`, `native_token` and the dimensions. The checks that weigh parts of
the document against each other are checks 1, 2, 10, 11 and 19 to 24 in
[`GATES.md`](GATES.md).

## 10. Open

1. **The dimension list is evidenced by six contests**, all of them HF or VHF
   contests of European and North American sponsors. Whether a dimension exists
   that occurs only outside this sample is open — and would be a change to this
   standard, not a freedom of the document.
2. **`by_category` with `expand` is verbose.** After expansion a document with
   42 categories may need 42 keys, unless `default` covers most of them. A
   selector as key would be shorter and bring back exactly the ambiguity that
   made `applies_to` an object. Deliberately not done; to be revisited when a
   real document becomes unreadable over it.
