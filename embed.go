// Package spec makes the machine-readable part of the ACD standard available
// to Go code: the JSON Schemas, the contest documents, the example, the
// primitive test vectors, the table of negative cases, the pinned reference
// data and the registry API description. Paths inside FS are the same as in this repository, e.g.
// "schema/contest.schema.json".
package spec

import "embed"

//go:embed schema/*.schema.json contests/*.acd.yaml examples/*.acd.yaml instances/*.acd.yaml primitives/*.vectors.yaml tests/mutations.yaml data openapi.json
var FS embed.FS
