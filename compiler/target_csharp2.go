//go:build schema_leg_csharp2

// The csharp2 built-in target, registered from its own init so a target is
// one file and a new one adds a file (docs/CONTRIBUTING.md, "Adding a
// language"). It registers with tables, arms, union arrays and blobs carried,
// so no construct is refused by the builtin registry; the emitter
// (internal/codegen/csharp2) owns the refusals of constructs it has not met,
// via the refuseUnported / refuseMaps / refuseLists / refuseOptionalArrays
// batch below. That keeps the packet, table and fixed slots working standalone
// at this base while the shared refusals still fire by name.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/csharp2"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type csharp2Target struct{}

func (csharp2Target) Names() []string { return []string{"csharp2"} }

func (csharp2Target) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := ir.RefuseWideTableKinds(u, "csharp2"); err != nil {
		return nil, err
	}
	if err := refuseUnported(u, "csharp2"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "csharp2"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "csharp2"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "csharp2"); err != nil {
		return nil, err
	}
	return csharp2.Generate(u)
}

func init() {
	registerBuiltin(csharp2Target{}, true, true, true, true)
}
