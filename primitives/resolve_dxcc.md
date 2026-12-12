# `resolve_dxcc` — Contract 1

```
resolve_dxcc(call: callsign, dataset: dataset) -> string   # DXCC prefix
```

Kind: **looking up**. Dataset as argument, usually `cty`.

## 1. What it does

Maps a callsign to the **primary prefix of the DXCC entity** it originates
from — `HB9HIL` → `HB`, `W1AW` → `K`, `VE3EJ` → `VE`, `KH6XX` → `KH6`.

The return value is the dataset's key, **not** the ARRL entity name and not
the DXCC number. A comparison in a `when` is therefore a string comparison
against a value the document can write out itself.

## 2. Rules

1. Resolution is against the dataset **named in the call**. No access to any
   other source.
2. A **portable added prefix with its own entity** wins over the base
   callsign: `KH6XX/W8` is `K`, `PA/N8BJQ` is `PA`. That is a statement of the
   dataset, not a rule of its own — `cty.dat` lists exception callsigns
   explicitly.
3. An added prefix or suffix **without** its own entity changes nothing:
   `HB9HIL/P` stays `HB`.
4. Case is irrelevant; the return value is in the dataset's own spelling.

## 3. Totality

No match → **absent value**. No abort, no empty string, no fallback value. A
multiplier then does not count, a condition over it becomes `unknown`, and a
failed `derive` does **not** invalidate the QSO — unlike a missing received
exchange element, which does.

## 4. Test vectors

Normative and machine-readable in [`resolve_dxcc.vectors.yaml`](resolve_dxcc.vectors.yaml), in the format of [`vectors.schema.json`](../schema/vectors.schema.json). Every vector names the rule it checks.

## 5. Evidenced by

`helvetia` — points for Swiss stations worked.
