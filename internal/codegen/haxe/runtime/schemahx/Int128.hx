// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

import haxe.Int64;

// Int128 is the storage of an int128, a uint128 and a 128-bit fixed(I, F):
// two 64-bit halves holding the value's bits, the low half the wire's first
// (serialize STANDARD.md, "uint128"). Haxe has no 128-bit integer on any
// target, so this is a mutable pair the generated code owns and a read fills
// in place. It is STORAGE ONLY: the codec (ranged int128 arithmetic, the
// serialize operations) is the card `haxe-int128` (docs/PORT-HAXE.md, THE
// CARDS), in a file of its own.
class Int128 {
	public var lo:Int64;
	public var hi:Int64;

	public function new(?hi:Int64, ?lo:Int64) {
		this.hi = hi == null ? Int64.make(0, 0) : hi;
		this.lo = lo == null ? Int64.make(0, 0) : lo;
	}

	public inline function set(hi:Int64, lo:Int64):Void {
		this.hi = hi;
		this.lo = lo;
	}

	public inline function equals(o:Int128):Bool {
		return hi == o.hi && lo == o.lo;
	}
}
