# `is_aeronautical_mobile` — Contract 1

```
is_aeronautical_mobile(call: callsign) -> boolean
```

Kind: **computing**. Reads no dataset.

## 1. What it does

True if the callsign carries the suffix **`/AM`**. Same construction and same
purpose as [`is_maritime_mobile`](is_maritime_mobile.md): a station in the
air belongs to no DXCC entity.

It exists as its **own** primitive rather than as a parameter of the maritime
one, because ARRL names both side by side in OPRG.5.1 and a document needs
them separately — and because a primitive, per [`README.md`](README.md), has
exactly one computation path.

## 2. Rules

1. True exactly when a `/`-separated part of the callsign is `AM`.
2. Case is irrelevant.
3. `/M` and `/MM` yield `false`.
4. Absent input → `false`.

## 3. Test vectors

Normative and machine-readable in [`is_aeronautical_mobile.vectors.yaml`](is_aeronautical_mobile.vectors.yaml), in the format of [`vectors.schema.json`](../schema/vectors.schema.json). Every vector names the rule it checks.

## 4. Evidenced by

`arrl-dx-ssb` — exclusion from the multiplier count (OPRG.5.1).
