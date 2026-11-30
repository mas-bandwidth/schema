package fsharp

// Slot f05-reflection-descriptors (fixed): the reflection descriptors (SPEC-TABLES §8).
//
// The card that carries this slot replaces installF05ReflectionDescriptors's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_f05-reflection-descriptors.fs, its gate slot_f05-reflection-descriptors-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installF05ReflectionDescriptors(r *Registry) error {
	_ = r
	return errUnported("f05-reflection-descriptors")
}
