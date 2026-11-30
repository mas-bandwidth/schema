//go:build schema_leg_lua2

// The lua2 backend, registered from its own init so a target is one file and
// a new one adds a file (docs/CONTRIBUTING.md, "Adding a language"). It stays
// behind the schema_leg_lua2 tag until the packet and table surfaces carry
// conformance claims.
//
// The target registers tables, arms, union arrays and blobs (registerBuiltin's
// four flags) and names NO hardcoded refuseTables here: unported construct
// refusals are delegated to lua2.Generate and refuseUnported / refuseMaps /
// refuseLists / refuseOptionalArrays, so individual table, packet and fixed
// slots work standalone at base while the constructs a slot has not reached
// are refused loudly by name.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/lua2"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type lua2Target struct{}

func (lua2Target) Names() []string { return []string{"lua2"} }

func (lua2Target) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "lua2"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "lua2"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "lua2"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "lua2"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "lua2"); err != nil {
		return nil, err
	}
	return lua2.Generate(u)
}

func init() {
	registerBuiltin(lua2Target{}, true, true, true, true)
}
