//go:build schema_leg_lua2

// The t07-table-fixed-counted-arrays slot's compiler carry gate. Pre-wired and empty at base; a later
// slot that lifts a compiler carry gate adds a registerCarried("lua2", ...)
// call here without touching shared files. This file's init runs after
// carries_lua2.go's registerCarries in file-name order.
package compiler
