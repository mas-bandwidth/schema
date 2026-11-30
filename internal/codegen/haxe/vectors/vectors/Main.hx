// The Haxe leg's serialize-vector runner (docs/PORT-HAXE.md, THE VECTOR
// HARNESS).
//
//   haxe -cp <runtime> -cp <vectors> --macro "include('vectors.ops')" \
//        --run vectors.Main <corpus dir>
//
// It reads every *.txt of the corpus (the serialize conformance vectors the
// leg vendors), hands each record to its operation's runner, and prints one
// line per vector and a summary, on stdout only:
//
//   pass <name>
//   FAIL <name>: <why>
//   pending <operation> <vectors> (no vectors.ops.<Camel>Op yet)
//   summary pass=<n> fail=<n> pending=<n>
//
// A PENDING operation is one the standard defines and this port has not yet
// carried: it is counted and named, never credited, and never a failure. An
// operation the standard does NOT define fails (serialize STANDARD.md: "a
// runner that meets an operation it has no code for fails"; the
// unknown-operation control), so a typo in a corpus or a card cannot hide.
// The exit status is 1 when anything failed.
package vectors;

class Main {
	// Every operation serialize STANDARD.md defines (format 2.1). A name off
	// this list is unknown and fails.
	public static final KNOWN = [
		"bits", "bool", "uint128", "align", "int", "int64", "int128", "fixed", "int_relative", "float", "double",
		"compressed_float", "bytes", "string", "wstring", "end", "sequence",
	];

	public static function className(op:String):String {
		var out = new StringBuf();
		for (part in op.split("_"))
			if (part.length > 0)
				out.add(part.charAt(0).toUpperCase() + part.substr(1));
		return "vectors.ops." + out.toString() + "Op";
	}

	static function main() {
		var args = Sys.args();
		if (args.length != 1) {
			Sys.stderr().writeString("usage: vectors.Main <corpus dir>\n");
			Sys.exit(2);
		}
		var dir = args[0];
		var files = sys.FileSystem.readDirectory(dir).filter(f -> StringTools.endsWith(f, ".txt"));
		files.sort(Reflect.compare);
		var pass = 0, fail = 0, pending = 0;
		var pendingOps = new Map<String, Int>();
		var runners = new Map<String, VectorOp>();
		for (f in files) {
			for (v in Vector.parse(f, sys.io.File.getContent(dir + "/" + f))) {
				if (KNOWN.indexOf(v.operation) < 0) {
					fail++;
					Sys.println('FAIL ${v.name}: unknown operation "${v.operation}" in $f');
					continue;
				}
				var runner = runners.get(v.operation);
				if (runner == null) {
					var cls = Type.resolveClass(className(v.operation));
					if (cls != null) {
						runner = Type.createInstance(cls, []);
						runners.set(v.operation, runner);
					}
				}
				if (runner == null) {
					pending++;
					pendingOps.set(v.operation, (pendingOps.exists(v.operation) ? pendingOps.get(v.operation) : 0) + 1);
					continue;
				}
				var why:Null<String>;
				try {
					why = runner.run(v);
				} catch (e:haxe.Exception) {
					why = "threw " + e.message;
				}
				if (why == null) {
					pass++;
					Sys.println('pass ${v.name}');
				} else {
					fail++;
					Sys.println('FAIL ${v.name}: $why');
				}
			}
		}
		var ops = [for (k in pendingOps.keys()) k];
		ops.sort(Reflect.compare);
		for (op in ops)
			Sys.println('pending $op ${pendingOps.get(op)} (no ${className(op)} yet)');
		Sys.println('summary pass=$pass fail=$fail pending=$pending');
		Sys.exit(fail == 0 ? 0 : 1);
	}
}
