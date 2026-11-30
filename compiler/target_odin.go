//go:build schema_leg_odin

// One built-in target, registered from its own init so a target is one file
// and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
//
// Scaffolded by `schema new-leg odin`. The schema_leg_odin tag keeps this
// target out of the builtins until the packet surface has claims in
// compiler/*_test.go; `go build -tags schema_leg_odin` is `schema generate --lang odin`.
// Drop the tag when the port joins the builtins.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/odin"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type odinTarget struct{}

func (odinTarget) Names() []string { return []string{"odin"} }

func (odinTarget) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "odin"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "odin"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "odin"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "odin"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "odin"); err != nil {
		return nil, err
	}
	if err := refuseTables(u, "odin"); err != nil {
		return nil, err
	}
	return odin.Generate(u)
}

func init() {
	registerBuiltin(odinTarget{}, false, false, false, false)
}
