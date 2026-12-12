# `resolve_wpx_prefix` — Contract 1

```
resolve_wpx_prefix(call: callsign, dataset: dataset) -> string
```

Kind: **both** — a string algorithm with a dataset lookup in the middle.
Dataset as argument, `prefix-allocations` at cq-wpx-ssb.

This is the densest contract in the set, and it is the evidence that a
computing primitive is the **normal case**, not an edge case. It needs more
test vectors than everything else in the project put together.

## 1. The source

CQ WPX numbers its prefix rules itself. The contract carries that numbering
over, so that "one vector per numbered rule" is a well-defined requirement at
all.

## 2. Rules

1. **The prefix is the letter/digit combination forming the first part of the
   callsign** — `N8`, `W8`, `WD8`, `HG1`, `HG19`, `KC2`, `OE2`, `OE25`,
   `LY1000`. Any difference in digit, letter or order is a **different**
   prefix.
2. **Under portable operation, the portable added prefix becomes the
   prefix.** It must be a prefix allocated to the area of operation — this is
   the point where the dataset is read.
3. **A portable added prefix without a digit gets a `0` after the second
   letter.** `PA/N8BJQ` → `PA0`.
4. **A callsign with no digit at all gets a `0` after the first two
   letters.** `XEFTJW` → `XE0`.
5. **Mode identifiers do not count as their own prefix:** `/MM`, `/M`, `/A`,
   `/E`, `/J`, `/P` and the domestic secondary identifiers are dropped before
   any other rule.

Order of application: **5 → 2 → 3 → 4 → 1.** First strip the meaningless
additions, then decide which part counts, then pad, then truncate. A
different order gives a different result for `PA/N8BJQ/P`.

## 3. Totality

If no prefix can be formed — no recognisable structure, or the portable added
prefix from rule 2 is not in the dataset — the result is **absent**. The
contact keeps its points and only loses the multiplier; an absent value never
invalidates a QSO by itself, only a missing received exchange element does,
and that is the right effect here: WPX does not punish an unparseable
callsign with invalidity.

## 4. Test vectors

Normative and machine-readable in [`resolve_wpx_prefix.vectors.yaml`](resolve_wpx_prefix.vectors.yaml), in the format of [`vectors.schema.json`](../schema/vectors.schema.json). Every vector names the rule it checks.

Vectors 5a and 5b are deliberately a pair: the rule "every difference counts" is a
statement about **two** callsigns and cannot be checked with a single vector.

## 5. Open

Rule 5 names "interior secondary station identifiers", and the rulebook does
not say what those are per country. The `prefix-allocations` dataset would
have to carry them; until that is checked, the contract covers only the six
explicitly named additions and no more. **This is a gap in the contract, not
room for interpretation by a document.**

## 6. Evidenced by

`cq-wpx-ssb` — the contest's only multiplier.
