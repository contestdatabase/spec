# Absent values

Supplements [`expression-language.md`](expression-language.md).

Not every QSO carries every field: in Helvetia only Swiss stations send a
canton. Without a normative rule, two correctly built scorers produce
different results from the same log, and a test vector with two permitted
answers tests nothing.

---

## 1. What "absent" means

A field is **absent** if any of these holds:

- the key does not exist (the exchange branch did not contain it),
- its value is `null`,
- its value is the empty string.

The empty string counts on purpose. A logging program that writes
`canton: ""` for a station without a canton means the same as one that omits
the field; telling them apart would be a second silent divergence with no use.

**Not absent:** `0` and `false`. Both are values.

## 2. Where absence comes from

Three sources, no more:

1. **Received.** A conditional exchange does not carry the element in this
   branch (Helvetia: `received.canton` from DL and W).
2. **Derived.** A primitive cannot resolve — a prefix is not in cty.dat because
   the entity is new or the file is old. That is **not an error**, but an
   absent result.
3. **Profile.** An optional field of the operator profile was not given.

## 3. The rules

### 3.1 Multipliers

> A multiplier source that has no value for a QSO contributes nothing for that
> QSO. Absence is never itself a multiplier value.

Helvetia, 20 m: `{ZH}` is one canton, not `{ZH, —}` = two.

### 3.2 Conditions — three-valued logic

A comparison with an absent operand yields neither `true` nor `false` but
**`unknown`** — the same semantics as `NULL` in SQL, so that a known system
stands behind it rather than a house rule.

| `and` | true | false | unknown |
|---|---|---|---|
| **true** | true | false | unknown |
| **false** | false | false | false |
| **unknown** | unknown | false | unknown |

| `or` | true | false | unknown |
|---|---|---|---|
| **true** | true | true | true |
| **false** | true | false | unknown |
| **unknown** | true | unknown | unknown |

`not unknown` is `unknown`.

> A rule matches **only** if its condition yields exactly `true`. `unknown`
> never matches.

**Why not simply `false`:** because `not` would tear the hole open again. If
`worked.cont != me.cont` were plainly `false` for an absent `cont`, then
`not (...)` would be `true`, and the absence would trigger a rule it was never
meant to trigger. Three-valued, `unknown` survives every connective.

In practice: a QSO with an unknown prefix falls through all of Helvetia's
conditions to the `else` branch and scores 1 point.

### 3.3 Dupe — the exception

`dupe` does not compare, it identifies.

> In the dupe comparison, absence is a value of its own, and absent equals
> absent.

Otherwise two identical QSOs missing the same field would never be duplicates
and would both count. This is the only place where absence behaves like a
value, and the exception is intended.

### 3.4 Validity — which absence drops a QSO

Section 3.2 says that a rule yielding `unknown` does not match. For
`qso_points` and `multipliers` that settles it: the rule does not match, the
next one is tried. For `qso_valid` it does not, because "does not match" there
means either "valid" or "invalid", and each answer is right somewhere:

| Contest | absent is | QSO | why |
|---|---|---|---|
| arrl-dx-ssb | `worked.dxcc` from cty.dat | **valid** | an unknown prefix is a defect of the file, not of the contact |
| arrl-ss-ssb | `received.section` | **invalid** | without a section it was no contest QSO |
| iaru-r1-145mhz | `received.locator` | **invalid** | the exchange was incomplete |
| helvetia | `received.canton` from DL | **valid** | the `else` branch carries no canton at all |

> What happens to an absent value is decided by the **source** of the absence,
> not by the place where it shows:
>
> - If a **received** element is missing **that the sender's exchange branch
>   provides for**, the QSO is **invalid**.
> - If a **derivation** fails (`derive`, source 2), the QSO stays **valid**;
>   only the affected rule does not match.
> - If a **profile** field is missing (source 3), that is an input error and
>   not a scoring result. The engine checks its input before it scores
>   ([`operator-profile.md`](operator-profile.md), section 5) and stops there.

