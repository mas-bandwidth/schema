//go:build schema_leg_js2

// The js2 built-in target, registered from its own init so a target is one
// file and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
//
// js2 registers with tables, arms, union arrays and blobs all true: the target
// is the table, packet and fixed-form carrier, and the granular refusals for
// the constructs each slot has not yet ported live in internal/codegen/js2's
// Generate rather than in a hardcoded refuseTables here, so an individual
// table/packet/fixed slot works standalone at base.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/js2"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type js2Target struct{}

func (js2Target) Names() []string { return []string{"js2"} }

func (js2Target) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := refuseUnported(u, "js2"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "js2"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "js2"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "js2"); err != nil {
		return nil, err
	}
	return js2.Generate(u)
}

func init() {
	registerBuiltin(js2Target{}, true, true, true, true)
}
