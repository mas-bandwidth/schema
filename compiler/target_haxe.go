//go:build schema_leg_haxe

// One built-in target, registered from its own init so a target is one file
// and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
//
// Scaffolded by `schema new-leg haxe`. The schema_leg_haxe tag keeps this
// target out of the builtins until the packet surface has claims in
// compiler/*_test.go; `go build -tags schema_leg_haxe` is `schema generate --lang haxe`.
// Drop the tag when the port joins the builtins.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/haxe"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type haxeTarget struct{}

func (haxeTarget) Names() []string { return []string{"haxe"} }

func (haxeTarget) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "haxe"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "haxe"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "haxe"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "haxe"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "haxe"); err != nil {
		return nil, err
	}
	if err := refuseTables(u, "haxe"); err != nil {
		return nil, err
	}
	return haxe.Generate(u)
}

func init() {
	registerBuiltin(haxeTarget{}, false, false, false, false)
}