**"That the branch provides for" carries the difference between two
documents.** In Helvetia a DL station sends report and serial by the `else`
branch, no canton. `received.canton` is not "missing" there — it was never
part of what this station sends, and by 3.1 it simply contributes nothing. In
IARU the only, unconditional branch carries a locator, so its absence means the
exchange was incomplete, and the sponsor says exactly that ("both operators …
received a contest exchange").

Which branch applies is already defined: `exchange[].when` is evaluated with
`sender` bound to `worked` — the same mechanism by which a scorer reads a
received exchange at all.

**The rule does not depend on a `qso_valid` requirement reading the value.**
It applies as soon as the absent value is read anywhere in scoring: in a
requirement, in a point rule, or in a `derive` that feeds a point rule. "Read"
is static: the element is named somewhere in `scoring` — in `derive`,
`qso_valid`, `qso_points`, `multipliers` or `dupe` — whether or not the rule
that names it is reached for this QSO. The outcome depends on the document
alone, never on the order of the point rules. IARU
has **no** requirement on the locator, and the QSO still fails, because its
points are made from it.

The rule stands here and not in the document, because otherwise it would
differ per contest and a document could leave it out.

**Why the split is right on the merits:** a received element is what happened
on the air. If it is missing, the contact did not take place as the rules
define it. A derivation, on the other hand, is a statement of the **scorer**
about the contact. If it fails, the contact has not changed, only the knowledge
about it, and the entrant must not be penalised for that.

A QSO made invalid by this rule is no dupe candidate and carries no
multiplier — unlike a QSO with zero points ([`qso-validity.md`](qso-validity.md),
section 2).

It applies only to evaluable requirements. An `advisory` entry in `qso_valid`
is never evaluated, so `unknown` cannot arise there.

The reporting duty of 3.6 applies here more strictly: a QSO lost to this rule
**must** appear in the breakdown with the name of the missing field. Otherwise
an entrant whose logging program does not record a field only sees a number
that is too small.

### 3.5 `derive`

> A primitive that cannot resolve returns an absent value. That is not an
> error and does not stop scoring.

Unknown prefixes occur in real logs. Not scoring a log because of one line
helps nobody.

### 3.6 Reporting duty

> Every occurrence of an absent value that influenced a score or a multiplier
> **must** appear in the engine's per-QSO breakdown.

Without this the whole rule is silent: one gets a number without knowing that
it rests on an unknown prefix. With it, one gets the number **and** the lines
where it wobbles. The yield of an engine is not the score but its reasons.

## 4. Absent is not suppressed

Two mechanisms that are easily confused:

| | absent | suppressed |
|---|---|---|
| Situation | there is no value | there is a value |
| Example | DL sends no canton | a maritime mobile station has a zone |
| Rule | the source contributes nothing | a `when` on the source suppresses it |
| Where | here, implicitly for all | in the document, explicitly per source |

Both must exist. A document must not rely on absence to express suppression:
if a value is deliberately not to count, that belongs written down.

## 5. Test cases

These belong as conformance cases of their own, not only inside a contest
document.

| # | Situation | Expected |
|---|---|---|
| 1 | multiplier source absent in 1 of 3 QSOs on a band | the source counts 1, not 2 |
| 2 | all QSOs of a band without a value for a source | the source counts 0 on that band |
| 3 | `derive` does not resolve, `when` tests the field | the rule does not match, `else` does |
| 4 | `not (<comparison with absent>)` | does **not** match (`unknown`, not `true`) |
| 5 | `<absent> and false` | `false` — the rule does not match, evaluation does not abort |
| 6 | two QSOs, same dupe key, both missing the same field | the second is a dupe |
| 7 | received value `""` against a missing key | identical result |
| 8 | received value `0` | **not** an absent value |
| 9 | `qso_valid` reads a missing `received.*` | QSO invalid, no dupe candidate, no multiplier |
| 10 | `qso_valid` reads a failed `derive` | QSO valid, only this requirement does not match |
| 11 | element missing that the sender's branch does not carry | QSO **valid**, the source contributes nothing |
| 12 | a point rule reads an absent `received.*`, no requirement does | QSO **invalid** — the rule does not depend on `qso_valid` |

Cases 4 and 6 are the ones a naive implementation gets wrong. Cases 9 and 10
are the same construct with opposite outcomes and belong side by side.

## 6. Open

1. **A strict mode.** A document might want to declare that an unresolvable
   `derive` is an error after all. Deliberately not built: no contest needs
   it, and a second mode doubles the test matrix. It can be added later as a
   field on `derive`.
2. **Absence in `formula`** does not occur, because `sum` and `count` run over
   values that are already resolved. Listed so that the gap is known to be
   empty.
