# Document structure

Questions that do not concern scoring but the document as a whole: how
categories come about, what the definition may say about time, what happens to
sibling contests, how a document names itself, and when one conformance case
is not enough.

ACD is declarative, never executive. That applies twice here: `expand` is a
cross product, not a loop, and `window` is a description, not a recurrence
engine.

---

## 1. `expand` — categories are combinatorial

CQ WW has 3 power classes × 7 bands for single operators alone, and the same
again assisted: 42 categories. Written out, that is unreadable, and worse: the
combinatorial structure — the actual content — disappears into repetition.

```yaml
- id: so-{power}-{band}
  label: "Single Operator {band} {power}"
  operator: single-op
  band: "{band}"
  mode: ssb
  power: "{power}"
  assisted: false
  expand:
    power: [high, low, qrp]
    band: [all, 160m, 80m, 40m, 20m, 15m, 10m]
```

**A cross product, three rules, no more:**

1. **Placeholders are only `{<dimension>}`**, and only for dimensions this
   `expand` enumerates. No expression, no call, no formatting, no default.
   Permitted in `id`, in `label` and as the value of a dimension. Every
   dimension `expand` enumerates is set through its own field, as `band` and
   `power` are above: expanding alone sets nothing, the value would only be
   part of the id.
2. **The order is fixed by this standard, not by the document.** The
   dimensions are crossed in the order of the dimension table in
   [`category-dimensions.md`](category-dimensions.md), section 2 — `operator`,
   `band`, `mode`, `power`, `assisted`, `transmitters`, `station`, `time` — the
   first varying slowest, like nested loops from outside to inside. Within a
   dimension, values keep the order of their list. The order in which the keys
   of `expand` are written carries no meaning: YAML and JSON objects are
   unordered, and canonical JSON sorts them. The example above therefore yields
   `so-high-all`, `so-low-all`, `so-qrp-all`, `so-high-160m`, …
3. **Expansion comes first.** Every other check, every selector and every
   `by_category` sees only the expanded list. Without that,
   `applies_to: { ids: [so-high-20m] }` could not be checked at all, because the
   id does not occur in the source.

The enumerated form stays valid; it is the case without `expand`.

**No `except` inside `expand`.** Excluding a single combination would be the
next convenience, and no contest needs it: ARRL DX excludes QRP from
multi-single by writing `expand: { power: [high, low] }` there, a shorter list.

**Not a contradiction of the declarative rule.** A cross product has no result
that depends on an evaluation order, no condition and no state. It is a shorter
notation for data that could be written out — and by rule 3 it is written out
again before anything else.

## 2. `schedule.window` — what the definition says about time

```yaml
schedule:
  recurrence: "last full weekend of April"
  window:
    start: { weekday: saturday, time: "13:00" }
    end:   { weekday: sunday,   time: "12:59" }
    duration: PT24H
```

Time of day and duration are stable over the years; only the date moves.
Without `window` the definition gives that away, and an instance with its
concrete UTC times cannot be checked against anything.

**It is not a recurrence engine.** `recurrence` stays in words, and the date
stays handwork on the instance. `window` only says what shape an instance must
have, and gate 2 holds the instance against it: does the start fall on the
named weekday, does the time match, do start to end add up to the duration.

**`end` names the last minute that counts, through its 59th second.**
Saturday 13:00 to Sunday 12:59 is 24 hours. Rules that say "until 14:00"
end at 13:59 here. An instance writes the end with its seconds,
`2026-04-26T12:59:59Z`, so its start plus `duration` lies one second after
`end_utc`.

**The weekday stands at both ends and is never derived.** ARRL DX runs from
Saturday 00:00 to Sunday 23:59; ARRL Sweepstakes ends on a **Monday**, while its
`recurrence` names a weekend. "Weekend plus times" would break exactly there.

`window.duration` is the length of the *contest period*;
`operating_time.max_total` is the permitted *operating time* within it. ARRL
Sweepstakes has a 30-hour period and 24 hours of operation, and the two numbers
stand in different places for a reason.

## 3. Siblings — one rulebook, several contests

CW and phone are two contests: two weekends, two Cabrillo names, two logs, two
rankings. They share one rulebook, and their ACD documents differ in `name`,
`cabrillo_name`, `recurrence` and `operating.modes`. The same holds for CQ WW
(SSB, CW, RTTY), for WPX and, in its hardest form, for IARU Region 1 with six
contests from one PDF.

> **Every contest stands on its own. There is no link between two
> documents** — no inheritance, no `extends`, and no shared group key either.

Two complete documents, two UUIDs, two version chains. Each can be read,
checked and versioned alone, and a consumer never needs a second document to
understand the first.

Inheritance would remove the duplication and bring in everything inheritance
brings to data formats: a document no longer readable alone, gate 3 needing
the parent at run time, append-only versioning coordinating two chains, and
every consumer needing a resolver.

**The price is carried knowingly.** Drift between two nearly identical
documents cannot be found by machine. Whoever wants consistency establishes it
when writing.

Two other standards came to the same answer independently: Cabrillo has
`ARRL-DX-CW` and `ARRL-DX-SSB` as two contest names, and ADIF's Contest ID
enumeration has the same pairs for ARRL DX, ARRL SS, CQ WW and CQ WPX. Neither
has an `ARRL-DX` without a mode. A contest is a contest, and the shared rule
text is no object.

