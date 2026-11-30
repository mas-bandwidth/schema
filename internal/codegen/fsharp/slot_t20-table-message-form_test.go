package fsharp

import "testing"

// TestSlot_FSharp_T20TableMessageForm is slot t20-table-message-form's gate: the slot is installed and its
// vectors (slotSpecs["t20-table-message-form"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: t20-table-message-form`.
func TestSlot_FSharp_T20TableMessageForm(t *testing.T) {
	slotGate(t, "t20-table-message-form")
}

// TestSlot_FSharp_T20TableMessageFormNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: t20-table-message-form`.
func TestSlot_FSharp_T20TableMessageFormNegativeControl(t *testing.T) {
	slotNegativeControl(t, "t20-table-message-form")
}
