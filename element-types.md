# Element types

Applies to every element in `exchange` and to every contest-specific field in
`operator_profile`.

**An element describes what is sent.** It never describes how a value is to be
rewritten.

---

## 1. The seven types

A closed list. A `type` not listed here is a validation error; a new type is a
change to this standard with a version bump, not a free field in a document.

| `type` | what it is | extra fields | evidenced by |
|---|---|---|---|
| `rst` | signal report, follows the mode: `59` on SSB, `599` on CW | — | all six |
| `serial` | a running number | `start`, `min_digits`, `scope` | cq-wpx-ssb |
| `enum` | one value from a named vocabulary | `vocabulary` (required) | helvetia |
| `number` | a number | `unit` | — (see section 8) |
| `string` | free text | `length`, `unit` | arrl-ss-ssb (check), arrl-dx-ssb (power) |
| `callsign` | a call sign | `length` | arrl-ss-ssb |
| `locator` | a Maidenhead locator | `length` | iaru-r1-145mhz |

On **every** type: `name` (required), `value` (section 4), `note`.

`enum`, `callsign` and `locator` are not conveniences over `string`. They carry
structure a logging program needs: a vocabulary to look up, a call sign to
compare, a locator to compute with. Written as `string`, exactly that would be
lost.

**`callsign`:** in ARRL Sweepstakes the call sign is a *sent exchange element*,
not merely the identity of the other station. It therefore stands in the
`send:` list, because the rules require it — see section 5 for why this does
not make the dupe key ambiguous.

**`locator`:** ADIF has the data type `GridSquare`, "a case-insensitive
2-character, 4-character, 6-character, or 8-character Maidenhead locator".
`enum` is out (32,400 squares per field at six characters, and nobody publishes
them as a list), and as `string` the value would lose the structure `qrb`
computes from.

## 1.1 Relation to ADIF

ADIF 3.1.7 is the cross-check for this list: it is the format in which a
logging program actually stores the contact. Where ADIF has an answer, it is
taken; where it has none, that is written down here.

| ACD | ADIF | |
|---|---|---|
| `enum` | `Enumeration` | identical |
| `number` | `Number` | identical |
| `string` | `String` | identical |
| `locator` | `GridSquare` | identical, see section 2 |
| `serial` | **none** — `STX`/`SRX` are `Integer` | |
| `rst` | **none** — `RST_SENT`/`RST_RCVD` are `String` | |
| `callsign` | **none** — `CALL` is `String` | |

ADIF has fixed field names — `CALL`, `RST_SENT`, `STX`, and for Sweepstakes
even `CHECK` and `PRECEDENCE`. The meaning lives in the field **name**, so
`String` suffices as a type. ACD's `exchange` is the opposite: a list of
elements the sponsor names freely. What ADIF carries in the field name, ACD
must carry in the type; otherwise a logging program would not know that
`{ name: nr, type: string }` is a running number. `serial`, `rst` and
`callsign` name exactly the concepts ADIF names, one level down.

What ADIF does not have, and what follows from it:

- **No way to constrain the shape of a value.** No `length`, no `pattern`.
  ADIF states shape either in the data type (`Date`, `Time`, `GridSquare`) or
  as prose. ACD's `length` (section 2) goes beyond ADIF, because ACD's types
  are generic where ADIF's fields are specific, and prose checks nothing.
- **No definition of a valid call sign**, and no statement whether `W1AW` and
  `W1AW/7` are the same call. The rule "never normalise silently"
  (section 5) stands on its own reasoning.
- **No field for power as text.** `TX_PWR` is a `Number` "in Watts". ARRL DX's
  `59 KW` has no place in ADIF except `SRX_STRING`. ADIF does not invent a
  union type either.

## 2. `length` — the one shape constraint

ARRL Sweepstakes needs a two-character check whose leading zero counts (`05`,
not `5`), IARU Region 1 a six-character locator. One field serves both:

```yaml
- { name: check,   type: string,  length: 2 }
- { name: locator, type: locator, length: 6 }
```

`length` is an **exact** character count, not a minimum and not a maximum. It
is permitted on `string`, `callsign` and `locator`; on `number`, `rst`, `enum`
and `serial` it is an error — the type or the vocabulary already fixes the
shape there, and `serial` has `min_digits`.

**On a typed value, `length` means resolution.** A locator has two, four, six
or eight characters, and which step a contest requires says how precise its
computation is. The structure comes from the type, the resolution from
`length`. On `locator` exactly **2, 4, 6 and 8** are permitted — the four steps
of ADIF's `GridSquare`. ADIF puts ten- and twelve-character locators into a
second field (`GRIDSQUARE_EXT`); should a contest ever need them, the answer is
the same split, not a fifth step.

**There is no `pattern`.** A regular expression would be the more general
answer and is still the wrong one. The expression language forbids regular
expressions because a submitted document would otherwise carry foreign code
into the scorer ([`expression-language.md`](expression-language.md),
section 7). That does not depend on whether the expression stands in a `when`
or in an element field. A character count, by contrast, is a **fact**: it can
be looked at, it has no run time, and nobody can make it explode.

If `length` ever is not enough, the answer is a **new type** with a contract
and test vectors, not a back door for programs.

## 3. What was received stays as it was received

> No element and no type ever rewrites a received value. `received.*` holds
> what arrived on the air, character for character. If scoring needs a
> transformed value, the document **names** the transformation with a
> `derive` into `qso.*`.

The log is to contain what happened. A format that silently normalises
received values breaks two things: the log is no longer the record of the
operation, and the normalisation becomes an invisible computation in the
scorer instead of a visible statement of the sponsor.

