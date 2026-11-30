//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("f05-reflection-descriptors", slotF05ReflectionDescriptors)
}

// slotF05ReflectionDescriptors is the pre-wired emitter/carrier hook for the f05-reflection-descriptors slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotF05ReflectionDescriptors() error {
	return slotUnimplemented("f05-reflection-descriptors")
}
