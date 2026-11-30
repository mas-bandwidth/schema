//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_P08PacketStructsUnions is slot p08-packet-structs-unions's gate: packet nested type fields (across files) and unions.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_P08PacketStructsUnions(t *testing.T) {
	t.Parallel()
	requireSlot(t, "p08-packet-structs-unions")
	t.Fatal("unimplemented: p08-packet-structs-unions: the slot's proof is its card's")
}

// TestSlot_GDScript_P08PacketStructsUnionsNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_P08PacketStructsUnionsNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "p08-packet-structs-unions")
	t.Fatal("unimplemented: p08-packet-structs-unions: the slot's negative control is its card's")
}
