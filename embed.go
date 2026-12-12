// Package spec makes the machine-readable part of the ACD standard available
// to Go code: the JSON Schemas, the contest documents, the example, the
// primitive test vectors, the table of negative cases and the pinned
// reference data. Paths inside FS are the same as in this repository, e.g.
// "schema/contest.schema.json".
package spec

import "embed"

//go:embed schema/*.schema.json contests/*.acd.yaml examples/*.acd.yaml primitives/*.vectors.yaml tests/mutations.yaml data
var FS embed.FS
