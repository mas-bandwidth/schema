//go:build schema_leg_fsharp

// One built-in target, registered from its own init so a target is one file
// and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
//
// Scaffolded by `schema new-leg fsharp`; docs/PORT-FSHARP.md is the port's
// design. The schema_leg_fsharp tag keeps this target out of the default
// builtins until the packet surface has claims in compiler/*_test.go;
// `go build -tags schema_leg_fsharp` is `schema generate --lang fsharp`. Drop
// the tag when the port joins the builtins.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/fsharp"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type fsharpTarget struct{}

func (fsharpTarget) Names() []string { return []string{"fsharp"} }

// Generate is the F# foundation's output: one .fs file per schema file, the
// runtime in runtime/, and CompileOrder.props (docs/PORT-FSHARP.md, THE
// RUNTIME LAYOUT). The foundation carries no construct, so every declaration
// whose closure uses a construct no installed slot carries is refused by name
// inside internal/codegen/fsharp, naming the construct and its slot. Tables are
// refused here until a table slot is installed, when refuseTables is lifted.
func (fsharpTarget) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := refuseTables(u, "fsharp"); err != nil {
		return nil, err
	}
	return fsharp.Generate(u)
}

func init() {
	registerBuiltin(fsharpTarget{}, false, false, false, false)
}
