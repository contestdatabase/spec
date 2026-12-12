# The constraint catalogue

What belongs in `categories` instead of here is in
[`category-dimensions.md`](category-dimensions.md); what makes a QSO invalid is
in [`qso-validity.md`](qso-validity.md).

`constraints` is a **closed catalogue**: a list of typed entries. A `type` the
catalogue does not know is a validation error. Open keys cannot be validated,
and a logging program cannot react to something whose name it does not know.
A contest that needs something new extends the catalogue — as a change to this
standard with a version bump, not as a free field in a document.

---

## 1. The common envelope

Every entry:

```yaml
- type: <catalogue name>   # required
  applies_to: {...}        # optional, default: all categories
  except: {...}            # optional
  note: "..."              # optional, plain text
  <type-specific fields>
```

`applies_to` and `except` are **selectors**: an object of `ids` and/or
dimension names, keys combined with AND, list values an OR. In full in
[`category-dimensions.md`](category-dimensions.md), section 3.

```yaml
applies_to: { operator: single-op }
applies_to: { ids: [m2] }
applies_to: { assisted: false }
```

## 2. Enforceability

Every catalogue type carries a fixed level. It stands **in the catalogue**, not
in the document — it is a property of the type.

| Level | Meaning |
|---|---|
| `checkable` | A scorer can establish it from the log alone. |
| `declarable` | The entrant affirms it; it can only be verified with data outside the log. |
| `advisory` | Prose. Display only. |

This is the most important line of the catalogue: it tells a logging program
what it can *check* and what it can only *show*. Without it every constraint
looks equally binding, and half of them are not.

`qso_valid` has the same axis, with `checkable` and `advisory` only
([`qso-validity.md`](qso-validity.md), section 3).

## 2.1 Permission fields have three values, not two

IARU Region 1 allows self-spotting "on all media except the DX Cluster" —
neither fully nor not at all. With a boolean, a document would have to write
`true` and put the exception in a note, which is exactly backwards: a logging
program reads `true` and offers the one button the rules forbid.

> The field that carries the central permission of a type is called
> **`permission`** and has exactly three values: `permitted`, `forbidden`,
> `restricted`.
>
> `restricted` means **neither fully permitted nor fully forbidden.** A `note`
> is then **required**, and a logging program must not offer the function
> without showing the note.

```yaml
- type: self_spotting
  permission: restricted
  note: "permitted on all media except the DX Cluster (4.3)"
```

`permission` stands on `qso_alerting`, `self_spotting`, `remote`,
`multiplier_station`, `distributed_sites` and `post_contest_correction`. Fields
that only *qualify* a permission — `receivers_offsite`,
`new_multipliers_only`, `same_dxcc`, `same_zone` — stay boolean.

**Why no `except_media: [dx-cluster]`.** It would be more precise and would need
a closed vocabulary of media that nobody can close — DX cluster, skimmer, RBN,
chat, telephone, social media, and tomorrow something else. `restricted` fixes
the actual harm, the wrongly offered function, and leaves the detail where it
is honest: in the text.

## 3. The catalogue

Fourteen types.

### Time

#### `operating_time` — `checkable`

| Field | Type | |
|---|---|---|
| `max_total` | duration | maximum operating time (WPX: `PT36H`) |
| `min_off_total` | duration | minimum total off time (Helvetia: `PT6H`) |
| `min_off_period` | duration | from what length a gap counts as an off period (`PT60M`) |
| `max_off_periods` | number | maximum number of off periods |
| `must_be_logged` | boolean | off periods must be marked in the log. `false` does not mean "don't care" but: the off periods are read from the gaps in the log |
| `on_exceed` | vocabulary | what happens to contacts beyond `max_total`. One value: `qsos_do_not_count`. Without the key the sponsor says nothing about it |

**How operating time is counted stands here, not in the document.** The
constraint is `checkable`, and an unsettled way of counting sends two correctly
built scorers to different numbers. The rule follows ARRL's glossary and rule
1.1 of the Sweepstakes; IARU Region 1 writes the same rule for its 6-hour
section independently.

> Operating time begins with the **first logged contact**, not with the start
> of the contest period. It runs to the last contact, minus all off periods.
>
> An **off period** is a gap without a logged contact that is at least
> `min_off_period` long. A shorter gap is no off period and counts as
> operating time.
>
> Counting is by **contacts**, not by transmitting. Listening without working
> is not visible in a submitted log and is therefore not counted, even where
> the rules mean it too ("including listening and transmitting"). That half of
> the rule cannot be checked by a scorer and belongs in a `note`.

