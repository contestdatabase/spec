# Changelog

The format follows Semantic Versioning: a new element type, a new catalogue
type, or a new language capability is a version jump, not a free-form field
in the document.

## 0.1 — unpublished

First version. Formalises what six hand-written contests forced.

### Included

- **Document layout:** `identity` (with `uuid` as identifier, `slug` as
  handle), `schedule` with `recurrence` in words and `window` in weekdays,
  `operating`, `power_classes`, `categories` with `expand`, `definitions`,
  `exchange` as a branch list, `scoring`, `constraints`, `overlays`,
  `operator_profile`, `primitives`, `conformance`.
- **Registry API** in `openapi.json` (OpenAPI 3.1): list, contest, version,
  instances, instance, read-only. A contest is addressed by uuid or slug, a
  former slug answers 301, an instance by its UTC start date. Answers refer
  to the document schemas instead of restating them.
- **Seven element types**, closed: `rst`, `serial`, `enum`, `number`,
  `string`, `callsign`, `locator`. `length` is the only shape specification.
- **Fourteen constraint types**, closed catalogue, each with a fixed
  enforceability level. `permission` has three values, not two.
- **Eight category dimensions**, closed, grounded in what the entrant
  declares rather than in a log format.
- **Two grammars:** conditions purely boolean, `formula` arithmetic without
  paths and without primitives.
- **Three point forms:** a number, `by_group`, and the transform form
  `{ value_of, round, plus }`.
- **Nine primitives** with contract and test vectors. The vectors are
  machine-readable (`primitives/<name>.vectors.yaml`, format
  `schema/vectors.schema.json`) and pin the dataset version they were written
  against, so an implementation can run them as they are.
- **Normative texts:** `expression-language.md`, `absent-values.md`,
  `qso-validity.md`, `element-types.md`, `operator-profile.md`,
  `category-dimensions.md`, `constraint-catalogue.md` and
  `document-structure.md` state what the schema cannot: the grammars, the
  semantics, and the reasons. The schemas refer to them.
- **Expression grammar:** an `ident` may contain `-`. Five expressions in
  the contests pass a dataset name such as `cqww-countries`, which the
  grammar could not parse. Lexical rules — whitespace, reserved words,
  strings without escapes — are now written down (section 1.3).
- **Types of values** are written down (`expression-language.md`,
  section 2): `serial` and `number` are numbers, every other element type a
  string, `multiple` a list. Check 16 had nothing to check against.
- **Check 15** names what a path must point at; **check 21** says when a
  derived field such as `me.wve` counts as differing between two cases.
- **`expand` crosses in a fixed order**, the order of the dimension table —
  not in the order the keys are written. YAML and JSON objects are unordered,
  and canonical JSON sorts their keys; a document must expand the same way
  however it was written or stored.
- **`GATES.md` lists 25 machine checks**, up from 20. Six checks that the
  normative texts required were missing: dimension values in selectors exist,
  primitive arity, declared groups, every read `qso.X` is derived, unique
  element names per exchange branch, `cabrillo_name` matches `log_format`.
- - **Go module** `github.com/contestdatabase/spec`: `embed.go` exposes the
  schemas, contests, example, vectors and the negative-case table as one
  `fs.FS`, for the reference engine.

### Found and fixed while formalising

- The category dimension `mode` carried the ADIF spelling (`SSB`, `CW`) in
  all seven documents, even though its value space is the lower-case
  Cabrillo vocabulary. Two vocabularies in the same field — exactly the
  collision that had been flagged as a risk. Corrected to `ssb`/`cw`.
- A primitive call inside a YAML flow map was split at its comma:
  `{ derive: resolve_country(me.call, cqww-countries), … }` produced a
  truncated `derive` and a key `cqww-countries)`. YAML accepts this without
  error. Affected `cq-ww-ssb` and `full-spec`, now quoted.
- The `duration` pattern used a lookahead, which RE2-based validators (Go,
  Rust) cannot compile and which lies outside the portable regex subset of
  JSON Schema 2020-12. Rewritten without it; it also no longer accepts a
  dangling `T` such as `P1DT`, which ISO 8601 forbids.
