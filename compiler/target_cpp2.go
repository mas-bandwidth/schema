//go:build schema_leg_cpp2

package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/cpp2"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type cpp2Target struct{}

func (cpp2Target) Names() []string { return []string{"cpp2"} }

// Generate delegates the shared construct refusals to the compiler's named
// refusals (docs/SPEC-TABLES.md §11) and the emission to the cpp2 emitter.
// There is NO hardcoded refuseTables here: the target claims tables, table
// arms, arrays of unions and both blob buffers at registration, so a
// table/packet/fixed slot works standalone at base, and any construct the
// emitter does not carry yet is refused by name inside cpp2.Generate.
func (cpp2Target) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "cpp2"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "cpp2"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "cpp2"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "cpp2"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "cpp2"); err != nil {
		return nil, err
	}
	return cpp2.Generate(u)
}

func init() {
	registerBuiltin(cpp2Target{}, true, true, true, true)
}
