package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t04-table-strings-bytes: the variable-table wire's inline string(N) and
// bytes(N) payloads (docs/SPEC-TABLES.md §3). The runtime surface — a ranged
// length then the bytes; a string's interior 0x00 and ill-formed UTF-8 over the
// used bytes refuse, a bytes payload carries neither check, and a length over
// the bound refuses before the payload — lives in
// runtime/slot_t04-table-strings-bytes.zig. The table emitter that calls this
// hook lands with the table surface; until then the construct is carried and
// this hook refuses nothing by name.

func emitTableStringsBytes(u *ir.Unit) error {
	_ = u
	return nil
}
