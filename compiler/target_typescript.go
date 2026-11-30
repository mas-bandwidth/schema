//go:build schema_leg_typescript

// One target behind its build tag, registered from its own init so a target is
// one file and a new one adds a file (docs/CONTRIBUTING.md, "Adding a
// language"). The schema_leg_typescript tag keeps this target out of the
// builtins until the packet surface has claims in compiler/*_test.go;
// `go build -tags schema_leg_typescript` is `schema generate --lang typescript`.
// Drop the tag when the port joins the builtins.
package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/typescript"
	"github.com/mas-bandwidth/schema/v3/ir"
)

type typescriptTarget struct{}

func (typescriptTarget) Names() []string { return []string{"typescript", "ts"} }

func (typescriptTarget) Generate(u *ir.Unit, _ Options) (map[string][]byte, error) {
	if err := refuseUnported(u, "typescript"); err != nil {
		return nil, err
	}
	if err := refuseOptionalArrays(u, "typescript"); err != nil {
		return nil, err
	}
	if err := refuseMaps(u, "typescript"); err != nil {
		return nil, err
	}
	if err := refuseLists(u, "typescript"); err != nil {
		return nil, err
	}
	return typescript.Generate(u)
}

// The typescriptTarget is not registered through registerBuiltin yet:
// TypeScript's reserved words live in internal/codegen/typescript/names.go
// rather than in internal/check (SPEC §4.6), and registerBuiltin's
// requireReservedWords demands that row. The reserved-word row and the
// registerBuiltin call land together when the packet surface gains its
// claims; until then the tag keeps the target out of the builtins.
