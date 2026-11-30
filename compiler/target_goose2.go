//go:build schema_leg_goose2

package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/goose2"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// goose2Target is the goose2 backend. It registers no hardcoded refuseTables:
// the emitter (goose2.Generate) names the unported constructs, so individual
// table, packet and fixed slots work standalone at base.
type goose2Target struct{}

func (goose2Target) Names() []string { return []string{"goose2"} }

func (goose2Target) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := refuseUnported(u, "goose2"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "goose2"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "goose2"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "goose2"); err != nil {
		return nil, err
	}
	return goose2.Generate(u)
}

func init() {
	registerBuiltin(goose2Target{}, true, true, true, true)
}
