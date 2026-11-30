// The Haxe leg's serialize-vector runner (docs/PORT-HAXE.md, THE VECTOR
// HARNESS). One record of a serialize conformance file, parsed as serialize
// STANDARD.md "The vector format" states it.
package vectors;

import haxe.Int64;
import haxe.io.Bytes;
import schemahx.ReadStream;
import schemahx.WriteStream;

class Vector {
	public var file:String;
	public var operation:String = "";
	public var name:String = "";
	// params in declared order; `step` repeats under a sequence
	public var params:Array<{key:String, value:String}> = [];
	public var bytes:Bytes = Bytes.alloc(0);
	// "value", "bits" or "refused"
	public var expectKind:String = "";
	// the text after `value = `, `bits = ` or the refusal reason
	public var expect:String = "";
	public var consumed:Int = -1;
	public var writerCanonical:Bool = false;
	public var writerInput:Null<String> = null;
	public var measureAtLeast:Int = -1;

	// the slack every stream is presented with past its bytes, a non-zero
	// pattern: a reader that looked past numBytes would read it
	public static inline var SLACK:Int = 8;
	public static inline var SLACK_BYTE:Int = 0xA5;

	var preceding:Array<{value:Int, bits:Int}> = [];

	public function new(file:String) {
		this.file = file;
	}

	public function refused():Bool {
		return expectKind == "refused";
	}

	public function param(key:String):Null<String> {
		for (p in params)
			if (p.key == key)
				return p.value;
		return null;
	}

	public function paramInt(key:String):Int {
		var s = param(key);
		if (s == null)
			throw 'vector $name has no param $key';
		return Int64.toInt(parseInt64(s));
	}

	public function paramInt64(key:String):Int64 {
		var s = param(key);
		if (s == null)
			throw 'vector $name has no param $key';
		return parseInt64(s);
	}

	// reader is a stream over the vector's bytes with SLACK bytes of
	// SLACK_BYTE after them, numBytes the vector's own length.
	public function reader():ReadStream {
		var b = Bytes.alloc(bytes.length + SLACK);
		b.fill(0, b.length, SLACK_BYTE);
		b.blit(0, bytes, 0, bytes.length);
		return new ReadStream(b, bytes.length);
	}

	// readPreceding consumes `param preceding_bits` bits, remembering them
	// so writePreceding can put the same bits back.
	public function readPreceding(r:ReadStream):Void {
		preceding = [];
		var n = param("preceding_bits") == null ? 0 : paramInt("preceding_bits");
		while (n > 0) {
			var take = n > 32 ? 32 : n;
			preceding.push({value: r.readBits(take), bits: take});
			n -= take;
		}
	}

	public function writePreceding(w:WriteStream):Void {
		for (p in preceding)
			w.writeBits(p.value, p.bits);
	}

	// writer is a stream large enough for the vector's bytes.
	public function writer():WriteStream {
		return WriteStream.alloc(bytes.length + 16);
	}

	// parseInt64 reads a signed decimal or a 0x hex number of at most 64
	// bits (the hex is the bit pattern: 0xFFFFFFFFFFFFFFFF is -1).
	public static function parseInt64(s:String):Int64 {
		s = StringTools.trim(s);
		var neg = false;
		if (StringTools.startsWith(s, "-")) {
			neg = true;
			s = s.substr(1);
		}
		var v = Int64.make(0, 0);
		if (StringTools.startsWith(s, "0x") || StringTools.startsWith(s, "0X")) {
			var digits = s.substr(2);
			if (digits.length > 16)
				throw 'number $s is wider than 64 bits';
			for (i in 0...digits.length)
				v = (v << 4) | Int64.ofInt(hexDigit(digits.charCodeAt(i)));
		} else {
			for (i in 0...s.length) {
				var c = s.charCodeAt(i) - "0".code;
				if (c < 0 || c > 9)
					throw 'number $s is not decimal';
				v = v * Int64.ofInt(10) + Int64.ofInt(c);
			}
		}
		return neg ? -v : v;
	}

	public static function hexDigit(c:Int):Int {
		if (c >= "0".code && c <= "9".code)
			return c - "0".code;
		if (c >= "a".code && c <= "f".code)
			return c - "a".code + 10;
		if (c >= "A".code && c <= "F".code)
			return c - "A".code + 10;
		throw 'bad hex digit ${String.fromCharCode(c)}';
	}

	// parseHex reads hex byte pairs, spaces between them allowed.
	public static function parseHex(s:String):Bytes {
		var digits = StringTools.replace(StringTools.trim(s), " ", "");
		if (digits.length % 2 != 0)
			throw 'odd hex $s';
		var b = Bytes.alloc(digits.length >> 1);
		for (i in 0...b.length)
			b.set(i, hexDigit(digits.charCodeAt(2 * i)) * 16 + hexDigit(digits.charCodeAt(2 * i + 1)));
		return b;
	}

	// parse reads every record of one file.
	public static function parse(file:String, text:String):Array<Vector> {
		var out:Array<Vector> = [];
		var cur:Vector = null;
		for (raw in text.split("\n")) {
			var line = StringTools.rtrim(raw);
			if (StringTools.startsWith(line, "#"))
				continue;
			if (line == "") {
				if (cur != null)
					out.push(cur);
				cur = null;
				continue;
			}
			if (cur == null)
				cur = new Vector(file);
			var sp = line.indexOf(" ");
			var key = sp < 0 ? line : line.substr(0, sp);
			var rest = sp < 0 ? "" : line.substr(sp + 1);
			switch (key) {
				case "operation":
					cur.operation = rest;
				case "name":
					cur.name = rest;
				case "param":
					var eq = rest.indexOf("=");
					cur.params.push({key: StringTools.trim(rest.substr(0, eq)), value: StringTools.trim(rest.substr(eq + 1))});
				case "bytes":
					cur.bytes = parseHex(rest);
				case "expect":
					if (StringTools.startsWith(rest, "refused")) {
						cur.expectKind = "refused";
						cur.expect = StringTools.trim(rest.substr("refused".length));
					} else {
						var eq = rest.indexOf("=");
						cur.expectKind = StringTools.trim(rest.substr(0, eq));
						cur.expect = StringTools.trim(rest.substr(eq + 1));
					}
				case "consumed":
					cur.consumed = Std.parseInt(rest);
				case "writer":
					cur.writerCanonical = rest == "canonical";
				case "writer_input":
					cur.writerInput = rest;
				case "measure_at_least":
					cur.measureAtLeast = Std.parseInt(rest);
				default:
					throw '$file: unknown key $key';
			}
		}
		if (cur != null)
			out.push(cur);
		return out;
	}
}
