//go:build schema_leg_swift

// One built-in target, registered from its own init so a target is one file
// and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
//
// Scaffolded by `schema new-leg swift`; docs/PORT-SWIFT.md is the port's
// design. The schema_leg_swift tag keeps this target out of the default
// builtins until the packet surface has claims in compiler/*_test.go;
// `go build -tags schema_leg_swift` is `schema generate --lang swift`. Drop
// the tag when the port joins the builtins.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/swift"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type swiftTarget struct{}

func (swiftTarget) Names() []string { return []string{"swift"} }

func (swiftTarget) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "swift"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "swift"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "swift"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "swift"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "swift"); err != nil {
		return nil, err
	}
	if err := refuseTables(u, "swift"); err != nil {
		return nil, err
	}
	return swift.Generate(u)
}

func init() {
	registerBuiltin(swiftTarget{}, false, false, false, false)
}