A log is the only truth a scorer has, and it contains only contacts.

**`on_exceed`.** What `max_total` means for the **points** is said by the
document, not by the catalogue:

```yaml
- type: operating_time
  max_total: PT24H
  min_off_period: PT30M
  on_exceed: qsos_do_not_count
```

`qsos_do_not_count`: contacts logged after the permitted operating time is used
up contribute to nothing, like an invalid QSO
([`qso-validity.md`](qso-validity.md), section 2). Two sponsors say it in so
many words (ARRL SS 1.2; IARU Region 1 for its 6-hour section).

It is declared per entry and is not the meaning of the type, because not every
sponsor says it: WPX and CQ WW set a maximum and say nothing about the score. A
normative meaning would put words into their mouths. Without the key, a scorer
reports the excess and leaves the score alone.

With `on_exceed`, `constraints` are an **input to scoring**. The separation
"constraints govern eligibility, scoring governs points" does not fully hold,
and time limits are the evidence. Better explicit here than implicit elsewhere.

It is not a `qso_valid` requirement, because it needs the operating time summed
over all previous contacts — the log as a whole and in order. The expression
language has nothing for that and gets nothing for it. `on_exceed` is a
declaration: the scorer knows how to count operating time, and the document
only says what follows.

#### `band_change_rate` — `checkable`

| Field | Type | |
|---|---|---|
| `max_changes` | number | permitted changes per window |
| `window` | duration | window size (`PT1H`) |
| `window_type` | `clock` \| `sliding` \| `unspecified` | **Required as soon as `window` is set.** WPX says "clock hour", CQ WW only "per hour" — a default would hide the ambiguity. `unspecified` means: the rules do not say, and a scorer must therefore not enforce this constraint |
| `min_dwell` | duration | minimum time on a band (CQ WW multi-single: `PT10M`). Stands alone, without `window` — then `window_type` is absent too |
| `per_transmitter` | boolean | applies per transmitter instead of per station |

**What a band change is stands here, not in the document.** ARRL defines it in
its glossary, CQ WW and WPX not at all, and the constraint is `checkable`:

> A band change consists of two consecutive **contacts** on different bands.
> 20 m, then 40 m, then 20 m again are two changes.

A band on which one listened but worked nothing does not exist for this rule.
That is the only way of counting that can be reproduced from a submitted log.

**Which window a change belongs to.** A change consists of two contacts, and
they can fall into different clock hours: the first at 13:58, the second at
14:03.

> A band change belongs to the window of the **later** contact.

The change happens when work begins on the new band; before that the station
only stopped. And it is the only way of counting in which a log can be walked
front to back without a closed window receiving a late entry. None of the rules
say it; at ten permitted changes per hour the edge regularly decides whether a
station broke the rule, so this standard decides.

### Signal

#### `signal_limit` — `declarable`

| Field | Type | |
|---|---|---|
| `max_signals` | number | simultaneous signals |
| `scope` | `per_band` \| `per_station` | **Required.** Multi-multi legally transmits on six bands, one signal each |

#### `multiplier_station` — `declarable`

A second station that may only work new multipliers (CQ WW multi-single).

| Field | Type | |
|---|---|---|
| `permission` | permission | see 2.1 |
| `new_multipliers_only` | boolean | |

### Location

#### `location_fixed` — `declarable`

| Field | Type | |
|---|---|---|
| `value` | boolean | one location for the whole contest |

#### `station_extent` — `declarable`

| Field | Type | |
|---|---|---|
| `max_diameter_m` | number | WPX: 500 |

#### `distributed_sites` — `declarable`

For multi-distributed entries.

| Field | Type | |
|---|---|---|
| `permission` | permission | see 2.1 |
| `same_dxcc` | boolean | all sites in the same DXCC entity |
| `same_zone` | boolean | all sites in the same zone |

#### `location_region` — `declarable`

Whether the contest requires a location in a particular region.

| Field | Type | |
|---|---|---|
| `required` | boolean | |
| `region` | string | free text; absent if `required: false` |

> On a `declarable` type, a text field is **explicitly free text**, and a
> condition or exception on it stands in the `note`.

ARRL Sweepstakes requires school-club stations to be on campus and waives it if
no such station exists (HCAT.4.4). Inventing a field for the conditional case —
`relative_to`, `unless` — would be structure for something nobody evaluates.
`declarable` means the entrant affirms it and no scorer verifies it; an
affirmation may be prose with an exception, as long as no machine reads it.

```yaml
- type: location_region
  applies_to: { station: school }
  required: true
  region: "the institution's campus"
  note: "a club may operate from an off-campus station only if no on-campus station exists (HCAT.4.4)"
```

