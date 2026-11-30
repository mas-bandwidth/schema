//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T16Table64bitIdVocab fails at base: the t16-table-64bit-id-vocab slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T16Table64bitIdVocab(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t16-table-64bit-id-vocab")
}

// TestSlot_Rust2_T16Table64bitIdVocabNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T16Table64bitIdVocabNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t16-table-64bit-id-vocab")
}
