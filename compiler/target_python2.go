//go:build schema_leg_python2

// The python2 built-in target, registered from its own init so a target is one
// file (docs/CONTRIBUTING.md, "Adding a language"). The schema_leg_python2 tag
// keeps this target out of the builtins until the port joins them.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/python2"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type python2Target struct{}

func (python2Target) Names() []string { return []string{"python2"} }

// Generate delegates the unported-construct refusals to the named helpers —
// refuseUnported, refuseOptionalArrays, refuseMaps and refuseLists — so a
// unit using a construct this slot does not carry is refused by name, and a
// unit using only what it does carry reaches python2.Generate. There is no
// hardcoded refuseTables: this target carries a table backend, so tables are
// accepted and the refusal for any table construct it does not carry comes
// from python2.Generate itself.
func (python2Target) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "python2"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "python2"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "python2"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "python2"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "python2"); err != nil {
		return nil, err
	}
	return python2.Generate(u)
}

func init() {
	registerBuiltin(python2Target{}, true, true, true, true)
}
