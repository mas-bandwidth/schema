# Kotlin port

The opt-in compiler target is `schema_leg_kotlin`. It emits `.kt` sources from the shared IR in `internal/codegen/kotlin`. Build it with `go build -tags schema_leg_kotlin -o build/schema-kotlin ./cmd/schema`; use `build/schema-kotlin generate --lang kotlin --out <directory> <unit>`. At foundation stage the target emits enum declarations in schema order (implicit None at ordinal zero), packet classes and codecs for straight-line bits fields of width 1–64 without specified defaults, and the bit-stream runtime. Unsupported packet declarations and table units are refused.

## Wire contract

Use [PACKET-WIRE-ALGORITHM.md](PACKET-WIRE-ALGORITHM.md) with [SPEC.md](SPEC.md) for packet features. Fields pack low bit first. The foundation represents a field of up to 64 bits as a ULong. Width zero is handled by omitting the field. Capture the logical bit count before checking the final byte padding. The reader refuses exhausted input, nonzero padding and trailing bytes. A failed write poisons the bounded writer; its `packet()` result is `ByteArray?`. Byte payloads align first. Table length primitives use canonical unsigned LEB128, including overflow and minimality checks.

For table features, use [FIXED-FORM-ALGORITHM.md](FIXED-FORM-ALGORITHM.md) and [SPEC-TABLES.md](SPEC-TABLES.md). The table conformance driver reads the harness's derived manifest. A registered surface writes answers into its output directory; the comparisons stay in the shared harness. The foundation currently advertises zero table surfaces. No fixed-form layout, pointer reconstruction, or JSON behavior is claimed by the primitive tests.

## Reproducing the foundation checks

The verified toolchain is Kotlin 2.4.21 and JDK 21. `make test-kotlin` runs the Go emitter fixture. `make test-kotlin-corpus` runs the JVM suite on the repository's actual C++ ProbeBits byte and bit-count pins, checks the exact, trailing-byte and nonzero-padding packet-end vectors, and exercises canonical LEB128 and terminal refusal. The [runner README](../test/conformance/kotlin/README.md) describes the JVM checks and driver invocation. The [porting register](PORTING.md) tracks the broader techniques required of a complete port.

## Sprint feature slots

The [36 feature briefs](briefs/kotlin/) list each slot’s files, dependencies and test command.

A slot owns three pre-existing files in `internal/codegen/kotlin`: its Go emitter, embedded native runtime fragment, and tagged Go test. Filenames use `slot_` followed by the lowercase, hyphenated slot ID. The foundation calls every emitter; the slot returns only its own generated filenames and completed declarations. A partial helper leaves `Complete` empty. Each hook sees the whole IR unit. At base every `emit<Slot>` returns an empty `feature.Output{}` with `Complete` empty, while both named tests in its tagged `slot_<Slot>_test.go` fail. The generator returns an error for any declaration the slots and foundation cannot emit. Include the embedded native fragment in the slot output when the generated code uses it.

During Wave 1 the conformance entry point is `test/conformance/kotlin/harness-driver`. Test names follow `TestSlot_Kotlin_<SlotPascal>` and its `NegativeControl` twin. Their initial failures reserve the unimplemented surfaces; the named tests must run native positive, refusal and negative controls on the checked corpus to pass.

## Type mapping and packet proof

A generated bits field is a Kotlin `ULong` initialized to zero. Generated `read<Type>` and `write<Type>` traverse the compiler's wire items in declaration order. Call `finish()` at the outer packet boundary. Table declarations, unsupported packet fields and branches are refused by the foundation generator. The target remains behind its build tag.

`make kotlin-packet-oracle` extracts the unchanged BenchBits declaration from `bench/corpus/Bench.schema`, runs the tagged compiler, compiles the emitted Kotlin, and checks all eight decoded values against the independent C++ witness. It rewrites the 156 logical bits and all 20 pinned bytes, then checks truncation, a one-bit value mutation, and a writer overflow. `make test-kotlin-corpus` also exercises the separate ProbeBits primitive fixture. These checks have distinct scopes.

| PACKET-WIRE-ALGORITHM.md §6 proof | Foundation coverage |
| --- | --- |
| 1. Paired BenchMixed | Open. `make kotlin-paired-packet-oracle` generates from Bench.schema and requires all 64 packet records to round-trip with their exact bit counts. The [packet integration card](sprint-integrations/kotlin/kotlin-bench-mixed.md) runs after p01–p08 land. The paired table conversion is additionally owed. |
| 2. Packet pins | Generated BenchBits round-trip and logical length; ProbeBits checked at primitive level. Remaining packet shapes open. |
| 3–5. Defaults, serialize corpus, selected union arms | Open. |
| 6–7. Packet checks and refusal controls | Terminal padding and trailing bytes on packet-end; generated bits truncation and writer overflow. Remaining named checks open. |
| 8–9. Differential bit-flip sweeps and examples | Open. The single-bit BenchBits control demonstrates a changed decoded field. |

Wave 1 defers adding the Kotlin column to [PORTING.md](PORTING.md) until driver registration. All 44 techniques remain tracked for carry-across. No table method has been certified at foundation stage. The outstanding proofs are tracked in [issue 5083](https://github.com/mas-bandwidth/schema/issues/5083).

## Wave 1 JVM gate

Source `"$HOME/sdk/env.sh"` to set up the JDK and language tools before running a card's named tagged Go tests. The JVM suite class is `sprint.SlotSuite`. The Go helper `runSlotNative` compiles the emitted sources and executes Kotlin tests with kotlin-test and JUnit Console (`JUNIT_CONSOLE`) on JDK 21. Each slot owns its compiler hook, native source and test file. The SDK setup belongs to the bench invocation, outside the generator.

## Verification sources for Wave 1

For p01–p08, implement the LSB-first packet wire in [SPEC.md §4.3](SPEC.md) and verify it against [PACKET-WIRE-ALGORITHM.md §6](PACKET-WIRE-ALGORITHM.md#6-the-oracle-fixtures). The ProbeBits witnesses are `testdata/wire/probebits.bin` and `testdata/wire/probebits.bits`. The [packet-end README](../testdata/wire/packet-end/README.md) and [SPEC-CONFORMANCE.md](SPEC-CONFORMANCE.md#packet-end-and-the-logical-bit-count) specify three terminal verdicts. The reader accepts `exact.bin` (value 3 in three bits), refuses the extra byte in `trailing.bin`, and refuses the nonzero padding in `padding.bin`. The `testdata/golden/` tree pins generated source. Table lengths use their separately specified unsigned LEB128 encoding.

For f01–f02, implement [FIXED-FORM-ALGORITHM.md](FIXED-FORM-ALGORITHM.md). FIXED-FORM-ALGORITHM.md §7 identifies the C++ oracle and how to materialize the fixed-form corpus. Use `internal/fixedvector` for the cross-version manifest's expected values and refusal verdicts. Choose a vector that exercises the slot under test and compare it with the native reader or writer.

Read the [techniques register](PORTING.md) before adding a feature. [SPEC-CONFORMANCE.md](SPEC-CONFORMANCE.md) and [SPEC-TESTS.md](SPEC-TESTS.md) define the gates. A gate compiling and executing generated JVM code is [functional](SPEC-TESTS-FUNCTIONAL.md); the [unit](SPEC-TESTS-UNIT.md) and [nightly](SPEC-TESTS-NIGHTLY.md) tiers have separate contracts. Resolve fixtures from the repository checkout.
