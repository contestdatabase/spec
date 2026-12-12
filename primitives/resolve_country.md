# `resolve_country` — Contract 1

```
resolve_country(call: callsign, dataset: dataset) -> string
```

Kind: **looking up**. Dataset as argument — and here the argument is the whole
content of the contract.

## 1. Why it does not replace `resolve_dxcc`, and is not replaced by it

CQ WW counts multipliers against its **own** country list: DXCC entities plus
the WAE list plus IG9/IH9. That is neither DXCC nor WAE but a third list, and
the same contest needs DXCC **and** this third list **at the same time** —
DXCC for the continent and for the zero-point rule, the third list for the
multiplier.

This is exactly why the dataset is an explicit argument: as soon as two lists
can answer the question "which country", the question stops being unambiguous
without naming the list. `resolve_country(call, cty)` and
`resolve_country(call, cqww-countries)` are the same computation over
different data — one primitive, two calls, two results.

## 2. Rules

1. Resolution is **exclusively** against the dataset named in the call.
2. The return value is that dataset's key. Two datasets may return different
   keys for the same callsign; that is the point.
3. Added prefixes and suffixes as in [`resolve_dxcc`](resolve_dxcc.md) rules 2
   and 3.
4. If the dataset knows a finer split than DXCC, it wins: in
   `cqww-countries`, `IG9` is its own entry; in `cty`, it belongs to `I`.

## 3. Totality

No match → **absent value**.

## 4. Test vectors

Normative and machine-readable in [`resolve_country.vectors.yaml`](resolve_country.vectors.yaml), in the format of [`vectors.schema.json`](../schema/vectors.schema.json). Every vector names the rule it checks.

Vectors 2 and 3 side by side are the real proof of the contract: the same
callsign, the same primitive, two answers, and both correct.

## 5. Dataset `cqww-countries`

What gets pinned is the **artifact** that carries the list, not the prose that
describes it: `cty.dat`. An entry whose primary prefix there begins with `*`
applies only to CQ WW and WAE (`*IG9` is the maintenance notes' own example).
The file is continuously versioned (`CTY-3501`), and widely used logging
software reads exactly this bit. The contest's own list is therefore not
unversioned — it is just not versioned where one looks for it.

## 6. Evidenced by

`cq-ww-ssb` (multiplier and zero-point rule), `cq-wpx-ssb`, `arrl-dx-ssb`.