"On campus" is thereby as much for a machine as "in Switzerland": nothing.

### Aids

#### `qso_alerting` — `declarable`

DX cluster, skimmer, RBN, CW decoder.

| Field | Type | |
|---|---|---|
| `permission` | permission | see 2.1 |

#### `self_spotting` — `declarable`

| Field | Type | |
|---|---|---|
| `permission` | permission | see 2.1; IARU Region 1 is the case for `restricted` |

#### `remote` — `declarable`

| Field | Type | |
|---|---|---|
| `permission` | permission | see 2.1 |
| `receivers_offsite` | boolean | receivers outside the station location |

### Log

#### `required_log_fields` — `checkable`

Fields a category requires in the log although they are neither sent nor
received. Here and not on the category: an obligation is no ranking property
([`category-dimensions.md`](category-dimensions.md), section 6).

| Field | Type | |
|---|---|---|
| `fields` | list of strings | WPX multi-two: `[transmitter]` |

#### `post_contest_correction` — `advisory`

| Field | Type | |
|---|---|---|
| `permission` | permission | see 2.1 |

### Equipment

#### `antenna` — `advisory`

Antenna restrictions as text (WPX `tb-wires`). Unstructured on purpose: the
wording differs per contest and cannot be checked anywhere.

| Field | Type | |
|---|---|---|
| `description` | string | |

## 4. Example

CQ WPX in catalogue form:

```yaml
constraints:
  - type: operating_time
    applies_to: { operator: single-op }
    max_total: PT36H
    min_off_period: PT60M

  - type: band_change_rate
    applies_to: { ids: [multi-one-high, multi-one-low] }
    max_changes: 10
    window: PT1H
    window_type: clock

  - type: band_change_rate
    applies_to: { ids: [multi-two] }
    max_changes: 8
    window: PT1H
    window_type: clock
    per_transmitter: true

  - type: signal_limit
    max_signals: 1
    scope: per_band

  - type: location_fixed
    value: true
    except: { station: distributed }

  - type: station_extent
    max_diameter_m: 500

  - type: distributed_sites
    applies_to: { station: distributed }
    permission: permitted
    same_dxcc: true
    same_zone: true

  - type: qso_alerting
    permission: permitted

  - type: self_spotting
    permission: forbidden

  - type: remote
    permission: permitted
    receivers_offsite: false

  - type: required_log_fields
    applies_to: { ids: [multi-two] }
    fields: [transmitter]

  - type: post_contest_correction
    permission: forbidden
```

Longer than an open map, and that is the point: every line can be checked and
evaluated by a logging program.

## 5. Overlays carry the same entries

An overlay that changes rules carries the same `constraints` block, not a
vocabulary of its own. It also carries the same selector: an overlay is not
open to every category — in CQ WW, WPX and ARRL DX every overlay is restricted
to single operators. `applies_to` and `except` have the same meaning and form
on an overlay as on a constraint. Without `applies_to`, the overlay is open to
all.

`applies_to` is something other than `eligibility`: the selector says which
**category** may choose the overlay, `eligibility` describes a property of the
**person** in prose (rookie, youth). Both may stand side by side.

```yaml
overlays:
  - id: classic
    label: "Classic Operator"
    applies_to: { operator: single-op }
    constraints:
      - type: operating_time
        max_total: PT24H
        min_off_period: PT60M
      - type: qso_alerting
        permission: forbidden
      - type: signal_limit
        max_signals: 1
        scope: per_station
```

An overlay with `constraints` changes rules; one with only `eligibility`
selects a ranking.

## 6. Static checks

The schema enforces the closed catalogue, the fields permitted per type,
`window_type` as soon as `window` is set, and `note` with
`permission: restricted`. Selector references are checks 1 and 2 in
[`GATES.md`](GATES.md); contradicting constraints are check 24.

## 7. Evidenced by

The catalogue grew on three contests, and the other three barely touched it:
ARRL DX not at all, ARRL SS in one place, IARU VHF in none — its complete 6-hour
rule (six hours, at most two parts, a break of more than two hours) falls into
`max_total`, `max_off_periods` and `min_off_period` without rest. The only crack
was self-spotting, and it was answered by a new value space (`permission`), not
a new type. One former type, a switch for own-team contacts, is gone: it is a
`qso_valid` requirement now.

## 8. Open

1. **`declarable` is the largest group.** If that does not change, a scorer
   checks almost nothing in the end, and the value lies in the display alone.
   Defensible, but it should be a conscious choice.
