# Reference data

The datasets that documents pin in `scoring.reference_data`, byte for byte as
their publisher released them. Layout: `data/<artifact>/<version>/`. A file
here is never edited; a new release is a new version directory.

| Artifact | Version | Read as | Source | License |
|---|---|---|---|---|
| `cty` | `cty-3639` | `cty`, `cqww-countries`, `prefix-allocations` | Contest Country Files #3639, 30 November 2026, [country-files.com](https://www.country-files.com/) | MIT, see `copyright.txt` |
| `adif` | `adif-3.1.8` | `arrl-sections` | ADIF 3.1.8, updated 2026-10-12, [adif.org](https://adif.org/318/ADIF_318.htm), enumeration *ARRL Section* | ADIF is published as an open standard; no license is stated |

**`adif-3.1.8` is a transcription, not the publisher's bytes:** ADIF publishes
its enumerations only inside the HTML specification. `arrl_section.tsv`
carries the abbreviation, from date and deleted date of every row of the
*ARRL Section* table, in its order. A section with a deleted date is not in
`arrl-sections`; the 85 that remain are exactly the list on arrl.org.

`prefix-allocations` is `cty.dat` asked only whether a prefix is allocated at
all (`resolve_wpx_prefix` rule 2), see
[`resolve_wpx_prefix.md`](../primitives/resolve_wpx_prefix.md).

`cqww-countries` is the same `cty.dat`, read with the entries whose primary
prefix starts with `*` (valid for CQ WW and WAE only), see
[`resolve_country.md`](../primitives/resolve_country.md), section 5.
