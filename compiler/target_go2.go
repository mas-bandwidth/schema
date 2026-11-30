//go:build schema_leg_go2

// One built-in target, registered from its own init so a target is one file
// and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
//
// The schema_leg_go2 tag keeps this target out of the builtins until the
// packet surface has claims; `go build -tags schema_leg_go2` is
// `schema generate --lang go2`.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/go2"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type go2Target struct{}

func (go2Target) Names() []string { return []string{"go2"} }

func (go2Target) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := refuseUnported(u, "go2"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "go2"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "go2"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "go2"); err != nil {
		return nil, err
	}
	return go2.Generate(u)
}

func init() {
	registerBuiltin(go2Target{}, true, true, true, true)
}
