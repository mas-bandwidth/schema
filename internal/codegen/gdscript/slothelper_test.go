//go:build schema_leg_gdscript

package gdscript

import "testing"

// requireSlot fails the test while the slot answers an error: at the
// foundation, "unimplemented: <slot>" (docs/PORT-GDSCRIPT.md, THE SLOTS).
func requireSlot(t *testing.T, id string) *Carrier {
	t.Helper()
	c, err := SlotCarrier(id)
	if err != nil {
		t.Fatal(err)
	}
	if c == nil {
		t.Fatalf("slot %s answered no carrier", id)
	}
	return c
}
