//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlotRegistry guards the pre-wired slot surface: exactly the 36 slots,
// each with an emitter hook and a runtime stub, and the runtime stub set
// matching the hook set one-to-one.
func TestSlotRegistry(t *testing.T) {
	names := SlotNames()
	if len(names) != 36 {
		t.Fatalf("expected 36 slots, got %d: %v", len(names), names)
	}
	for _, name := range names {
		if slotHooks[name] == nil {
			t.Fatalf("slot %q has no emitter hook", name)
		}
		if _, err := runtimeStub(name); err != nil {
			t.Fatalf("slot %q has no runtime stub: %v", name, err)
		}
	}
	paths := runtimeStubPaths()
	if len(paths) != 36 {
		t.Fatalf("expected 36 runtime stubs, got %d: %v", len(paths), paths)
	}
}