- `helvetia` called `resolve_dxcc` and `resolve_continent` with the call
  sign only; both contracts take the dataset as a second argument. Found by
  gate 2's arity check, now `(worked.call, cty)`.
- Gate 2's reference checks found more: `arrl-ss-ssb` used the vocabulary
  `ss-precedence` without pinning it; `full-spec` named categories it does
  not have (`ms-low`, the WPX multi classes, the Sweepstakes classes in a
  `by_category` without `default`) and three vocabularies it did not pin.
- Checks 8 and 15 found that `full-spec` read `received.section` without
  sending it, and declared `zone`, `location` and `country` without reading
  or sending them. The else branch now sends all three elements, and a
  same-country rule reads `me.country`.
- Check 22 found that every document expanded over `power` without setting
  it: the power class stood only in the id. All 14 categories, and the
  example in `document-structure.md`, now write `power: "{power}"`, and
  check 19 requires it. `full-spec` also said `location_region` both is and
  is not required for `school`; the general entry now excepts it.
- Check 23 warns only about a constant dimension, as its reasoning in
  `category-dimensions.md` always said. As written it warned about almost
  every dimension of every document.
- `full-spec` has a second conformance case, as check 21 requires of a
  document whose scoring reads `me.*`. Like the first, it has no `expected`.
- `cty` is pinned to `cty-3639` (30 November 2026) instead of `cty-3501`,
  which nobody had at hand and nothing had computed with. The file itself is
  now in `data/cty/cty-3639/`, byte for byte, with its MIT notice, and
  embedded in `spec.FS`. All cty vectors hold against it.
- `resolve_dxcc` vector 4b: the contract's own example `KH6XX/W8` → `K`. No
  vector checked an added prefix written after the callsign.
- `arrl-sections` is pinned to `adif-3.1.8` instead of an unversioned
  "2024": the ADIF enumeration *ARRL Section* is the same 85 sections, with
  dates, in a versioned artifact. `data/adif/adif-3.1.8/arrl_section.tsv` is
  a transcription of that table; ADIF publishes it only as HTML.
- `full-spec` cases could not be scored: `canton` was required of every
  entrant, W1AW included, and case 1 lacked `check`, `locator` and `power`.
  `canton` is now `required_when: "me.dxcc == 'HB'"`, as in helvetia.
- `document-structure.md` 4.2: a `qso_valid` requirement "matched" when it
  rejected a QSO.
- `expression-language.md` 3: `mode` is the QSO's ADIF mode (`SSB`), `me.mode`
  the category dimension (`ssb`); they are not compared directly.
- `absent-values.md` 3.4: "read anywhere in scoring" is static — named in
  the scoring block, whether or not the rule is reached for a given QSO.
- `is_in_dataset` vector 6: `GTA`, deleted in 2023, is no key.
- `prefix-allocations` is pinned to `cty-3639` instead of `itu-2024`. The
  ITU table is not free to redistribute, and the contract asks the dataset
  only whether a prefix is allocated, which `cty.dat` answers.
- `window.end` is the last minute that counts, through its 59th second, and
  `end_utc` the last second. `iaru-r1-145mhz` ended at `14:00`, the other five
  at the minute before; it now ends at `13:59` like them. Check 25 says how
  start, end and duration fit.
- `instances/`: the 2026 running of each of the six contests. The schema had
  no example instance until now.
- `status` is no longer a field of the document. A published version never
  changes, so it could not turn `superseded` without being edited; the
  lifecycle is the registry's state and the API reports it per version.
  `conformance` is now always required, where before only a published
  document needed it.
- `identity.slug` may not take the shape of a uuid: the API takes either in
  the same path segment.
- `identity.slug` is new: the handle in its **own** namespace. Neither
  `cabrillo_name` nor `adif_contest_id` can serve as it — `iaru-r1-145mhz`
  has neither.

### Tooling

None in this repository. Checking the documents against the schemas and the
negative cases is the reference engine's job.

### Explicitly open

- Whether a heard-only contact (SWL) counts as a QSO at all is deferred.
- Gate 2 checks 1 to 25 from `GATES.md` are not built yet.
- No licence. A standard without a licence is not adoptable; that is the
  next decision and it blocks release as 1.0.
