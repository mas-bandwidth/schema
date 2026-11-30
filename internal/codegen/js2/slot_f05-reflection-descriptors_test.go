//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_F05ReflectionDescriptors is the f05-reflection-descriptors slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_F05ReflectionDescriptors(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-f05-reflection-descriptors")
}

// TestSlot_Js2_F05ReflectionDescriptorsNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_F05ReflectionDescriptorsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-f05-reflection-descriptors")
}
