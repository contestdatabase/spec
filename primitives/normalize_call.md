# `normalize_call` — Contract 1

```
normalize_call(call: callsign) -> callsign
```

Kind: **computing**. Reads no dataset.

## 1. Why normalisation lives here and not in the type

IARU Region 1 writes in its definitions: "Added prefix and/or suffix do not
generate different call sign (i.e. S50AAA/p or DL/S50AAA are the same call
sign as S50AAA)." The sponsor thus defines the term itself.

ARRL SS writes **the same words** — but under MULTIPLE ENTRIES, i.e. as a rule
about submissions, not about dupes. SS therefore does **not** normalize.

Two sponsors, the same sentence, two different effects. This is exactly why
normalisation does not belong in `type: callsign`: building it in there would
mean imposing one sponsor's rule on the other.

And it never rewrites a received value. `worked.call` stays what arrived over
the air; the document **names** the transformed value:

```yaml
derive: { qso.dupe_call: normalize_call(worked.call) }
dupe:   [qso.dupe_call, band]
```

## 2. Rules

1. The callsign is split into parts at `/`.
2. A part of **one or two** characters without the digit structure of a
   callsign is a **suffix** (`/P`, `/M`, `/QRP`, `/AM`, `/MM`, `/A`, `/5`) and
   is dropped.
3. A part that is a **prefix** (`DL/`, `PA/`, `HB0/`) is dropped as well.
4. What remains is exactly the part that reads as a **complete callsign**: at
   least one letter, one digit and one suffix letter.
5. If more than one part or none remains after that, **nothing** is removed
   and the input is returned unchanged.
6. The return value is in upper case.

Rule 5 is the most important one: the primitive does not guess. A callsign
whose structure it does not recognise passes through unchanged and is then
compared like any other — at worst a dupe does not count as a dupe, and that
is a deviation a human sees in the breakdown.

## 3. Totality

Absent input → absent output. Otherwise there is always a result; rule 5
makes sure of it.

## 4. Test vectors

Normative and machine-readable in [`normalize_call.vectors.yaml`](normalize_call.vectors.yaml), in the format of [`vectors.schema.json`](../schema/vectors.schema.json). Every vector names the rule it checks.

Vectors 9 and 10 are the core of it: the primitive would rather return the
input than guess.

## 5. Not the same as `resolve_wpx_prefix`

Both strip added prefixes and suffixes, and they are still two contracts with
two sets of vectors. WPX strips **to form a prefix from it**, checking
against a dataset along the way; `normalize_call` returns a **callsign** and
looks nothing up.

## 6. Evidenced by

`iaru-r1-145mhz` — the dupe key. The conformance case deliberately includes a
`DL1ABC/P` against an earlier `DL1ABC`: with a raw string key, this case
would be wrong by 745 points.
