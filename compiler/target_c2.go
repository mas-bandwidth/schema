//go:build schema_leg_c2

// The c2 built-in target, registered from its own file's init so a target is
// one file (docs/CONTRIBUTING.md, "Adding a language"). c2 registers tables,
// table arms, union arrays and both blob buffers as carried, with NO hardcoded
// refuseTables: unported constructs are refused by name in
// [c2Target.Generate] through refuseUnported / refuseMaps / refuseLists /
// refuseOptionalArrays, so a unit the foundation does not carry is refused
// loudly rather than emitted with the codec missing.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/c2"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type c2Target struct{}

func (c2Target) Names() []string { return []string{"c2"} }

func (c2Target) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := refuseUnported(u, "c2"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "c2"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "c2"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "c2"); err != nil {
		return nil, err
	}
	return c2.Generate(u)
}

func init() {
	registerBuiltin(c2Target{}, true, true, true, true)
}
