# Primitives

An ACD document may **only** call primitives that have a contract here. There
are no built-in functions — `sum(qso_points)` and `count(multipliers)` in
`formula` are not calls, but two fixed names for two fixed quantities.

Each file is **one** primitive in **one** contract version. The document pins
it:

```yaml
primitives:
  - { name: qrb, version: "1" }
```

The version names the version of the contract, not of the algorithm. A
different computation method is a **different** primitive with its own name
(`qrb_wgs84`), never a switch on this one — otherwise the branching moves back
into the document.

## Two axes

A primitive looks up, computes, or does both. What makes a score reproducible
is, for a lookup primitive, the **dataset** (as an argument, pinned in
`scoring.reference_data`); for a computing one, the **contract** (pinned via
`version`).

| Primitive | Kind | Dataset | evidenced by |
|---|---|---|---|
| [`resolve_dxcc`](resolve_dxcc.md) | Looking up | `cty` | helvetia |
| [`resolve_continent`](resolve_continent.md) | Looking up | Argument | helvetia |
| [`resolve_country`](resolve_country.md) | Looking up | Argument | cq-ww-ssb |
| [`resolve_wpx_prefix`](resolve_wpx_prefix.md) | Both | Argument | cq-wpx-ssb |
| [`is_maritime_mobile`](is_maritime_mobile.md) | Computing | — | cq-ww-ssb |
| [`is_aeronautical_mobile`](is_aeronautical_mobile.md) | Computing | — | arrl-dx-ssb |
| [`is_in_dataset`](is_in_dataset.md) | Looking up | Argument | arrl-ss-ssb |
| [`normalize_call`](normalize_call.md) | Computing | — | iaru-r1-145mhz |
| [`qrb`](qrb.md) | Computing | — | iaru-r1-145mhz |

## Naming convention

`resolve_*` returns a value, `is_*` a boolean, `normalize_*` a value of the
same kind as the input.

## Every primitive is total

No primitive aborts. If it cannot resolve, it returns an **absent value** and
scoring carries on: an absent value means a multiplier does not count, a
condition over it evaluates to `unknown`, and it cannot match on a dupe key; a
failed lookup does **not** invalidate the QSO, whereas a missing received
exchange element does. An `is_*` primitive never returns `unknown`, only
`false`, when the property does not hold.

## Test vectors

Every contract carries **at least one vector per numbered rule** plus the edge
cases of each rule. A computing primitive without vectors is a claim, not a
contract.

The vectors live next to the contract as `<name>.vectors.yaml`, in the format
of [`vectors.schema.json`](../schema/vectors.schema.json). A dataset argument
is written `{ dataset: <name> }` and pinned in the file's `datasets`; an absent
value, as argument or result, is `{ absent: true }`.
