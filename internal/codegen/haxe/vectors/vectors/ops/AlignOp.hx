// serialize `align`: STANDARD.md "align". The vector's preceding bits are
// read first and written back first.
package vectors.ops;

import vectors.Check;
import vectors.Vector;

class AlignOp implements vectors.VectorOp {
	public function new() {}

	public function run(v:Vector):Null<String> {
		var r = v.reader();
		v.readPreceding(r);
		r.readAlign();
		return Check.read(v, r, () -> v.expect == "0" ? null : 'align has no value, the vector expects ${v.expect}', w -> w.writeAlign());
	}
}
