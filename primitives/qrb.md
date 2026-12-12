# `qrb` — Contract 1

```
qrb(locator_a: locator, locator_b: locator) -> number   # kilometres
```

Kind: **computing**. Reads **no** dataset.

This is why the document pins the **contract** here rather than a dataset — it
is the only thing that makes this computation reproducible, and at
iaru-r1-145mhz it is the sole source of every point.

## 1. Why the contract fixes three parameters

The IARU rulebook (GC 2023) prints them itself, and all three are normative:
the **centre** of the locator square, **spherical geometry** rather than an
ellipsoid, and **111.2 km per degree**. A different geodesy is a different
primitive.

## 2. Rules

1. **Square centre.** Both locators are mapped to the geographic centre of
   their square, not to its south-west corner. For a six-character locator, a
   square is 5′ wide (longitude) and 2.5′ tall (latitude); the centre lies at
   half the edge length.
2. **Angle on the sphere.** The central angle σ between the two centres is
   computed with the **haversine** formula. Not with the spherical law of
   cosines: at short distances — and a 145 MHz contest consists mostly of
   short distances — it loses digits to cancellation.
3. **Conversion.** Distance = σ (in **degrees**) × 111.2 km.
4. **Arithmetic** in IEEE-754 `binary64`.
5. **Return value** rounded half-up to **three decimal places**. Only then
   does the value leave the primitive.

Rule 5 is why two independent implementations award the same point: without
it, the last bit decides which side of a kilometre boundary a `floor` lands
on.

**Truncation does not belong here.** `floor` is the sponsor's rule, not a
property of the computation — the same rulebook awards 50 points instead of 1
for the same distance in its MGM legs. It sits declaratively in the document
(`{ value_of:, round: floor, plus: 1 }`).

## 3. Totality

If either locator is absent or not a valid Maidenhead locator, the result is
**absent**. No abort, no `0`.

## 4. Residual risk, and the resulting obligation

Rounding to three decimal places makes the comparison exact; it does not make
the computation exact. If a distance falls closer than 0.001 km to a whole
number, a scorer **must** flag the QSO in the breakdown — there, and only
there, can a `floor` diverge between two correct implementations.

## 5. Test vectors

Normative and machine-readable in [`qrb.vectors.yaml`](qrb.vectors.yaml), in the format of [`vectors.schema.json`](../schema/vectors.schema.json). Every vector names the rule it checks.

Vectors 3 and 4 together are the real touchstone for rule 1: the same
subsquare, offset once in latitude and once in longitude, yields **different**
distances — 2.5′ of latitude is 4.633 km everywhere, 5′ of longitude is
6.317 km at 47° north. An implementation that places the centre wrongly, or
swaps latitude and longitude, shows up here and nowhere else.

All seven values were computed with **two independent formulas** — haversine
per rule 2 and, as a cross-check, the spherical law of cosines. They agree
across all rows to better than 1e-9 km, six orders of magnitude inside the
rounding from rule 5. Vector 3 is the case where the law of cosines
theoretically loses precision, vector 7 the one where the haversine does; both
limits lie in `binary64` far outside what rule 5 makes visible.

## 6. Evidenced by

`iaru-r1-145mhz` — every point of the contest.
