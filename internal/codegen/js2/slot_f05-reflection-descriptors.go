//go:build schema_leg_js2

package js2

// slotF05ReflectionDescriptors is the f05-reflection-descriptors slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotF05ReflectionDescriptors = slotHook("f05-reflection-descriptors")
