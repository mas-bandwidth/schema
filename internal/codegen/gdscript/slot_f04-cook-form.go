package gdscript

// slotF04CookForm is slot f04-cook-form's Carrier: the cooked form accelerator (SCHMCOOK)
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface fixed).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_f04-cook-form.gd and slot_f04-cook-form_test.go.
func slotF04CookForm() (*Carrier, error) {
	return nil, errUnported("f04-cook-form")
}
