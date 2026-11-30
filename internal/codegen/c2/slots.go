// The c2 port's surface is cut into thirty-six pre-wired slots
// (docs/PORT-C2.md "THE SLOTS", docs/briefs/SLOT-DIGESTS.md). Each slot owns
// four files: its emitter (slot_<slot>.go), its runtime header
// (runtime/slot_<slot>.h), its test (slot_<slot>_test.go) and its compiler
// carry registration (compiler/carries_c2_<slot>.go). This file is the one
// registry that names them in slot order and holds each slot's emitter/carrier
// hook, so a slot lands in four files without editing a shared table. The
// runtime headers beside this file are embedded so Generate emits them beside
// the unit and the harness compiles them all (docs/PORT-C2.md "THE RUNTIME").
package c2

import (
	"embed"
	"fmt"
)

//go:embed runtime/*.h
var runtimeHeaders embed.FS

// slot is one pre-wired feature surface of the c2 target.
type slot struct {
	id     string // the hyphenated slot id, e.g. "p03-ranged-int"
	family string // "packet", "table" or "fixed"
}

// slots names the thirty-six slots in slot order: the six fixed-form slots,
// then the eight packet slots, then the twenty-two table slots. The order is
// load-bearing (docs/PORT-C2.md "THE SLOTS").
var slots = []slot{
	{id: "f01-fixed-form-core", family: "fixed"},
	{id: "f02-fixed-form-evolution", family: "fixed"},
	{id: "f03-block-form", family: "fixed"},
	{id: "f04-cook-form", family: "fixed"},
	{id: "f05-reflection-descriptors", family: "fixed"},
	{id: "f06-cards-table", family: "fixed"},
	{id: "p01-const-enum-flags", family: "packet"},
	{id: "p02-int-bits", family: "packet"},
	{id: "p03-ranged-int", family: "packet"},
	{id: "p04-floats-compressed", family: "packet"},
	{id: "p05-int128-fixed", family: "packet"},
	{id: "p06-strings-bytes", family: "packet"},
	{id: "p07-packet-arrays", family: "packet"},
	{id: "p08-packet-structs-unions", family: "packet"},
	{id: "t01-table-scalars", family: "table"},
	{id: "t02-table-floats", family: "table"},
	{id: "t03-table-int128-fixed", family: "table"},
	{id: "t04-table-strings-bytes", family: "table"},
	{id: "t05-table-blobs", family: "table"},
	{id: "t06-table-by-value-pointers", family: "table"},
	{id: "t07-table-fixed-counted-arrays", family: "table"},
	{id: "t08-table-unbounded-lists", family: "table"},
	{id: "t09-table-pointer-lists", family: "table"},
	{id: "t10-table-keyed-arrays", family: "table"},
	{id: "t11-table-maps", family: "table"},
	{id: "t12-table-optionals", family: "table"},
	{id: "t13-table-unions-table-arms", family: "table"},
	{id: "t14-table-unions-any-arm", family: "table"},
	{id: "t15-table-packet-types", family: "table"},
	{id: "t16-table-64bit-id-vocab", family: "table"},
	{id: "t17-table-defaults-renames", family: "table"},
	{id: "t18-table-widening-evolution", family: "table"},
	{id: "t19-table-retain-unknown", family: "table"},
	{id: "t20-table-message-form", family: "table"},
	{id: "t21-table-json-read", family: "table"},
	{id: "t22-table-json-write", family: "table"},
}

// slotByID indexes the slot list by id.
var slotByID = func() map[string]slot {
	m := make(map[string]slot, len(slots))
	for _, s := range slots {
		m[s.id] = s
	}
	return m
}()

// slotHook is the emitter/carrier hook a slot_<slot>.go file registers. At
// base it returns unimplemented; when the slot lands it emits its construct.
type slotHook func() error

// slotHooks maps a slot id to its registered hook.
var slotHooks = map[string]slotHook{}

// registerSlot records a slot's emitter/carrier hook. It panics on a nil hook,
// an id outside the pre-wired slot list, or a duplicate, so a slot stays one
// file and the registry stays the single source of its identity.
func registerSlot(id string, hook slotHook) {
	if hook == nil {
		panic("c2: nil slot hook for " + id)
	}
	if _, ok := slotByID[id]; !ok {
		panic("c2: unknown slot " + id)
	}
	if _, dup := slotHooks[id]; dup {
		panic("c2: slot " + id + " registered twice")
	}
	slotHooks[id] = hook
}

// slotHookFor returns the registered hook for id, or ok == false.
func slotHookFor(id string) (slotHook, bool) {
	h, ok := slotHooks[id]
	return h, ok
}

// unimplementedSlot is the base hook result: the slot is pre-wired but its
// construct is not carried yet, so it refuses by name without blocking a
// construct it does not own.
func unimplementedSlot(id string) error {
	return fmt.Errorf("unimplemented: c2-%s", id)
}

// runtimeStub returns the pre-wired runtime header for the slot, embedded from
// runtime/slot_<id>.h. It panics when the header is missing: every slot lays
// down its runtime header beside its emitter, so a missing one is a build bug.
func runtimeStub(id string) []byte {
	data, err := runtimeHeaders.ReadFile("runtime/slot_" + id + ".h")
	if err != nil {
		panic("c2: runtime stub not embedded for slot " + id + ": " + err.Error())
	}
	return data
}
