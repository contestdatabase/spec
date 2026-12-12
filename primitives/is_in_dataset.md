# `is_in_dataset` — Contract 1

```
is_in_dataset(value: string, dataset: dataset) -> boolean
```

Kind: **looking up**. Dataset as argument.

## 1. Why this exists

ARRL SS needs "the received section is one of the 85 valid ones". The
expression language's `in` has a **literal list** on its right, or a path
whose value is a list — nobody writes 85 entries into a `when`.

The alternative would have been to make a `reference_data` name a value of
the language. That introduces a fifth type (the dataset) and a lookup inside
the expression that, until now, existed only inside a primitive. A primitive,
by contrast, fits the existing shape and the gate-2 check, which already
resolves dataset arguments anyway.

**Deliberately generic, not `is_valid_section`.** A contest-specific
primitive per dataset grows with every contest; the generic one grows once.

## 2. Rules

1. True exactly when `value` is a **key** of the dataset.
2. The comparison is an **exact string comparison**. No normalisation, no
   case tolerance, no trimming — what was received stays as it was received,
   and a sponsor who wants tolerance says so.
3. If `value` is **absent**, the result is `unknown`, not `false`. The
   difference matters: a missing *received* exchange element drops the QSO,
   and that is exactly what ARRL SS wants.

Rule 3 is the only place where an `is_*` primitive does not return `false`. It
is here because the absence comes from the argument, not from the lookup.

## 3. Test vectors

Normative and machine-readable in [`is_in_dataset.vectors.yaml`](is_in_dataset.vectors.yaml), in the format of [`vectors.schema.json`](../schema/vectors.schema.json). Every vector names the rule it checks.

## 4. Dataset `arrl-sections`

85 sections, published by the ARRL as a list but **not versioned**. ADIF
carries the same list as its enumeration *ARRL Section*, with a from date and
a deleted date per entry, and ADIF is versioned: the dataset is pinned there
(`adif-3.1.8`). Only entries without a deleted date are keys. Notable, and noted in the document: the SS rule text
has drifted from its own list — 5.2 speaks of "Sections plus Northern
Territories", while the list carries the Canadian territories as **one**
section, `TER`. Only pinning makes something like this visible.

## 5. Evidenced by

`arrl-ss-ssb` — validity of the QSO. It is also the document's only lookup:
points and multipliers there come exclusively from the received exchange.
