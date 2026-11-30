// The Haxe leg's runtime (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
package schemahx;

import haxe.Int64;
import haxe.io.Bytes;
import haxe.io.FPHelper;

// Form1Reader reads the variable form (docs/SPEC-TABLES.md §3) under a
// stack of limits: every read is checked against the innermost frame's end,
// and one past it is `wire_damaged`. The first refusal latches (report's
// refused) and every later read answers 0 and moves nothing: a refusal is
// terminal.
//
// REFERENCES are checked for FIRST-USE ORDER as they are met (§3): the k-th
// distinct reference the scan meets must be k, so an entry out of its place
// refuses at the reference that skipped it, and Form1.load refuses an entry
// no reference named.
class Form1Reader {
	public var data(default, null):Bytes;
	public var pos:Int;
	public var limit:Int;
	public var ids(default, null):Array<Int64>;
	public var report(default, null):LoadReport;

	// state is one load's scratch: a slot keeps what it resolves after the
	// root body there under its own id (t06's node table and fixups).
	public var state(default, null):Map<String, Dynamic> = new Map<String, Dynamic>();

	var seen:Int = 0;

	public function new(data:Bytes, pos:Int, limit:Int, ids:Array<Int64>, report:LoadReport) {
		this.data = data;
		this.pos = pos;
		this.limit = limit;
		this.ids = ids;
		this.report = report;
	}

	public inline function ok():Bool {
		return report.refused == null;
	}

	// refuse latches the first refusal.
	public function refuse(reason:String, field:Null<String>, detail:String):Void {
		if (report.refused == null)
			report.refused = new Refused(reason, field, detail);
	}

	public function damaged(detail:String):Void {
		refuse("wire_damaged", null, detail);
	}

	// seenAll reports whether every id-table entry has been referenced.
	public inline function seenAll():Bool {
		return seen == ids.length;
	}

	inline function need(n:Int):Bool {
		if (!ok())
			return false;
		if (n < 0 || n > limit - pos) {
			damaged("a read of " + n + " bytes at " + pos + " passes the frame's end at " + limit);
			return false;
		}
		return true;
	}

	public function u8():Int {
		if (!need(1))
			return 0;
		return data.get(pos++);
	}

	public function u16():Int {
		if (!need(2))
			return 0;
		var v = data.get(pos) | (data.get(pos + 1) << 8);
		pos += 2;
		return v;
	}

	public function u32():Int {
		if (!need(4))
			return 0;
		var v = data.getInt32(pos);
		pos += 4;
		return v;
	}

	public function u64():Int64 {
		if (!need(8))
			return Int64.make(0, 0);
		var lo = data.getInt32(pos);
		var hi = data.getInt32(pos + 4);
		pos += 8;
		return Int64.make(hi, lo);
	}

	// f32bits/f64bits read a float's pattern and refuse a NaN or an
	// infinity, `non_finite_float`, on the raw bits (§3).
	public function f32bits(field:String):Int {
		var b = u32();
		if (ok() && ((b >>> 23) & 0xFF) == 0xFF) {
			refuse("non_finite_float", field, "a float32 NaN or infinity");
			return 0;
		}
		return b;
	}

	public function f64bits(field:String):Int64 {
		var b = u64();
		if (ok() && ((b.high >>> 20) & 0x7FF) == 0x7FF) {
			refuse("non_finite_float", field, "a float64 NaN or infinity");
			return Int64.make(0, 0);
		}
		return b;
	}

	public function f32(field:String):Float {
		var b = f32bits(field);
		return ok() ? FPHelper.i32ToFloat(b) : 0.0;
	}

	public function f64(field:String):Float {
		var b = f64bits(field);
		return ok() ? FPHelper.i64ToDouble(b.low, b.high) : 0.0;
	}

	// leb reads a canonical unsigned LEB128 of at most 64 bits: a
	// non-minimal spelling, an eleventh byte, or a tenth byte with a bit
	// above the 64th is `wire_damaged` (§3).
	public function leb():Int64 {
		var v = Int64.make(0, 0);
		var shift = 0;
		var n = 0;
		while (true) {
			var b = u8();
			if (!ok())
				return Int64.make(0, 0);
			n++;
			if (n == 10 && (b & 0xFE) != 0) {
				damaged("a LEB128 wider than 64 bits");
				return Int64.make(0, 0);
			}
			v = v | (Int64.ofInt(b & 0x7F) << shift);
			if ((b & 0x80) == 0) {
				if (b == 0 && n > 1) {
					damaged("a non-minimal LEB128");
					return Int64.make(0, 0);
				}
				return v;
			}
			shift += 7;
			if (n == 10) {
				damaged("a LEB128 longer than ten bytes");
				return Int64.make(0, 0);
			}
		}
	}

