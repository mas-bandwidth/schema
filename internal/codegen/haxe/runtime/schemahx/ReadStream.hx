// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

import haxe.Int64;
import haxe.io.Bytes;
import haxe.io.FPHelper;

// ReadStream is the packet wire's reader (docs/PACKET-WIRE-ALGORITHM.md §1,
// §3). Reads face untrusted bytes: every primitive validates in every build,
// and none throws on any input.
//
// THE LATCH. The first refusal sets `reason` and poisons the stream: every
// later primitive refuses at once, consumes no bits, and returns 0 (or
// false, or 0.0). A primitive's return value is meaningful only while
// `ok()`: generated code tests the latch after each read and assigns its
// destination only on success, so a refused read leaves the destination
// unwritten (serialize STANDARD.md, "What a runner checks").
//
// NO SLACK IS REQUIRED. The algorithm page loads an unconditional 64-bit
// window and asks the caller for 8 bytes of slack; a haxe.io.Bytes is bounds
// checked on most targets, so this reader assembles its window byte by byte
// and never touches a byte at or past numBytes (shape, §8).
class ReadStream {
	public var data(default, null):Bytes;
	public var numBytes(default, null):Int;
	public var reason(default, null):Reason = Reason.None;

	var read:Int = 0;

	// new reads the first numBytes bytes of data (all of it by default).
	public function new(data:Bytes, numBytes:Int = -1) {
		this.data = data;
		this.numBytes = numBytes < 0 ? data.length : numBytes;
		if (this.numBytes > data.length)
			this.numBytes = data.length;
	}

	public inline function ok():Bool {
		return reason == Reason.None;
	}

	// bitsRead is the logical bit count consumed so far.
	public inline function bitsRead():Int {
		return read;
	}

	// bitsRemaining is what the stream holds past the cursor.
	public inline function bitsRemaining():Int {
		return numBytes * 8 - read;
	}

	// refuse latches a reason; the first one stands. It is public so a
	// codec built on these primitives (a card's file) refuses through the
	// same latch, and so a caller's own refusal is Reason.Rejected.
	public function refuse(why:Reason):Void {
		if (reason == Reason.None)
			reason = why;
	}

	inline function byteAt(i:Int):Int {
		return i < numBytes ? data.get(i) : 0;
	}

	// readBits is GET_BITS: `bits` in [1, 32], refused past the end. The
	// result is masked to `bits` bits (as a pattern: 32 bits may be negative).
	public function readBits(bits:Int):Int {
		if (reason != Reason.None)
			return 0;
		if (bits < 1 || bits > 32 || bits > bitsRemaining()) {
			refuse(Reason.PastEnd);
			return 0;
		}
		var b = read >>> 3;
		var shift = read & 7;
		var v = byteAt(b) | (byteAt(b + 1) << 8) | (byteAt(b + 2) << 16) | (byteAt(b + 3) << 24);
		if (shift != 0)
			v = (v >>> shift) | (byteAt(b + 4) << (32 - shift));
		read += bits;
		return bits == 32 ? v : v & ((1 << bits) - 1);
	}

	// readBits64 is GET_VALUE: `bits` in [1, 64], low 32 first.
	public function readBits64(bits:Int):Int64 {
		if (bits <= 32)
			return Int64.make(0, readBits(bits));
		if (bits > 64) {
			refuse(Reason.PastEnd);
			return Int64.make(0, 0);
		}
		// the whole value must be present: a stream that ends mid-group
		// refuses before the low group is consumed
		if (reason == Reason.None && bits > bitsRemaining()) {
			refuse(Reason.PastEnd);
			return Int64.make(0, 0);
		}
		var lo = readBits(32);
		var hi = readBits(bits - 32);
		return reason == Reason.None ? Int64.make(hi, lo) : Int64.make(0, 0);
	}

	public inline function readBool():Bool {
		return readBits(1) == 1;
	}

