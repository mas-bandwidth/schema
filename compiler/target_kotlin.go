//go:build schema_leg_kotlin

// One built-in target, registered from its own init so a target is one file
// and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
//
// Scaffolded by `schema new-leg kotlin`. The schema_leg_kotlin tag keeps this
// target out of the builtins until the packet surface has claims in
// compiler/*_test.go; `go build -tags schema_leg_kotlin` is `schema generate --lang kotlin`.
// Drop the tag when the port joins the builtins.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type kotlinTarget struct{}

func (kotlinTarget) Names() []string { return []string{"kotlin"} }

func (kotlinTarget) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "kotlin"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "kotlin"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "kotlin"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "kotlin"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "kotlin"); err != nil {
		return nil, err
	}
	if err := refuseTables(u, "kotlin"); err != nil {
		return nil, err
	}
	return kotlin.Generate(u)
}

func init() {
	registerBuiltin(kotlinTarget{}, false, false, false, false)
}