	// lebInt is leb for a length, count or index, which a buffer bounds:
	// one past Int is damage.
	public function lebInt():Int {
		var v = leb();
		if (!ok())
			return 0;
		if (v.high != 0 || v.low < 0) {
			damaged("a length or count past the buffer");
			return 0;
		}
		return v.low;
	}

	// ref reads a reference and answers the id it names, or null for the
	// zero reference. A reference past the table, or one out of first-use
	// order, is damage.
	public function ref():Null<Int64> {
		var r = lebInt();
		if (!ok() || r == 0)
			return null;
		if (r > ids.length) {
			damaged("reference " + r + " past the id table's " + ids.length + " entries");
			return null;
		}
		if (r > seen) {
			if (r != seen + 1) {
				damaged("reference " + r + " out of first-use order (next new is " + (seen + 1) + ")");
				return null;
			}
			seen = r;
		}
		return ids[r - 1];
	}

	// bytes copies n bytes.
	public function bytes(n:Int):Bytes {
		if (!need(n))
			return Bytes.alloc(0);
		var b = data.sub(pos, n);
		pos += n;
		return b;
	}

	// frame reads an L and answers the end of its payload, or -1 on damage.
	// The caller reads the payload, then calls close(end, saved).
	public function frame():Int {
		var n = lebInt();
		if (!need(n))
			return -1;
		return pos + n;
	}

	// enter narrows the limit to end and answers the previous limit.
	public inline function enter(end:Int):Int {
		var saved = limit;
		limit = end;
		return saved;
	}

	// leave requires the payload to have been read to its end exactly, then
	// restores the limit.
	public function leave(end:Int, saved:Int):Void {
		if (ok() && pos != end)
			damaged("a payload's L does not match what it holds");
		limit = saved;
	}

	// skip steps over one payload of `kind`, scanning it for references so
	// first-use order counts a skipped field's ids too (§3): the skip of a
	// field this build cannot name. A kind the wire does not define, the
	// held 31, the retired 33 and the reserved 34 are damage.
	public function skip(kind:Int):Void {
		if (!ok())
			return;
		var w = Kinds.width(kind);
		if (w > 0) {
			bytes(w);
			return;
		}
		switch (kind) {
			case 12:
				var end = frame();
				if (end >= 0)
					pos = end;
			case 13:
				var end = frame();
				if (end < 0)
					return;
				var saved = enter(end);
				skipBody();
				leave(end, saved);
			case 14:
				var end = frame();
				if (end < 0)
					return;
				var saved = enter(end);
				var elem = u8();
				var n = lebInt();
				for (_ in 0...n) {
					if (!ok())
						break;
					skip(elem);
				}
				leave(end, saved);
			case 15:
				var arm = ref();
				if (arm == null || !ok())
					return;
				var k = u8();
				var end = frame();
				if (end < 0)
					return;
				var saved = enter(end);
				if (k == 32) {
					// a no-payload arm's L is 0, checked by leave
				} else {
					skip(k);
				}
				leave(end, saved);
			case 16:
				var end = frame();
				if (end < 0)
					return;
				var saved = enter(end);
				var elem = u8();
				var n = lebInt();
				for (_ in 0...n) {
					if (!ok())
						break;
					ref();
					var e = frame();
					if (e < 0)
						break;
					var s = enter(e);
					skip(elem);
					leave(e, s);
				}
				leave(end, saved);
			case 17:
				lebInt();
			case 30:
				ref();
			case 32:
				var n = lebInt();
				if (ok() && n != 0)
					damaged("a kind-32 payload whose L is not 0");
			default:
				damaged("kind " + kind + " is not a kind of this wire");
		}
	}

	// skipBody steps over a table body: fields to the zero reference.
	public function skipBody():Void {
		while (ok()) {
			var id = ref();
			if (id == null)
				return;
			skip(u8());
		}
	}
}
