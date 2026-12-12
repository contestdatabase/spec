# The operator profile

`me.*` is read in point and exchange rules. This document defines what it
holds. The format of a profile is
[`schema/operator.schema.json`](schema/operator.schema.json).

The profile has a **fixed core**, the same for every contest, and a
**contest-specific part** that the contest document declares itself. It is
declared rather than collected from the expressions, and a static check keeps
the declaration from drifting away from the expressions.

---

## 1. What the profile is

An **input to scoring**, on a par with the contest document and the log:

```
Contest document  ─┐
Operator profile   ─┼──> Reference engine ──> claimed_score + breakdown
Log                ─┘
```

It describes the station and the entry, not a single QSO. It is **not** part
of the contest document — the same document is scored for a thousand stations
with a thousand profiles. Each `conformance` case carries one, because a test
vector needs all three inputs.

## 2. Fixed core

Always present, independent of the contest.

| Field | Type | Required | |
|---|---|---|---|
| `call` | string | yes | the call sign used, portable identifier included |
| `category` | string | yes | an `id` from the document's `categories`, after expansion |
| `overlays` | list | no | `id`s from `overlays`, empty by default |

Everything else in the core **follows from `category`** and is not given
again: `operator`, `band`, `mode`, `power`, `assisted`, `transmitters`,
`station` and `time` stand in the category definition already. Written a second
time, there would be two truths.

So `me.power` is valid and reads the category.

## 3. Derived location fields

Derived from `call` through the document's datasets, not entered by the
entrant:

| Field | Source |
|---|---|
| `me.dxcc` | `resolve_country(me.call, cty)` |
| `me.cont` | `resolve_continent(me.call, cty)` |

Both may be **overridden**: portable operation or a site near a border can
differ from what the call sign says.

## 4. Contest-specific part

The document declares it in the block `operator_profile`:

```yaml
operator_profile:
  - name: zone
    type: enum
    vocabulary: cq-zones
    required: true
    used_for: exchange
  - name: country
    type: string
    derive: "resolve_country(me.call, cqww-countries)"
    used_for: scoring
```

| Field | |
|---|---|
| `name` | the name under `me.` |
| `type` | the same closed list as on an exchange element ([`element-types.md`](element-types.md)) |
| `vocabulary` | with `enum`: an entry in `scoring.reference_data` |
| `required` | whether the entrant must give it |
| `required_when` | required only under a condition, see 4.2 |
| `derive` | instead of an entry: one primitive call |
| `multiple` | `true` if the field holds a **list** of values; default `false`. See 4.1 |
| `length`, `unit` | as on an exchange element |
| `used_for` | `exchange` \| `scoring` \| `both` — informative |

Each field carries **exactly one** of `required`, `required_when` and `derive`.

`used_for` carries no meaning for the engine, but it tells a logging program
what a missing value costs: `exchange` means "you cannot send", `scoring` means
"the score will be wrong". On `me.locator` in IARU Region 1 it is `both`, and
that is a warning: the field enters every single point value
(`qrb(me.locator, received.locator)`), so a wrong value shifts all of them.

The block holds what the **entrant declares**, and nothing else. A value the
document fixes from the entrant's category (Sweepstakes' precedence) is not a
profile field but a `value` on the exchange element
([`category-dimensions.md`](category-dimensions.md), section 5). A term such as
"W/VE station" is not a profile field but a `definitions` entry with `me` in
`applies_to` ([`expression-language.md`](expression-language.md), 5.3).

### 4.1 List fields

A team is something the entrant declares, and it has several members:

```yaml
operator_profile:
  - { name: team_members, type: callsign, multiple: true, required: false, used_for: scoring }
```

`multiple` is **cardinality, not type**. The type stays one from the closed
list; `multiple: true` only says there are zero or more of them. There is no
type `list`, which would add an entry to the type list that carries no
structure.

> A `multiple` field the entrant does not give is an **empty list**, not an
> absent value.

That keeps `in` total: `x in []` is `false`, not `unknown`, and Helvetia's
own-team requirement holds for every entrant without a team instead of falling
into three-valued logic.

**Only in the profile, never on an exchange element.** A sent element carries
one value; a list cannot be sent.

### 4.2 Conditionally required fields

A W/VE station in ARRL DX **must** give its state or province and never sends
power; a DX station is the exact mirror. Which field is required depends on
another fact about the same entrant:

```yaml
operator_profile:
  - name: location
    type: enum
    vocabulary: arrl-mults
    required_when: "me.wve"
    used_for: exchange
  - name: power
    type: string
    unit: watts
    required_when: "not me.wve"
    used_for: exchange
```

`required: true` remains the short form for the unconditional case and the
normal one.

**Free of cycles by construction.** A `required_when` may read: the fixed core
(`me.call`, `me.category`, `me.overlays`), the derived location fields
(`me.dxcc`, `me.cont`) and `definitions` entries with `me` in `applies_to`. It
may **not** read another declared profile field. No chain can arise in which
two fields derive their obligation from each other, and the order of checking
is always the same: core → location fields → definitions → required check.

That carries the ARRL DX case completely: `me.wve` is a definition over
`dxcc`, `dxcc` comes from `me.call`, and `call` is core. The condition can be
evaluated before any declared field is filled in.

## 5. Declared, not collected — and checked against each other

The profile could be collected: every `me.X` can be gathered from the
expressions. It is declared anyway, for two reasons: the engine must validate
its input **before** it scores, and the author of the document knows what is
needed.

The price would be drift — the declaration says one thing, the expressions do
another. Gate 2 catches it statically: checks 8 and 17 in
[`GATES.md`](GATES.md). That a declared field nobody reads is only a warning is
deliberate: CQ WW's `me.zone` is never read by scoring, but no station can send
without it.

## 6. Examples

```yaml
# cq-ww-ssb
call: HB9HIL
category: so-high-ab
zone: 14
# derived: dxcc, cont; country from cqww-countries

# cq-wpx-ssb
call: HB9HIL
category: so-high-all
overlays: [classic]
# derived: dxcc, cont — no contest-specific field needed
```

WPX shows that the contest-specific part may be empty.

## 7. Open

1. **Multi-op.** `call` is one, but a multi-op entry has several operators,
   and overlays such as `rookie` or `youth` belong to a **person**, not to the
   station. Without consequence for a claimed score. An optional `operators`
   list would be the clean answer; not designed, because no contest needs it
   for scoring.
2. **Overriding `dxcc` and `cont`** is permitted but unchecked. An entrant
   could give themselves a more favourable continent. Irrelevant for a claimed
   score, relevant for adjudication — and adjudication is out of scope.
3. **`me.power` means two things.** As core, it reads the power class of the
   category (section 2). ARRL DX also declares a profile field `power`, the
   wattage a DX station sends. Proposal: the eight dimension names are
   reserved in the profile namespace, and the ARRL DX field is renamed.
4. **Where a sent element gets its value** is not stated — see
   [`element-types.md`](element-types.md), section 8. Helvetia sends `canton`
   without a declared profile field, so the engine cannot check that the
   entrant gave one.
