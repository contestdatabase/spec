# `is_maritime_mobile` — Contract 1

```
is_maritime_mobile(call: callsign) -> boolean
```

Kind: **computing**. Reads no dataset — the property is in the callsign
itself.

## 1. What it does

True if the callsign carries the suffix **`/MM`**. A maritime mobile station
is not assigned to any DXCC entity; CQ WW therefore counts it toward the
**zone** multiplier, but not toward the country.

This is why a multiplier source carries a `when`: the value `worked.country`
is not absent here, it just should not count. One cannot be expressed through
the other.

## 2. Rules

1. True exactly when a `/`-separated part of the callsign is `MM`.
2. Case is irrelevant.
3. `/M` (mobile) is **not** the same and yields `false`. `/AM` is aeronautical
   mobile, see [`is_aeronautical_mobile`](is_aeronautical_mobile.md).
4. Absent input → `false`, not `unknown`. An `is_*` primitive about a station
   that is not present does not ask a question that could remain open.

## 3. Test vectors

Normative and machine-readable in [`is_maritime_mobile.vectors.yaml`](is_maritime_mobile.vectors.yaml), in the format of [`vectors.schema.json`](../schema/vectors.schema.json). Every vector names the rule it checks.

## 4. Evidenced by

`cq-ww-ssb`, `arrl-dx-ssb` — each the choice of multiplier source.
