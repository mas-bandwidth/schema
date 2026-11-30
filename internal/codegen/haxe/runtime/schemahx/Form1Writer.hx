// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

import haxe.Int64;
import haxe.io.Bytes;
import haxe.io.BytesBuffer;
import haxe.io.FPHelper;

// Form1Writer writes the variable form's bytes (docs/SPEC-TABLES.md §3):
// little-endian, byte-oriented, nothing aligned or padded. A writer and every
// child() of it share one IdTable, so ids are interned in the order the
// bytes are written, which is first-use order as long as a child is framed
// into its parent before the parent writes on (framed()).
//
// A field is `field(id, kind)` then its payload; an L-framed payload is
// written into a child() and placed with framed(child). Every multi-byte
// number is little-endian; every length, count and reference is canonical
// unsigned LEB128.
class Form1Writer {
	public var ids(default, null):IdTable;

	// state is one save's scratch, shared by every child: a slot keeps what
	// it defers past the root body there under its own id (t06's node table).
	public var state(default, null):Map<String, Dynamic>;

	var buf:BytesBuffer;
	var done:Null<Bytes> = null;

	public function new(?ids:IdTable, ?state:Map<String, Dynamic>) {
		this.ids = ids == null ? new IdTable() : ids;
		this.state = state == null ? new Map<String, Dynamic>() : state;
		buf = new BytesBuffer();
	}

	// child is a writer for an L-framed payload, sharing the id table and
	// the state.
	public function child():Form1Writer {
		return new Form1Writer(ids, state);
	}

	// fail is a save's refusal: the value cannot be written (a writer
	// contract broken, or a slot that has not landed). Saves are trusted
	// paths, so it throws.
	public function fail(why:String):Void {
		throw new InvalidValue(why);
	}

	public inline function length():Int {
		return buf.length;
	}

	public function u8(v:Int):Void {
		buf.addByte(v & 0xFF);
	}

	public function u16(v:Int):Void {
		u8(v);
		u8(v >>> 8);
	}

	public function u32(v:Int):Void {
		buf.addInt32(v); // BytesBuffer writes little-endian on every target
	}

	public function u64(v:Int64):Void {
		u32(v.low);
		u32(v.high);
	}

	public function f32bits(bits:Int):Void {
		u32(bits);
	}

	public function f64bits(bits:Int64):Void {
		u64(bits);
	}

	public function f32(v:Float):Void {
		if (!Math.isFinite(v))
			fail("float32 " + v + " is not finite");
		u32(FPHelper.floatToI32(v));
	}

	public function f64(v:Float):Void {
		if (!Math.isFinite(v))
			fail("float64 " + v + " is not finite");
		u64(FPHelper.doubleToI64(v));
	}

	// leb writes v (read unsigned) as canonical LEB128.
	public function leb(v:Int64):Void {
		while (true) {
			var low = v.low & 0x7F;
			v = v >>> 7;
			if (v == Int64.make(0, 0)) {
				u8(low);
				return;
			}
			u8(low | 0x80);
		}
	}

	public inline function lebInt(v:Int):Void {
		if (v < 0)
			fail("a length or count " + v + " is negative");
		leb(Int64.ofInt(v));
	}

	public function bytes(b:Bytes, pos:Int, len:Int):Void {
		buf.addBytes(b, pos, len);
	}

	// ref writes the reference of id, interning it on first use; ref0 is
	// the zero reference (the terminator, None, the empty arm).
	public function ref(id:Int64):Void {
		lebInt(ids.intern(id));
	}

	public inline function ref0():Void {
		u8(0);
	}

	// field writes a field's header: the id's reference, then the kind.
	public function field(id:Int64, kind:Int):Void {
		ref(id);
		u8(kind);
	}

	// framed writes child's bytes as an L-framed payload: L, then the bytes.
	public function framed(child:Form1Writer):Void {
		var b = child.getBytes();
		lebInt(b.length);
		bytes(b, 0, b.length);
	}

	// getBytes is what was written; the writer is finished after it.
	public function getBytes():Bytes {
		if (done == null)
			done = buf.getBytes();
		return done;
	}
}
