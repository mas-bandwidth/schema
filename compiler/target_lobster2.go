//go:build schema_leg_lobster2

package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/lobster2"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// lobster2Target is the clean-room lobster2 backend: one file, one target
// (docs/CONTRIBUTING.md, "Adding a language"). The emitter lives behind the
// schema_leg_lobster2 tag until its slots land; `go build -tags
// schema_leg_lobster2` is `schema generate --lang lobster2`.
type lobster2Target struct{}

func (lobster2Target) Names() []string { return []string{"lobster2"} }

// Generate refuses nothing the emitter has not met: the unported-construct
// refusals (value defaults, was rows, table arms, void arms, union arrays,
// byte buffers), the map, the unbounded list and the optional array, each by
// name — then delegates to lobster2.Generate. There is no hardcoded
// refuseTables here: lobster2 registers tables, so a packet-only, a
// table-only and a fixed-only unit all generate standalone at base, and each
// construct's own refusal names the construct.
func (lobster2Target) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := refuseUnported(u, "lobster2"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "lobster2"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "lobster2"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "lobster2"); err != nil {
		return nil, err
	}
	return lobster2.Generate(u)
}

func init() {
	registerBuiltin(lobster2Target{}, true, true, true, true)
}
