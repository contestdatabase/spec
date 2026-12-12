# ACD — Amateur Radio Contest Definition

A machine-readable format for contest rulebooks. A logging program reads an
ACD document and then knows what a QSO is worth, what a multiplier is, what
is permitted and what is not — without anyone casting the rules into code.

**This is the standard.** The server and frontend of contestdatabase.org are
delivery; the sentence "we read ACD 0.1" is only true if the standard exists
and is citable without the server.

**Version 0.1.** Not 1.0: the format has six hand-written contests behind it
and no independent implementation yet.

## The governing principle

> **ACD is purely declarative, never executive.**

A document describes rules, it does not execute them. Where a contest seems
to compute something, the question is whether the computation can be
**named** instead of written out. A submitted document is someone else's code
running in another party's scorer — so the expression language can do
nothing it does not need for a real contest: no arithmetic outside the
overall formula, no regular expressions, no built-in functions, no
recursion.

## Layout

```
schema/contest.schema.json    the contest document
schema/instance.schema.json   an edition with concrete UTC times
schema/operator.schema.json   the operator profile
schema/common.schema.json     shared building blocks
schema/vectors.schema.json    the format of the primitive test vectors
primitives/                   one contract per primitive, plus its <name>.vectors.yaml
contests/                     the six hand-transcribed contests
instances/                    their 2026 runnings, dates worked out from `recurrence`
examples/full-spec.acd.yaml   an invented document with every construct
tests/mutations.yaml          the negative cases, as a table of one-line breakages
data/                         the pinned reference data, byte for byte, with source and license
openapi.json                  the registry API: paths, answers, status codes (OpenAPI 3.1)
embed.go                      the machine-readable files above, as a Go module
GATES.md                      what is checked, and what the schema cannot do
expression-language.md        the two grammars: conditions and `formula`
absent-values.md              what a missing value does to a rule, a multiplier, a QSO
qso-validity.md               when a contact counts at all
element-types.md              the seven types of an exchange element
operator-profile.md           what `me.*` holds, and who declares it
category-dimensions.md        what is a category and what is a constraint
constraint-catalogue.md       the fourteen constraint types
document-structure.md         `expand`, `window`, sibling contests, names, conformance cases
```

Three inputs produce a score, and the format keeps them apart:

```
Contest document  ─┐
Operator profile   ─┼──> Reference engine ──> claimed_score + breakdown
Log                ─┘
```

## Checking

The schemas are plain JSON Schema Draft 2020-12; any conforming validator will
do. The reference engine (its own repository) checks this repository in both
directions: every contest and the union example must pass, and every case in
`tests/mutations.yaml` — a real document broken in exactly one way — must
**fail**. The second half is the one with teeth.

`make test` checks formatting and that every primitive contract ships its vectors.

**What the schema cannot check is listed in full in `GATES.md`.** In short:
anything that weighs two parts of the document against each other needs a
linter, which does not exist yet.

## Where this comes from

Six real contests were transcribed into the format **by hand**, and every
conformance case was calculated by hand, before a single line of code
existed:

| Contest | what it forced |
|---|---|
| `helvetia` | conditional exchange, team rule |
| `cq-ww-ssb` | control group, two country lists side by side |
| `cq-wpx-ssb` | points as a table, one computing primitive |
| `arrl-dx-ssb` | two multiplier definitions in one document |
| `arrl-ss-ssb` | a document that looks nothing up at all |
| `iaru-r1-145mhz` | computed points, locator, and no Cabrillo |

Each construct in the format is there because one of those six needed it, and
none is there on stock. Where the shape of a construct was not obvious, the
reasoning is written down next to it: the comments in `contests/` and
`examples/full-spec.acd.yaml` say which alternative was rejected and what it
would have cost.

The direction of travel is worth stating, because it is the opposite of what a
growing format usually does. The expression language ended this process
**smaller** than it began: with points expressible declaratively, no `when`,
`then` or `derive` in any of the six documents contains arithmetic, so
arithmetic and the ordering comparisons were struck from the grammar
altogether. The only operator left in the whole corpus is the `*` in
`formula`.

## What ACD is not

Not a log format (Cabrillo, EDI and ADIF exist for that), not a scoring
engine, not adjudication. `score_type` knows exactly one value: `claimed`.