	// readAlign is ALIGN_READ: the padding to the next byte must be zero.
	public function readAlign():Void {
		if (reason != Reason.None)
			return;
		var rem = read & 7;
		if (rem == 0)
			return;
		var pad = readBits(8 - rem);
		if (reason == Reason.None && pad != 0)
			refuse(Reason.NonzeroPadding);
	}

	// readInt is serialize_int over [min, max] in the uint32 domain: an
	// offset above max - min refuses as value_out_of_range, never clamps.
	// A degenerate range reads nothing and answers min (after the latch).
	public function readInt(min:Int, max:Int):Int {
		if (reason != Reason.None)
			return 0;
		var bits = Wire.bitsRequired(min, max);
		if (bits == 0)
			return min;
		var offset = readBits(bits);
		if (reason != Reason.None)
			return 0;
		if (Wire.ult((max - min) | 0, offset)) {
			refuse(Reason.ValueOutOfRange);
			return 0;
		}
		return (min + offset) | 0;
	}

	// readInt64 is serialize_int64 over [min, max] in the uint64 domain.
	public function readInt64(min:Int64, max:Int64):Int64 {
		if (reason != Reason.None)
			return Int64.make(0, 0);
		var bits = Wire.bitsRequired64(min, max);
		if (bits == 0)
			return min;
		var offset = readBits64(bits);
		if (reason != Reason.None)
			return Int64.make(0, 0);
		if (Wire.ult64(max - min, offset)) {
			refuse(Reason.ValueOutOfRange);
			return Int64.make(0, 0);
		}
		return min + offset;
	}

	// readFloatBits is serialize_float as its bit pattern: 32 bits, a NaN or
	// an infinity (exponent all ones) refused as non_finite_float.
	public function readFloatBits():Int {
		var bits = readBits(32);
		if (reason != Reason.None)
			return 0;
		if (((bits >>> 23) & 0xFF) == 0xFF) {
			refuse(Reason.NonFiniteFloat);
			return 0;
		}
		return bits;
	}

	// readFloat is the float32 value of readFloatBits.
	public function readFloat():Float {
		var bits = readFloatBits();
		return reason == Reason.None ? FPHelper.i32ToFloat(bits) : 0.0;
	}

	// readDoubleBits is serialize_double as its bit pattern: 64 bits, low
	// first, a NaN or an infinity refused as non_finite_float. The test is
	// on the high word's exponent alone, so a finite double whose halves look
	// like float32 NaNs keeps its bits.
	public function readDoubleBits():Int64 {
		var bits = readBits64(64);
		if (reason != Reason.None)
			return Int64.make(0, 0);
		if (((bits.high >>> 20) & 0x7FF) == 0x7FF) {
			refuse(Reason.NonFiniteFloat);
			return Int64.make(0, 0);
		}
		return bits;
	}

	// readDouble is the float64 value of readDoubleBits.
	public function readDouble():Float {
		var bits = readDoubleBits();
		return reason == Reason.None ? FPHelper.i64ToDouble(bits.low, bits.high) : 0.0;
	}

	// readBytes is serialize_bytes: align, then `count` bytes into dst at
	// `offset`. Refused (nothing copied) when fewer than count bytes remain.
	public function readBytes(dst:Bytes, offset:Int, count:Int):Void {
		readAlign();
		if (reason != Reason.None)
			return;
		if (count < 0 || count * 8 > bitsRemaining()) {
			refuse(Reason.PastEnd);
			return;
		}
		dst.blit(offset, data, read >>> 3, count);
		read += count * 8;
	}

	// end is END, once after the top-level object: a whole byte left over
	// refuses as trailing_data, a set bit in the final byte's padding as
	// nonzero_padding. It does not move the logical count bitsRead() reports.
	public function end():Bool {
		if (reason != Reason.None)
			return false;
		var remaining = bitsRemaining();
		if (remaining >= 8) {
			refuse(Reason.TrailingData);
			return false;
		}
		if (remaining == 0)
			return true;
		var b = byteAt(read >>> 3);
		if ((b >>> (read & 7)) != 0) {
			refuse(Reason.NonzeroPadding);
			return false;
		}
		return true;
	}
}
