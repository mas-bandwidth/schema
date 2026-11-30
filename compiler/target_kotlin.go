//go:build schema_leg_kotlin

package compiler

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// Generate emits the target sources for a checked unit.
func Generate(unit *ir.Unit) (map[string][]byte, error) {
	return kotlin.Generate(unit)
}
