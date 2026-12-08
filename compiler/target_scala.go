//go:build schema_leg_scala

// One built-in target, registered from its own init so a target is one file
// and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
//
// Scaffolded by `schema new-leg scala`. The schema_leg_scala tag keeps this
// target out of the builtins until the packet surface has claims in
// compiler/*_test.go; `go build -tags schema_leg_scala` is `schema generate --lang scala`.
// Drop the tag when the port joins the builtins.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type scalaTarget struct{}

func (scalaTarget) Names() []string { return []string{"scala"} }

func (scalaTarget) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	return scala.Generate(u)
}

func (scalaTarget) Carries() []string { return scala.Carries() }

func init() {
	registerBuiltin(scalaTarget{}, false, false, false, false)
}
