# `resolve_continent` — Contract 1

```
resolve_continent(call: callsign, dataset: dataset) -> string   # AF AN AS EU NA OC SA
```

Kind: **looking up**. Dataset as argument, usually `cty`.

## 1. What it does

Maps a callsign to the **continent** its DXCC entity is assigned to in the
dataset. The value space is closed and comes from `cty.dat`: `AF`, `AN`, `AS`,
`EU`, `NA`, `OC`, `SA`.

## 2. Rules

1. Resolution is against the dataset named in the call.
2. Added prefixes and suffixes are handled as in
   [`resolve_dxcc`](resolve_dxcc.md): one with its own entity wins, one
   without changes nothing.
3. **The continent follows the entity, not the geography.** This is the point
   where a contest scores differently from what a map would suggest: `KH6` is
   `OC`, not `NA`, and `CT3` is `AF`, not `EU`. Anyone who derives the
   continent from the prefix themselves instead of looking it up gets
   different numbers on every CQ WW score comparison.

## 3. Totality

No match → **absent value**.

## 4. Test vectors

Normative and machine-readable in [`resolve_continent.vectors.yaml`](resolve_continent.vectors.yaml), in the format of [`vectors.schema.json`](../schema/vectors.schema.json). Every vector names the rule it checks.

## 5. Evidenced by

`helvetia`, `cq-ww-ssb`, `cq-wpx-ssb` — each the "different area" point rule.
