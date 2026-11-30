// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

import haxe.Int64;

// Wire holds the arithmetic both streams share. Every helper here is exact on
// every Haxe target the port names (docs/PORT-HAXE.md, INT AND INT64):
//
// - Int is 32 bits on eval, HashLink, C++, JVM and C#, but an Int sum on the
//   JavaScript target is a double that does NOT wrap, and on Python it is
//   unbounded. Every Int result that can leave 32 bits is therefore folded
//   back with `| 0` (a no-op where Int already wraps), and bit tests use
//   `>>>` and masks, which every target performs on 32 bits.
// - A shift count is always in [0, 31] for Int and [0, 63] for Int64: Haxe
//   leaves a larger count to the target (eval and JS take it mod 32).
// - uint32 and uint64 are stored as the same bits in Int and Int64; every
//   unsigned comparison goes through ult/ult64 below.
class Wire {
	// The Int whose bits are 0x80000000.
	public static inline var MIN_INT:Int = 1 << 31;

	// ult is the unsigned a < b of two 32-bit patterns.
	public static inline function ult(a:Int, b:Int):Bool {
		return (a ^ MIN_INT) < (b ^ MIN_INT);
	}

	// ult64 is the unsigned a < b of two 64-bit patterns.
	public static inline function ult64(a:Int64, b:Int64):Bool {
		return Int64.ucompare(a, b) < 0;
	}

	// bitLength is the number of significant bits of x read unsigned:
	// bitLength(0) = 0, bitLength(1) = 1, bitLength(-1) = 32.
	public static function bitLength(x:Int):Int {
		var n = 0;
		while (x != 0) {
			x = x >>> 1;
			n++;
		}
		return n;
	}

	// bitLength64 is bitLength over 64 bits.
	public static function bitLength64(x:Int64):Int {
		var hi = x.high;
		if (hi != 0)
			return 32 + bitLength(hi);
		return bitLength(x.low);
	}

	// bitsRequired is serialize's bits_required(min, max) in the uint32
	// domain: 0 for a degenerate range, else the bit length of max - min.
	public static inline function bitsRequired(min:Int, max:Int):Int {
		return min == max ? 0 : bitLength((max - min) | 0);
	}

	// bitsRequired64 is bits_required64(min, max) in the uint64 domain.
	public static inline function bitsRequired64(min:Int64, max:Int64):Int {
		return min == max ? 0 : bitLength64(max - min);
	}

	// mask is the low `bits` bits set, bits in [0, 32].
	public static inline function mask(bits:Int):Int {
		return bits >= 32 ? -1 : (1 << bits) - 1;
	}
}
