# Native trial driver

Build the native jar with build.sh. Run `trial-driver /absolute/path/to/java build/schema.jar` here. Send one bounded UTF-8 JSON line on stdin and close stdin. The version-1 envelope contains slot, op, params and input. A successful handler writes one JSON line with ok and value, or ok set to false and a reason. A process failure or missing record fails the operation. The coordinator compares the response outside the process.

The driver maps each public slot ID to its JVM main class in the trial package. Each bare handler throws an unimplemented-slot exception. For a generated artifact, pass its classpath in place of the foundation jar. Except for the typed ranged-integer bridge below, the class reads the original request on stdin. The card implements its own slot handler and generator. Use the slot brief for the precise value shape and refusal classes.

## Native call surface for the ranged-integer trial

Implement the generator for a packet with one ranged signed integer field. Read the declaration, field type and inclusive bounds from the checked IR. Emit a Kotlin or Scala object in the schema package with the same name as the packet declaration. Keep the public bit reader and writer in the language runtime package.

| Language | Decode method on the emitted object | Encode method on the emitted object |
| --- | --- | --- |
| Kotlin | `fun read(reader: BitReader): Long` | `fun write(writer: BitWriter, value: Long): Unit` |
| Scala | `def read(reader: BitReader): Long` | `def write(writer: BitWriter, value: Long): Unit` |

Each method processes the field at the current bit position. The caller owns the packet boundary. It observes the cursor immediately after the field and calls the reader's packet-end check. Decode an unused offset by throwing the runtime's `WireRefusal`. Reject out-of-range encoder input with `IllegalArgumentException`. A singleton range consumes zero bits. Follow PACKET-WIRE-ALGORITHM.md for offset width, bit order and packet-end rules.

For a public example, use a field with inclusive bounds 0 through 5. Encoding 3 produces hex `03` with three logical bits. Decoding it recovers 3. The three files under `testdata/wire/packet-end/` exercise an exact packet, an extra byte and nonzero padding. Exercise the generated native methods with at least one signed range and one singleton as well.

The trial bridge runs one operation per process. It reads one UTF-8 JSON request line on stdin, calls the emitted packet object's native method, and writes one response line on stdout. For example, a decode request and its response are

```jsonl
{"v":1,"slot":"p03-ranged-int","op":"decode","params":{"min":"0","max":"5"},"input":{"bytes":"03"}}
{"ok":true,"value":{"integer":"3","bits":3}}
```

For encode, use the same bounds, `"op":"encode"` and `"input":{"integer":"3"}`. The result is `{"ok":true,"value":{"bytes":"03","bits":3}}`. The bridge translates a wire refusal into `{"ok":false,"reason":"wire"}` and an out-of-range encoder argument into `{"ok":false,"reason":"range"}`. Both require a response record. The card supplies the generator and native methods, and the trial runner supplies this bridge.

To build the p03 call site, run p03-unit.py with a JSON file containing an array of inclusive bound pairs (decimal strings), from an empty build directory. It writes unit/Trial.schema and the native Bridge source. Run the tagged schema generator on unit/, compile its emitted sources together with Bridge, and pass that artifact to trial-driver.
