tier: pro
PATHS: internal/codegen/kotlin/slot_p03-ranged-int.go, internal/codegen/kotlin/runtime/slot_p03-ranged-int.kt, internal/codegen/kotlin/slot_p03-ranged-int_test.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_P03RangedInt(|NegativeControl)$" ./internal/codegen/kotlin/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_P03RangedInt(|NegativeControl)$" ./internal/codegen/kotlin/'

TAGS: lang=kotlin slot=p03-ranged-int surface=packet wave=1

THE REPOSITORY
mas-bandwidth/schema, port/kotlin at the sprint stream's pinned base. The tagged compiler already calls emitP03RangedInt with checked ir.Unit. Return uniquely named emitted sources and include nativeP03RangedInt when used. Claim Complete only for a fully implemented declaration. For a field-level operation, exercise the emitted helper independently. Use the shipped wire runtime and the JDK. No sibling slot is required or available.

THE STANDARD
Read docs/PORT-KOTLIN.md, docs/PACKET-WIRE-ALGORITHM.md and docs/FIXED-FORM-ALGORITHM.md. This card follows SPEC §§4.3,4.6; PACKET-WIRE-ALGORITHM §§2.1,3.2. For wire cases, testdata/conformance/tables/MANIFEST.txt maps case IDs to schemas. Keep compiler-computed layout and digest values from IR. Read docs/PORTING.md for applicable techniques. Follow docs/SPEC-CONFORMANCE.md and docs/SPEC-TESTS.md, including docs/SPEC-TESTS-UNIT.md, docs/SPEC-TESTS-FUNCTIONAL.md and docs/SPEC-TESTS-NIGHTLY.md. This native gate is functional. Use the worker checkout and sourced SDK; Inky inference can run on a separate host. Implement packet fields as the LSB-first bit stream in docs/SPEC.md §4.3 and docs/PACKET-WIRE-ALGORITHM.md. Use §6 for the byte and logical bit-count oracle: testdata/wire/probebits.bin and probebits.bits, plus exact.bin, trailing.bin and padding.bin under testdata/wire/packet-end/. See testdata/golden/ for generated-source pins. Use the slot-specific vectors below to prove this feature.

THE TASK
Generate bounded integer offset encoding. End.value=3 takes three logical bits; verify against the pin. Include a shifted signed interval and a singleton that consumes zero bits.
Shared inputs: test/packet-end/PacketEnd.schema testdata/wire/packet-end/exact.bin testdata/wire/packet-end/exact.bits testdata/wire/packet-end/padding.bin.
Positive: compare native decoded field values and canonical re-encoding with the independent oracle. For text, dumps, or descriptors compare the corresponding canonical output.
Refusal: Reject raw offsets 6 and 7 for the interval 0..5, and reject nonzero tail padding.
NegativeControl: Change the valid offset to 6 with clean padding and prove that the range check rejects it.
Replace both failing witnesses in the owned Go test file. Call runSlotNative with emitted sources (include the foundation runtime) and a suite named sprint.SlotSuite. Run Kotlin 2.4.21, kotlin-test and JUnit Console on JDK 21. Assert actual behavior on both accepted and refused input. Read fixtures from the repo, keeping expected bytes separate from the implementation. Returning a fixture unchanged cannot establish a round-trip.

PUBLIC TEXT
Keep committed names and comments about the declared format and its observable behavior. Keep bench paths and sprint correspondence out of generated code.

REPORT
List the three owned paths changed, actual gate exit, positive and refusal case IDs, and discrepancy detected by NegativeControl.
