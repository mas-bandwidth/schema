// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

import haxe.Int64;

// IdTable is a form-1 file's id table while it is written (docs/SPEC-TABLES.md
// §3): every id the file uses, once each, in FIRST-USE order, and the
// reference (1-based) a body names each by.
class IdTable {
	public var entries(default, null):Array<Int64> = [];

	var refs = new Map<String, Int>();

	public function new() {}

	static inline function key(id:Int64):String {
		return id.high + ":" + id.low;
	}

	// intern is the reference of id, appending it on its first use.
	public function intern(id:Int64):Int {
		var k = key(id);
		var r = refs.get(k);
		if (r != null)
			return r;
		entries.push(id);
		refs.set(k, entries.length);
		return entries.length;
	}
}
