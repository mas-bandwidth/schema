// slot_f04-cook-form.go is the generator hook for the f04-cook-form slot
// (docs/PORT-GOOSE2.md, "THE SLOTS"). At base the slot is unimplemented:
// its hook only registers the slot, and the emitter refuses the constructs
// the slot owns by name, so an unimplemented slot never blocks anything
// another slot already carries.
package goose2

func init() {
	registerSlot("f04-cook-form")
}
