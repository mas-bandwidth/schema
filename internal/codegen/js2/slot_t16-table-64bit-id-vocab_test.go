//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T16Table64BitIdVocab is the t16-table-64bit-id-vocab slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T16Table64BitIdVocab(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t16-table-64bit-id-vocab")
}

// TestSlot_Js2_T16Table64BitIdVocabNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T16Table64BitIdVocabNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t16-table-64bit-id-vocab")
}
