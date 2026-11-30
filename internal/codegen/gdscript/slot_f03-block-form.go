package gdscript

// slotF03BlockForm is slot f03-block-form's Carrier: the block form accelerator (SCHMABLK)
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface fixed).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_f03-block-form.gd and slot_f03-block-form_test.go.
func slotF03BlockForm() (*Carrier, error) {
	return nil, errUnported("f03-block-form")
}