### 3.1 How a document names itself to a log format

If every contest stands on its own, every contest says on its own under which
name the outside world knows it:

```yaml
identity:
  name: "ARRL International DX Contest, SSB"
  log_format: cabrillo          # cabrillo | edi
  cabrillo_name: ARRL-DX-SSB    # the CONTEST header of the submission
  adif_contest_id: ARRL-DX-SSB  # what a logger writes into every QSO record
```

The two often coincide but are different things: `cabrillo_name` stands once in
the header of the *submission*, `adif_contest_id` in **every** logged contact.

`cabrillo_name` is `null` when the contest does not submit Cabrillo.
`adif_contest_id` is `null` when ADIF has no entry for the contest —
`iaru-r1-145mhz` is such a case. **Absence is a true statement**, not a
placeholder and not an invented value.

### 3.2 And under which name ACD knows it

`cq-ww-ssb` has a Cabrillo name and an ADIF name. `iaru-r1-145mhz` has **neither**:
it submits EDI, and ADIF does not list it. A namespace in which a sixth of the
corpus has no name is none.

> `identity.slug` is the handle of the contest in ACD's **own** namespace.
> Lower case, stable over the life of the contest, and independent of any log
> format.

```yaml
identity:
  uuid: c563aba1-466b-4a92-9baa-ea68de128e05   # the identifier, for machines
  slug: iaru-r1-145mhz                          # the handle, for people
```

The **`uuid` is the identifier**: it is the one field a consumer may pin. The
`slug` is the handle — file name, URL, search field — and deliberately not the
identifier, because someone may one day find a nicer one.

Three fields, three questions: `slug` says what ACD calls the contest,
`cabrillo_name` what goes into the submission header, `adif_contest_id` what
goes into every logged contact. Neither of the last two can be the handle,
because Cabrillo's vocabularies change (`OVER-50` was struck in 2023).

## 4. When one conformance case is not enough

In ARRL DX, scoring depends on who scores: from the same document a DX and a
W/VE entrant run through two different multiplier definitions. A single case
touches only one of them; gate 3 would pass a document whose other half may be
nonsense.

### 4.1 The static requirement — gate 2

> If any expression in `scoring` reads a `me.*` path, one conformance case is
> not enough. The document carries at least two, and their operator profiles
> differ in at least one of the `me.*` fields that `scoring` reads.

Both halves can be checked statically: the `me.*` paths read can be collected,
and the profiles of the cases are in the document.

**`exchange` does not count.** A `by_category` on a sent element reads the
entrant's own category, but it decides what is *sent*, not what the contact is
worth. ARRL Sweepstakes is that case: its precedence depends on the category,
its scoring reads `me.*` nowhere, and one case suffices.

### 4.2 The dynamic check — gate 3

The static requirement says "more than one", not "enough". The second half
comes when computing:

> Gate 3 records which `qso_points` rule, which multiplier source and which
> `checkable` `qso_valid` requirement never matched across **all** cases
> together, and reports them.

For a requirement, "matched" means it rejected a QSO: only a requirement that
was false for some contact shows that it has an effect. A rule matched when it
gave a QSO its points, a source when it gave one a multiplier.

A rule that never matched is a **warning**, not an error. Some branches are rare
and legitimately hard to cover — a multiplier only a handful of stations in the
world can trigger still belongs in the document. But the author should see that
the proof proves nothing there.

## 5. Static checks

The schema enforces the shape of `window`, weekday names, `HH:MM` times and ISO
8601 durations. The rest are checks 10, 13, 19, 21 and 25 in
[`GATES.md`](GATES.md).

## 6. Evidenced by

| Feature | forced by |
|---|---|
| `expand` | cq-ww-ssb (42 categories), arrl-dx-ssb, arrl-ss-ssb, cq-wpx-ssb |
| placeholder as a dimension value | arrl-dx-ssb (`band: "{band}"`) |
| `window` on the definition | helvetia |
| weekdays at both ends | arrl-ss-ssb (ends on a Monday) |
| period ≠ operating time | arrl-ss-ssb (30 h against 24 h) |
| two contests from one rulebook | arrl-dx-ssb, iaru-r1-145mhz (six) |
| `adif_contest_id` next to `cabrillo_name` | five of six have one, iaru none |
| more than one conformance case | arrl-dx-ssb (two multiplier definitions) |
| **`except` in `expand`, inheritance** | **nowhere — explicitly out** |

## 7. Open

1. **SWL is deferred.** A short-wave listener logs *heard* contacts: three call
   signs per record, their own does not occur, and Helvetia sets a dupe rule
   over a sliding window (the same call at most once in five consecutive
   records). Both break basic assumptions — a second kind of record next to the
   QSO, and log state in validity, which
   [`qso-validity.md`](qso-validity.md), section 4, excludes. Until decided, the
   category can be declared (`transmitters: swl`) and its log cannot be scored.
2. **What an instance is** has no text of its own yet. `window` makes an
   instance checkable, but the three-level model contest → version → instance
   is only described by its schema,
   [`schema/instance.schema.json`](schema/instance.schema.json).
3. **`adif_contest_id` is not checked against ADIF's enumeration.** That needs
   the enumeration as a pinned dataset.
