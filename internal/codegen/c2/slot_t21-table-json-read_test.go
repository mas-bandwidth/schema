//go:build schema_leg_c2

// The t21-table-json-read slot test (docs/briefs/SLOT-DIGESTS.md): member names match fields; 16 number/text rules; hostile verdicts are law. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T21TableJsonRead(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t21-table-json-read")
}

func TestSlot_C2_T21TableJsonReadNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t21-table-json-read")
}
