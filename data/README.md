# Reference data

The datasets that documents pin in `scoring.reference_data`, byte for byte as
their publisher released them. Layout: `data/<artifact>/<version>/`. A file
here is never edited; a new release is a new version directory.

| Artifact | Version | Read as | Source | License |
|---|---|---|---|---|
| `cty` | `cty-3639` | `cty`, `cqww-countries` | Contest Country Files #3639, 30 November 2026, [country-files.com](https://www.country-files.com/) | MIT, see `copyright.txt` |

`cqww-countries` is the same `cty.dat`, read with the entries whose primary
prefix starts with `*` (valid for CQ WW and WAE only), see
[`resolve_country.md`](../primitives/resolve_country.md), section 5.