```yaml
# iaru-r1-145mhz: "Added prefix and/or suffix do not generate different
# call sign (i.e. S50AAA/p or DL/S50AAA are the same call sign as S50AAA)."
derive:
  qso.dupe_call: "normalize_call(worked.call)"
```

Every such transformation is a **primitive** with a contract, a version and
test vectors ([`primitives/`](primitives/README.md)), and it stands visibly in
the document. Padding a locator or parsing a power value would follow the same
pattern, and neither exists until a contest needs it.

**Power as text.** ARRL DX allows "power as a number or abbreviation", and the
rules' own example answers `59 KW`. The element is therefore:

```yaml
- { name: power, type: string, unit: watts }
```

`type: string`, because the sponsor explicitly allows both and an element has
exactly one type. `unit` is informative only and permitted on `number` and
`string`. Whether `KW` means 1000 or 1500 watts is answered when something reads
the value — by a primitive with a contract, not by a list of permitted
spellings.

## 4. `value` — an element whose value the document fixes

A sent element may carry a value fixed by the document instead of an entry by
the entrant, keyed by the sender's own category:

```yaml
- name: precedence
  type: enum
  vocabulary: ss-precedence
  value: { by_category: { so-qrp: Q, so-low: A, ... } }
```

In full in [`category-dimensions.md`](category-dimensions.md), section 5.

## 5. Dupe keys are paths

> Every entry in `dupe` is a **path** as in
> [`expression-language.md`](expression-language.md), section 3, or one of the
> free-standing values `band`, `mode`, `time`.

```yaml
dupe: [worked.call, band, mode]
```

A bare `call` would be ambiguous as soon as a contest also carries the call sign
in its exchange, as ARRL Sweepstakes does. In every log format that exists
today `received.call` and `worked.call` are the same value — the Cabrillo
Sweepstakes line carries the other station's call exactly once:

```
QSO: 14000 CW 2009-11-07 2106 W1AW 5 M 38 CT  K5AF 10 A 60 STX
                              ^^^^ ^^^^^^^^^  ^^^^ ^^^^^^^^^^^
                              mycall + sent    hiscall + rcvd
```

The `exchange` block describes **what is sent**, not what the log format
records. The two do not coincide, and that is no weakness: rules govern the
traffic on the air, a log format governs the bookkeeping. A consumer may
**not** infer from a declared element that it appears as a field of its own in
the log.

Only as a path can a **derived** key be written at all.

**Comparison is by string, without any normalisation.** A contest that wants
to compare normalised says so:

```yaml
derive:
  qso.dupe_call: "normalize_call(worked.call)"
dupe: [qso.dupe_call, band]
```

Two sponsors give two answers, which is the evidence that the rule belongs in
the document and not in this standard. **IARU Region 1 normalises:** its
definition of "call sign" says when two calls are the same. **ARRL Sweepstakes
does not:** COND.2.1 says the same sentence, but about multiple entries — an
entrant may not submit two logs as `W1AW` and `W1AW/7`. Turning a rule about
entries into a dupe rule would be an interpretation the sponsor did not make.
Had normalisation been built into the `callsign` **type**, it would have
applied to both and put a rule into one sponsor's mouth.

For absence, the exception of [`absent-values.md`](absent-values.md),
section 3.3, applies: in the dupe comparison, absent equals absent.

## 6. Static checks

The schema enforces sections 1 and 2: the closed type list, which extra field
is permitted on which type, `length` on `locator` only as 2, 4, 6 or 8, and no
`pattern`, `regex`, `min`, `max` or `text_values` on any element. The checks
that weigh two parts of the document against each other are checks 3, 9 and 12
in [`GATES.md`](GATES.md).

## 7. Evidenced by

| Feature | forced by |
|---|---|
| `rst`, `enum` | helvetia |
| `serial` with `scope` | cq-wpx-ssb |
| `string` with `unit` | arrl-dx-ssb (power as number or abbreviation) |
| `string` with `length` | arrl-ss-ssb (check with leading zero) |
| `callsign` | arrl-ss-ssb (the call sign is sent) |
| `locator` with `length` | iaru-r1-145mhz |
| dupe keys as paths | arrl-ss-ssb (two call signs side by side) |
| `value` with `by_category` | arrl-ss-ssb |
| **`pattern`, union types** | **nowhere — explicitly out** |

## 8. Open

1. **`number` is not evidenced by any document.** It was introduced for the
   CQ zone, which is now an `enum` over `cq-zones`. ADIF has the type, and it
   stays until a version decides to keep or strike it.
2. **`rst` is the only type that follows the mode.** In a mixed-mode contest
   its character count depends on the QSO, not on the document. No contest
   evaluates the report, so nothing breaks on it.
3. **An element does not say which ADIF field it belongs in.** Sweepstakes'
   five elements have four ADIF fields of their own (`SRX`, `PRECEDENCE`,
   `CHECK`, `ARRL_SECT`), Helvetia's canton has none and lands in
   `SRX_STRING`. An `adif_field` on the element would be the same mechanism as
   `native_token` on a category and directly useful to a logging program. No
   contest has failed for lack of it, so it is not here yet — the strongest
   candidate for the next version.
4. **`unit` has no vocabulary.** One value is evidenced (`watts`), and `unit`
   is informative only, so it stays free text. As soon as something
   *evaluates* a unit, it needs a vocabulary.
5. **Where a sent element gets its value** is not stated. Today an element is
   filled from the profile field of the same name, by convention only —
   Helvetia sends `canton` without declaring it in `operator_profile`.
   Proposal: an explicit `from:` on the element.
