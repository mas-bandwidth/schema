# Kotlin port

The opt-in compiler target is `schema_leg_kotlin`. It emits `.kt` sources from the shared IR in `internal/codegen/kotlin`. Build it with `go build -tags schema_leg_kotlin -o build/schema-kotlin ./cmd/schema`; use `build/schema-kotlin generate --lang kotlin --out <directory> <unit>`. At foundation stage the target emits enum declarations in schema order (implicit None at ordinal zero), packet classes and codecs for straight-line bits fields of width 1–64 without specified defaults, and the bit-stream runtime. Unsupported packet declarations and table units are refused.

## Wire contract

Use [PACKET-WIRE-ALGORITHM.md](PACKET-WIRE-ALGORITHM.md) with [SPEC.md](SPEC.md) for packet features. Fields pack low bit first. The foundation represents a field of up to 64 bits as a ULong. Width zero is handled by omitting the field. Capture the logical bit count before checking the final byte padding. The reader refuses exhausted input, nonzero padding and trailing bytes. A failed write poisons the bounded writer; its `packet()` result is `ByteArray?`. Byte payloads align first. Table length primitives use canonical unsigned LEB128, including overflow and minimality checks.

For table features, use [FIXED-FORM-ALGORITHM.md](FIXED-FORM-ALGORITHM.md) and [SPEC-TABLES.md](SPEC-TABLES.md). The table conformance driver reads the harness's derived manifest. A registered surface writes answers into its output directory; the comparisons stay in the shared harness. The foundation currently advertises zero table surfaces. No fixed-form layout, pointer reconstruction, or JSON behavior is claimed by the primitive tests.

## Reproducing the foundation checks

The verified toolchain is Kotlin 2.2.21 and JDK 21. `make test-kotlin` runs the Go emitter fixture. `make test-kotlin-corpus` runs the JVM suite on the repository's actual C++ ProbeBits byte and bit-count pins, checks the exact, trailing-byte and nonzero-padding packet-end vectors, and exercises canonical LEB128 and terminal refusal. Feature-only testing, file ownership and driver registration are described in the [runner README](../experiments/spec-port-kotlin/README.md). The [porting register](PORTING.md) tracks the broader techniques required of a complete port.

## Sprint feature slots

One pre-existing directory under `internal/codegen/kotlin/slots/` belongs to each canonical sprint card. The card's PATHS entry is that directory alone. Run `test/conformance/kotlin/slot-gate <slot>` from the repository. The gate invokes the tagged Go tests without cached results and requires both `TestConformance` and `TestNegativeControl` to run and pass. The former exercises native code against shared positive and refusal vectors; the latter must detect a deliberate incorrect result. A slot with no tests, only skipped tests, or a failing JVM command cannot qualify. These slots start empty of feature implementations.

Each slot is already called by the tagged compiler. Its `Emit(*ir.Unit)` returns `feature.Output` with uniquely named native source files; `Complete` identifies input declarations for which it supplies a complete implementation. A partial helper leaves that list empty. The compiler refuses unhandled declarations and duplicate output names. Slot-specific helpers and tests belong in the same directory. `Carries()` lists a centrally gated construct only when implemented and witnessed.

## Type mapping and packet proof

A generated bits field is a Kotlin `ULong` initialized to zero. Generated `read<Type>` and `write<Type>` traverse the compiler's wire items in declaration order. Call `finish()` at the outer packet boundary. Table declarations, unsupported packet fields and branches are refused by the foundation generator. The target remains behind its build tag.

`make kotlin-packet-oracle` extracts the unchanged BenchBits declaration from `bench/corpus/Bench.schema`, runs the tagged compiler, compiles the emitted Kotlin, and checks all eight decoded values against the independent C++ witness. It rewrites the 156 logical bits and all 20 pinned bytes, then checks truncation, a one-bit value mutation, and a writer overflow. `make test-kotlin-corpus` also exercises the separate ProbeBits primitive fixture. These checks have distinct scopes.

| Packet algorithm §6 proof | Foundation coverage |
| --- | --- |
| 1. Paired BenchMixed | Open. `make kotlin-paired-packet-oracle` generates from Bench.schema and requires all 64 packet records to round-trip with their exact bit counts. It currently fails during generation. The paired table conversion is additionally owed. |
| 2. Packet pins | Generated BenchBits round-trip and logical length; ProbeBits checked at primitive level. Remaining packet shapes open. |
| 3–5. Defaults, serialize corpus, selected union arms | Open. |
| 6–7. Packet checks and refusal controls | Terminal padding and trailing bytes on packet-end; generated bits truncation and writer overflow. Remaining named checks open. |
| 8–9. Differential bit-flip sweeps and examples | Open. The single-bit BenchBits control demonstrates a changed decoded field. |

The Kotlin column of [PORTING.md](PORTING.md) records the status of each table technique. No table method has been certified at foundation stage. The outstanding proofs are tracked in [issue 5083](https://github.com/mas-bandwidth/schema/issues/5083).
