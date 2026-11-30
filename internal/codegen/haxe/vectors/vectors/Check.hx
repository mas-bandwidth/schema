// The Haxe leg's serialize-vector runner (docs/PORT-HAXE.md, THE VECTOR
// HARNESS): the checks every operation's runner shares, the list serialize
// STANDARD.md "What a runner checks" states.
package vectors;

import haxe.io.Bytes;
import schemahx.ReadStream;
import schemahx.WriteStream;

class Check {
	// read finishes a read the op performed on r: for a refused vector, the
	// stated reason and a terminal stream; for an accepted one, the value
	// (`same` compares it), the bits consumed and, under `writer canonical`,
	// the bytes `write` emits.
	public static function read(v:Vector, r:ReadStream, same:Void->Null<String>, write:WriteStream->Void):Null<String> {
		if (v.refused()) {
			if (r.ok())
				return 'accepted, want refused ${v.expect}';
			if (r.reason.name() != v.expect)
				return 'refused ${r.reason.name()}, want ${v.expect}';
			return terminal(r);
		}
		if (!r.ok())
			return 'refused ${r.reason.name()}, want ${v.expectKind} = ${v.expect}';
		var bad = same();
		if (bad != null)
			return bad;
		if (v.consumed >= 0 && r.bitsRead() != v.consumed)
			return 'consumed ${r.bitsRead()} bits, want ${v.consumed}';
		if (v.writerCanonical)
			return canonical(v, write);
		return null;
	}

	// terminal requires a refused stream to stay refused: a further read
	// fails, consumes nothing and answers nothing.
	public static function terminal(r:ReadStream):Null<String> {
		var before = r.bitsRead();
		var reason = r.reason;
		var got = r.readBits(1);
		if (r.ok() || r.bitsRead() != before || got != 0 || r.reason != reason)
			return 'the refused stream is not terminal: a further read consumed ${r.bitsRead() - before} bits';
		return null;
	}

	// canonical requires the writer's bytes to be the vector's.
	public static function canonical(v:Vector, write:WriteStream->Void):Null<String> {
		var w = v.writer();
		v.writePreceding(w);
		write(w);
		var got = w.bytes();
		if (got.compare(v.bytes) != 0)
			return 'wrote ${got.toHex()}, want the canonical ${v.bytes.toHex()}';
		return null;
	}

	public static function equalHex(got:Bytes, want:Bytes):Null<String> {
		return got.compare(want) == 0 ? null : 'decoded ${got.toHex()}, want ${want.toHex()}';
	}
}
