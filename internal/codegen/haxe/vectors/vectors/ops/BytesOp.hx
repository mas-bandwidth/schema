// serialize `bytes`: STANDARD.md "bytes" — the preceding bits, the align,
// then `count` bytes.
package vectors.ops;

import haxe.io.Bytes;
import vectors.Check;
import vectors.Vector;

class BytesOp implements vectors.VectorOp {
	public function new() {}

	public function run(v:Vector):Null<String> {
		var count = v.paramInt("count");
		var r = v.reader();
		v.readPreceding(r);
		var got = Bytes.alloc(count);
		r.readBytes(got, 0, count);
		return Check.read(v, r, () -> Check.equalHex(got, Vector.parseHex(v.expect)), w -> w.writeBytes(got, 0, count));
	}
}
