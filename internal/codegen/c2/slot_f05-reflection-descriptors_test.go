//go:build schema_leg_c2

// The f05-reflection-descriptors slot test (docs/briefs/SLOT-DIGESTS.md): descriptors agree with generated code; unknown constructs refuse by name. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_F05ReflectionDescriptors(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-f05-reflection-descriptors")
}

func TestSlot_C2_F05ReflectionDescriptorsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-f05-reflection-descriptors")
}
