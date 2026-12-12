# QSO validity

Supplements [`absent-values.md`](absent-values.md), section 3.4, which settles
the three-valued side of the same question.

Two problems lead here. ARRL DX says W/VE stations may only work DX stations.
A contact between two DX stations stands in the log, earns no points, no
multiplier, and is not a dupe candidate either — something other than zero
points. IARU Region 1 says contacts via EME or active repeaters do not count,
and no log ever reveals that.

`qso_valid` is therefore a list of **requirements** that must all hold, with
the same enforceability axis that `constraints` have.

---

## 1. What `qso_valid` is

A list. A contact is valid if **every** requirement is met. Order carries no
meaning — unlike `qso_points`, it is not the first matching rule that wins;
all apply.

```yaml
scoring:
  qso_valid:
    - when: "worked.wve != me.wve"
      reason: "W/VE stations may only contact DX stations, and vice versa (2.3)"
    - when: "me.band == 'all' or band == me.band"
      reason: "a single-band entry scores only its band of entry (HCAT.3.5)"
```

`reason` is **required** in every entry. The yield of an engine is not the
number but its reasons.

## 2. Invalid is not zero points

Both cases occur, and the difference is normative:

| | Points | Multiplier | Dupe candidate |
|---|---|---|---|
| **zero points** (CQ WW, own country) | 0 | **yes** | **yes** |
| **invalid** (ARRL DX, DX works DX) | — | no | no |

An invalid QSO contributes to **nothing**. It may stand in the log, it is shown
in the breakdown, and for scoring it does not exist.

## 3. The enforceability axis

Two levels, told apart by whether the entry carries a `when`:

| Level | Form | Effect |
|---|---|---|
| `checkable` | with `when` | The scorer evaluates it and drops the QSO if the requirement is not met. The default. |
| `advisory` | `enforcement: advisory`, no `when`, only `reason` | The scorer **shows it and never applies it**. The score never changes because of it. |

```yaml
qso_valid:
  - enforcement: advisory
    reason: "contacts via active repeaters and EME do not count for points (Contacts)"
  - enforcement: advisory
    reason: "obtaining any part of the exchange by a secondary method invalidates the contest QSO (Operating)"
```

Without `advisory`, a rule that no expression can check could only be left
out, and the document would then claim the contest does not have it.

**The obvious objection:** a field that does nothing invites everything
inconvenient to be dumped there. Three bars against it, all static:

1. `advisory` **without** `reason` is an error.
2. `advisory` **with** `when` is an error — what can be evaluated is evaluated.
3. `reason` names a place in the rules. An `advisory` entry without evidence
   in the rulebook is not a finding of the sponsor but an opinion.

**Two levels, not three.** The constraint catalogue also knows `declarable` —
the entrant affirms it. For `qso_valid` that is not evidenced: no contest asks
for an affirmation per contact, so the level stays out until one does.

## 4. Validity describes the contact

`qso_valid` is a predicate over document, profile and **the single QSO**. No
entry may read the rest of the log.

Rules that need the log as a whole — "contacts after 24 hours of operating
time do not count" — are expressed elsewhere: as `on_exceed` on the
`operating_time` constraint ([`constraint-catalogue.md`](constraint-catalogue.md)).
The contact is then valid in every log, and in one of them a limit **of that
log** applies.

## 5. Absent values

In full in [`absent-values.md`](absent-values.md), section 3.4. In short:

> Whether a requirement yielding `unknown` drops the QSO is decided by the
> **source** of the absence: if a received element is missing, the QSO is
> invalid; if a derivation fails, it stays valid and only the affected
> requirement does not match.

`advisory` entries are never evaluated, so the question does not arise for
them.

## 6. Own-team contacts

A contact within one's own team contributes nothing, and it is written like
any other requirement:

```yaml
qso_valid:
  - when: "not (worked.call in me.team_members)"
    reason: "contacts within one's own team do not count (1.2)"
```

There is no constraint type for it; an existing construct carries it.

## 7. Static checks

The schema enforces `reason` on every entry and `when` **or**
`enforcement: advisory`, never both and never neither. That no `when` reads
the rest of the log is ensured by the namespaces
([`expression-language.md`](expression-language.md), section 3). That `reason`
names a place in the rules is editorial, check 26 in [`GATES.md`](GATES.md).

## 8. Evidenced by

| Feature | forced by |
|---|---|
| `qso_valid` as a list of requirements | arrl-dx-ssb (two rules from two corners) |
| invalid ≠ zero points | arrl-dx-ssb against cq-ww-ssb |
| a requirement depending on the entrant's own category | arrl-dx-ssb (HCAT.3.5, single-band entries) |
| a requirement on the received exchange | arrl-ss-ssb, iaru-r1-145mhz |
| `enforcement: advisory` | iaru-r1-145mhz (EME, repeaters, secondary channel) |
| own-team contacts as a requirement | helvetia |

## 9. Open

1. **`declarable` is absent on purpose** (section 3). If a contest ever asks
   for an affirmation per contact, the level is added with the meaning it has
   in the catalogue.
2. **How a scorer reports `advisory` entries** is not fixed. A separate list in
   the breakdown ("these rules apply but could not be checked") is the obvious
   form; it is a question for the output format, not for this document.
3. **Whether an invalid QSO must stay in the submission.** ARRL SS says
   submitting it carries no penalty and the other station gets full credit;
   IARU requires the complete log. Other sponsors say nothing. This concerns
   the log format, not scoring.
