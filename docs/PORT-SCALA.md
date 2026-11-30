# Scala port

The opt-in compiler target is `schema_leg_scala`. It emits `.scala` sources from the shared IR in `internal/codegen/scala`. Build it with `go build -tags schema_leg_scala -o build/schema-scala ./cmd/schema`; use `build/schema-scala generate --lang scala --out <directory> <unit>`. At foundation stage the target emits enum declarations in schema order, including implicit None at ordinal zero, and the bit-stream runtime. Unsupported packet declarations and table units are refused.

## Wire contract

Use [PACKET-WIRE-ALGORITHM.md](PACKET-WIRE-ALGORITHM.md) with [SPEC.md](SPEC.md) for packet features. Fields pack low bit first. The foundation represents a field of up to 64 bits as a Long carrying the unsigned bit pattern. Width zero is handled by omitting the field. Capture the logical bit count before checking the final byte padding. The reader refuses exhausted input, nonzero padding and trailing bytes. A failed write poisons the bounded writer; its `packet()` result is `Option[Array[Byte]]`. Byte payloads align first. Table length primitives use canonical unsigned LEB128, including overflow and minimality checks.

For table features, use [FIXED-FORM-ALGORITHM.md](FIXED-FORM-ALGORITHM.md) and [SPEC-TABLES.md](SPEC-TABLES.md). The table conformance driver reads the harness's derived manifest. A registered surface writes answers into its output directory; the comparisons stay in the shared harness. The foundation currently advertises zero table surfaces. No fixed-form layout, pointer reconstruction, or JSON behavior is claimed by the primitive tests.

## Reproducing the foundation checks

The verified toolchain is Scala CLI with Scala 3.3.7 and JDK 21. `make test-scala` runs the Go emitter fixture. `make test-scala-corpus` runs the JVM suite on the repository's actual C++ ProbeBits byte and bit-count pins, checks the exact, trailing-byte and nonzero-padding packet-end vectors, and exercises canonical LEB128 and terminal refusal. Feature-only testing, file ownership and driver registration are described in the [runner README](../experiments/spec-port-scala/README.md). The [porting register](PORTING.md) tracks the broader techniques required of a complete port.

## Sprint feature slots

One pre-existing directory under `internal/codegen/scala/slots/` belongs to each canonical sprint card. The card's PATHS entry is that directory alone. Run `test/conformance/scala/slot-gate <slot>` from the repository. The gate invokes the tagged Go tests without cached results and requires both `TestConformance` and `TestNegativeControl` to run and pass. The former exercises native code against shared positive and refusal vectors; the latter must detect a deliberate incorrect result. A slot with no tests, only skipped tests, or a failing JVM command cannot qualify. These slots start empty of feature implementations.

Each slot is already called by the tagged compiler. Its `Emit(*ir.Unit)` returns `feature.Output` with uniquely named native source files; `Complete` identifies input declarations for which it supplies a complete implementation. A partial helper leaves that list empty. The compiler refuses unhandled declarations and duplicate output names. Slot-specific helpers and tests belong in the same directory. `Carries()` lists a centrally gated construct only when implemented and witnessed.
