package fsharp

import "testing"

// TestSlot_FSharp_F05ReflectionDescriptors is slot f05-reflection-descriptors's gate: the slot is installed and its
// vectors (slotSpecs["f05-reflection-descriptors"], slotgate_test.go) pass through the generated F# under
// the pinned .NET SDK. It fails at base, `unimplemented: f05-reflection-descriptors`.
func TestSlot_FSharp_F05ReflectionDescriptors(t *testing.T) {
	slotGate(t, "f05-reflection-descriptors")
}

// TestSlot_FSharp_F05ReflectionDescriptorsNegativeControl runs the same vectors with each expected
// answer mutated and requires the gate to go red on every one: a gate that cannot fail
// proves nothing. It fails at base, `unimplemented: f05-reflection-descriptors`.
func TestSlot_FSharp_F05ReflectionDescriptorsNegativeControl(t *testing.T) {
	slotNegativeControl(t, "f05-reflection-descriptors")
}
