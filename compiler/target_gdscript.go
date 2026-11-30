//go:build schema_leg_gdscript

// One built-in target, registered from its own init so a target is one file
// and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
//
// Scaffolded by `schema new-leg gdscript`: the GDScript (Godot 4) port
// (docs/PORT-GDSCRIPT.md). The schema_leg_gdscript tag keeps this target out
// of the builtins until the port's slots have landed; `go build -tags
// schema_leg_gdscript` is `schema generate --lang gdscript`. Drop the tag when
// the port joins the builtins.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/gdscript"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type gdscriptTarget struct{}

func (gdscriptTarget) Names() []string { return []string{"gdscript"} }

// Generate runs the compiler's shared refusals, then the GDScript emitter,
// which refuses by name every construct whose slot has not landed
// (internal/codegen/gdscript/slots.go). A slot that lifts one of the shared
// refusals below registers its target from its own
// compiler/carries_gdscript_<slot>.go (registerCarried, registerMapCarrier,
// registerListCarrier, registerOptionalArrayCarrier, ...), never here.
func (gdscriptTarget) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "gdscript"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "gdscript"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "gdscript"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "gdscript"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "gdscript"); err != nil {
		return nil, err
	}
	return gdscript.Generate(u)
}

func init() {
	// the table surface, table arms, arrays of unions and both blobs are
	// carried at the compiler's level: the emitter refuses each by its slot
	registerBuiltin(gdscriptTarget{}, true, true, true, true)
}
