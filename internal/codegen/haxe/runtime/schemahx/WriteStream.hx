// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

import haxe.Int64;
import haxe.io.Bytes;
import haxe.io.FPHelper;

// WriteStream is the packet wire's writer (docs/PACKET-WIRE-ALGORITHM.md §1):
// a bit cursor over a haxe.io.Bytes whose length is a multiple of 8, bits
// packed least-significant first, every multi-byte quantity little-endian.
//
// THE SCRATCH IS 32 BITS, NOT 64. The algorithm page packs a 64-bit scratch
// and stores whole qwords; here the scratch is one Int, stored with
// Bytes.setInt32 (little-endian on every target) each time it fills. Because
// the wire is LSB-first and little-endian the two produce the same bytes
// (shape, §8), and a 32-bit Int is a register on every Haxe target where an
// Int64 is an object on most.
//
// A caller's misuse throws InvalidValue (writers are trusted); nothing here
// is a wire verdict.
class WriteStream {
	public var data(default, null):Bytes;

	var scratch:Int = 0;
	var scratchBits:Int = 0;
	var wordIndex:Int = 0;
	var written:Int = 0;

	// new takes the buffer the stream writes into; its length must be a
	// multiple of 8 (size it from the type's MaxBytes).
	public function new(data:Bytes) {
		if (data.length % 8 != 0)
			throw new InvalidValue("buffer length " + data.length + " is not a multiple of 8");
		this.data = data;
	}

	// alloc is a stream over a fresh zeroed buffer of at least `bytes` bytes.
	public static function alloc(bytes:Int):WriteStream {
		var n = (bytes + 7) & ~7;
		var b = Bytes.alloc(n == 0 ? 8 : n);
		b.fill(0, b.length, 0);
		return new WriteStream(b);
	}

	// bitsWritten is the logical bit count so far.
	public inline function bitsWritten():Int {
		return written;
	}

	// writeBits is PUT_BITS: the low `bits` bits of value, bits in [1, 32].
	public function writeBits(value:Int, bits:Int):Void {
		if (bits < 1 || bits > 32)
			throw new InvalidValue("bits " + bits + " is outside [1, 32]");
		if (bits < 32 && (value >>> bits) != 0)
			throw new InvalidValue("value " + value + " does not fit " + bits + " bits");
		if (written + bits > data.length * 8)
			throw new InvalidValue("write of " + bits + " bits past the " + data.length + "-byte buffer");
		scratch |= value << scratchBits;
		var total = scratchBits + bits;
		if (total >= 32) {
			data.setInt32(wordIndex * 4, scratch);
			wordIndex++;
			scratch = scratchBits == 0 ? 0 : (value >>> (32 - scratchBits));
			scratchBits = total - 32;
		} else {
			scratchBits = total;
		}
		written += bits;
	}

	// writeBits64 is PUT_VALUE: the low `bits` bits of value, bits in
	// [1, 64]; over 32 the low 32 bits go first, then the high bits - 32.
	public function writeBits64(value:Int64, bits:Int):Void {
		if (bits < 1 || bits > 64)
			throw new InvalidValue("bits " + bits + " is outside [1, 64]");
		if (bits <= 32) {
			if (value.high != 0)
				throw new InvalidValue("value does not fit " + bits + " bits");
			writeBits(value.low, bits);
			return;
		}
		writeBits(value.low, 32);
		writeBits(value.high, bits - 32);
	}

	// writeBool is one bit.
	public inline function writeBool(value:Bool):Void {
		writeBits(value ? 1 : 0, 1);
	}

	// writeAlign pads with zero bits to the next byte; nothing when aligned.
	public function writeAlign():Void {
		var rem = written & 7;
		if (rem != 0)
			writeBits(0, 8 - rem);
	}

	// writeInt is serialize_int: value - min in bitsRequired(min, max) bits,
	// in the uint32 domain; a degenerate range writes nothing.
	public function writeInt(value:Int, min:Int, max:Int):Void {
		if (value < min || value > max || min > max)
			throw new InvalidValue("int " + value + " is outside [" + min + ", " + max + "]");
		var bits = Wire.bitsRequired(min, max);
		if (bits == 0)
			return;
		writeBits((value - min) | 0, bits);
	}

	// writeInt64 is serialize_int64: value - min in bitsRequired64(min, max)
	// bits in the uint64 domain, low group first.
	public function writeInt64(value:Int64, min:Int64, max:Int64):Void {
		if (value < min || value > max || min > max)
			throw new InvalidValue("int64 " + Int64.toStr(value) + " is outside [" + Int64.toStr(min) + ", " + Int64.toStr(max) + "]");
		var bits = Wire.bitsRequired64(min, max);
		if (bits == 0)
			return;
		writeBits64(value - min, bits);
	}

	// writeFloat is serialize_float: the float32 bit pattern of a finite
	// value, 32 bits. The value must already be a float32 (a Float holding a
	// float32's exact value); FPHelper rounds anything else.
	public function writeFloat(value:Float):Void {
		if (!Math.isFinite(value))
			throw new InvalidValue("float " + value + " is not finite");
		writeFloatBits(FPHelper.floatToI32(value));
	}

	// writeFloatBits writes a float32 bit pattern as given (the vectors pin
	// patterns, -0 and subnormals included).
	public inline function writeFloatBits(bits:Int):Void {
		writeBits(bits, 32);
	}

	// writeDouble is serialize_double: the float64 bit pattern of a finite
	// value, low 32 bits first.
	public function writeDouble(value:Float):Void {
		if (!Math.isFinite(value))
			throw new InvalidValue("double " + value + " is not finite");
		writeDoubleBits(FPHelper.doubleToI64(value));
	}

	// writeDoubleBits writes a float64 bit pattern as given.
	public inline function writeDoubleBits(bits:Int64):Void {
		writeBits64(bits, 64);
	}

	// writeBytes is serialize_bytes: align, then `count` bytes of src from
	// `offset`. The count itself is the caller's (a ranged length before it).
	public function writeBytes(src:Bytes, offset:Int, count:Int):Void {
		writeAlign();
		for (i in 0...count)
			writeBits(src.get(offset + i), 8);
	}

	// flush stores the partial scratch word, so data holds every bit written
	// so far. It does not move the cursor: a later write still lands in the
	// same word, and a second flush stores it again. bytes() flushes.
	public function flush():Void {
		if (scratchBits != 0)
			data.setInt32(wordIndex * 4, scratch);
	}

	// bytesWritten is CEIL8(bits written); call flush first.
	public inline function bytesWritten():Int {
		return (written + 7) >>> 3;
	}

	// bytes is a copy of the packet: flush, then the used prefix.
	public function bytes():Bytes {
		flush();
		return data.sub(0, bytesWritten());
	}
}
