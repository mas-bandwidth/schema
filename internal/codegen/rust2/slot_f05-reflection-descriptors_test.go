//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_F05ReflectionDescriptors fails at base: the f05-reflection-descriptors slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_F05ReflectionDescriptors(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-f05-reflection-descriptors")
}

// TestSlot_Rust2_F05ReflectionDescriptorsNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_F05ReflectionDescriptorsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-f05-reflection-descriptors")
}
