//go:build schema_leg_gdscript

package compiler

// GDScript carries no tagged construct at the foundation. A slot that lands
// one adds compiler/carries_gdscript_<slot>.go calling registerCarried
// ("gdscript", carry...), which Go runs after this file's init
// (docs/PORT-GDSCRIPT.md, THE SLOTS).
func init() {
	registerCarries("gdscript")
}
