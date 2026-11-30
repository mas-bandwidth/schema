//go:build schema_leg_moo2

// One built-in target, registered from its own init so a target is one file
// and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
//
// The schema_leg_moo2 tag keeps this target out of the builtins until the
// packet surface has claims in compiler/*_test.go; `go build -tags schema_leg_moo2`
// is `schema generate --lang moo2`.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/moo2"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type moo2Target struct{}

func (moo2Target) Names() []string { return []string{"moo2"} }

// Generate refuses the constructs moo2 does not carry, then delegates the
// rest of the unported-construct refusals to moo2.Generate: there is no
// hardcoded refuseTables here because moo2 carries the table wire, so each
// table/packet/fixed slot card lands standalone at base.
func (moo2Target) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "moo2"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "moo2"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "moo2"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "moo2"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "moo2"); err != nil {
		return nil, err
	}
	return moo2.Generate(u)
}

func init() {
	registerBuiltin(moo2Target{}, true, true, true, true)
}
