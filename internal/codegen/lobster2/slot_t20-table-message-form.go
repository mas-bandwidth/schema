//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t20-table-message-form", slotT20TableMessageForm)
}

// slotT20TableMessageForm is the pre-wired emitter/carrier hook for the t20-table-message-form slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT20TableMessageForm() error {
	return slotUnimplemented("t20-table-message-form")
}
