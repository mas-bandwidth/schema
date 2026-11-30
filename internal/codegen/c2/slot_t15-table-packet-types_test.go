//go:build schema_leg_c2

// The t15-table-packet-types slot test (docs/briefs/SLOT-DIGESTS.md): embedded packet value bit-packed LSB-first; table position resumes after it. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T15TablePacketTypes(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t15-table-packet-types")
}

func TestSlot_C2_T15TablePacketTypesNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t15-table-packet-types")
}
