//go:build schema_leg_rust2

// The rust2 built-in target (docs/CONTRIBUTING.md, "Adding a language"). It
// carries tables, table arms, arrays of unions and both blobs; it refuses a
// unit it does not carry through the emitter's refusals rather than a
// hardcoded refuseTables, so individual table/packet/fixed slots work
// standalone.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/rust2"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type rust2Target struct{}

func (rust2Target) Names() []string { return []string{"rust2"} }

func (rust2Target) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "rust2"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "rust2"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "rust2"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "rust2"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "rust2"); err != nil {
		return nil, err
	}
	return rust2.Generate(u)
}

func init() {
	registerBuiltin(rust2Target{}, true, true, true, true)
}
