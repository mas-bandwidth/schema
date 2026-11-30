tier: pro
PATHS: internal/codegen/kotlin/slot_p06-strings-bytes.go, internal/codegen/kotlin/runtime/slot_p06-strings-bytes.kt, internal/codegen/kotlin/slot_p06-strings-bytes_test.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_P06StringsBytes(|NegativeControl)$" ./internal/codegen/kotlin/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_P06StringsBytes(|NegativeControl)$" ./internal/codegen/kotlin/'

TAGS: lang=kotlin slot=p06-strings-bytes surface=packet wave=1

THE REPOSITORY
mas-bandwidth/schema, port/kotlin at the sprint stream's pinned base. The tagged compiler already calls emitP06StringsBytes with checked ir.Unit. Return uniquely named emitted sources and include nativeP06StringsBytes when used. Claim Complete only for a fully implemented declaration. For a field-level operation, exercise the emitted helper independently. Use the shipped wire runtime and the JDK. No sibling slot is required or available.

THE STANDARD
Read docs/PORT-KOTLIN.md, docs/PACKET-WIRE-ALGORITHM.md and docs/FIXED-FORM-ALGORITHM.md. This card follows docs/SPEC.md §4.7, docs/SPEC.md §4.12, docs/SPEC.md §5.1, docs/PACKET-WIRE-ALGORITHM.md §1.2, docs/PACKET-WIRE-ALGORITHM.md §1.3, docs/PACKET-WIRE-ALGORITHM.md §3.6. For wire cases, testdata/conformance/tables/MANIFEST.txt maps case IDs to schemas. Keep compiler-computed layout and digest values from IR. Read docs/PORTING.md for applicable techniques. Follow docs/SPEC-CONFORMANCE.md and docs/SPEC-TESTS.md, including docs/SPEC-TESTS-UNIT.md, docs/SPEC-TESTS-FUNCTIONAL.md and docs/SPEC-TESTS-NIGHTLY.md. This native gate is functional. Use docs/PACKET-WIRE-ALGORITHM.md §6 for the ProbeBits byte and logical bit-count pins in testdata/wire/probebits.bin and testdata/wire/probebits.bits. For packet termination, docs/SPEC-CONFORMANCE.md (“Packet end and the logical bit count”) and testdata/wire/packet-end/README.md give the verdicts for exact.bin, trailing.bin and padding.bin. See testdata/golden/ for generated-source pins. Use the slot-specific vectors below to prove this feature.

THE TASK
Emit bounded length, alignment and payload handling for string and bytes. Execute the write-text matrix and compare a valid native field with the shared packet bytes; distinguish opaque bytes from UTF-8.
Shared inputs: test/packet-write-text/Text.schema test/packet-write-text/cases.txt testdata/wire/chat.bin testdata/wire/chat.bits.
Positive: compare native decoded field values and canonical re-encoding with the independent oracle. For text, dumps, or descriptors compare the corresponding canonical output.
Refusal: Reject an interior NUL or invalid UTF-8 string and an over-capacity length.
NegativeControl: Substitute an opaque-byte read for a string read and show a malformed string is wrongly accepted.
Replace both failing witnesses in the owned Go test file. Call runSlotNative with emitted sources (include the foundation runtime) and a suite named sprint.SlotSuite. Run Kotlin 2.4.21, kotlin-test and JUnit Console on JDK 21. Assert actual behavior on both accepted and refused input. Read fixtures from the repo, keeping expected bytes separate from the implementation. Returning a fixture unchanged cannot establish a round-trip.

PUBLIC TEXT
Keep committed names and comments about the declared format and its observable behavior. Keep bench paths and sprint correspondence out of generated code.

REPORT
List the three owned paths changed, actual gate exit, positive and refusal case IDs, and discrepancy detected by NegativeControl.
