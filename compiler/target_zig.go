//go:build schema_leg_zig

// One built-in target, registered from its own init so a target is one file
// and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
//
// Scaffolded by `schema new-leg zig`. The schema_leg_zig tag keeps this
// target out of the builtins until the packet surface has claims in
// compiler/*_test.go; `go build -tags schema_leg_zig` is `schema generate --lang zig`.
// Drop the tag when the port joins the builtins.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/zig"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type zigTarget struct{}

func (zigTarget) Names() []string { return []string{"zig"} }

func (zigTarget) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "zig"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "zig"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "zig"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "zig"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "zig"); err != nil {
		return nil, err
	}
	if err := refuseTables(u, "zig"); err != nil {
		return nil, err
	}
	return zig.Generate(u)
}

func init() {
	registerBuiltin(zigTarget{}, false, false, false, false)
}
