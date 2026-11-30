//go:build schema_leg_java2

// One built-in target, registered from its own init so a target is one file
// and a new one adds a file (docs/CONTRIBUTING.md, "Adding a language").
//
// The schema_leg_java2 tag keeps this target out of the builtins until the
// surfaces have claims in compiler/*_test.go; `go build -tags schema_leg_java2`
// is `schema generate --lang java2`. Drop the tag when the port joins the
// builtins.
//
// java2 carries tables, table arms, union arrays and byte/string blobs today,
// so there is NO hardcoded refuseTables: the unported-construct refusals
// (refuseUnported, refuseMaps, refuseLists, refuseOptionalArrays) delegate the
// emission to java2.Generate, and each individual table/packet/fixed slot can
// stand alone at base without a sibling slot's constructs being refused.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/java2"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type java2Target struct{}

func (java2Target) Names() []string { return []string{"java2"} }

func (java2Target) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "java2"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "java2"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "java2"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "java2"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "java2"); err != nil {
		return nil, err
	}
	return java2.Generate(u)
}

func init() {
	registerBuiltin(java2Target{}, true, true, true, true)
}
