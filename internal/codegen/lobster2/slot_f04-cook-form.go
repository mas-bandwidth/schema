//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("f04-cook-form", slotF04CookForm)
}

// slotF04CookForm is the pre-wired emitter/carrier hook for the f04-cook-form slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotF04CookForm() error {
	return slotUnimplemented("f04-cook-form")
}
