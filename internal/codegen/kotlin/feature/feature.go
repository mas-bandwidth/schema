// Package feature defines the contribution of an independent generator slot.
package feature

import "github.com/mas-bandwidth/schema/v3/ir"

// Output contains distinct generated source files. Complete names declarations
// fully encoded by this contribution. Partial helpers must leave Complete empty.
type Output struct {
	Files    map[string][]byte
	Complete []ir.Decl
}
