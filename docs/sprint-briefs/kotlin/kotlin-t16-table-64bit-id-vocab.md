tier: pro
PATHS: internal/codegen/kotlin/slot_t16-table-64bit-id-vocab.go, internal/codegen/kotlin/runtime/slot_t16-table-64bit-id-vocab.kt, internal/codegen/kotlin/slot_t16-table-64bit-id-vocab_test.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_T16Table64bitIdVocab(|NegativeControl)$" ./internal/codegen/kotlin/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_T16Table64bitIdVocab(|NegativeControl)$" ./internal/codegen/kotlin/'

TAGS: lang=kotlin slot=t16-table-64bit-id-vocab surface=table wave=1

THE REPOSITORY
mas-bandwidth/schema, port/kotlin at the sprint stream's pinned base. The tagged compiler already calls emitT16Table64bitIdVocab with checked ir.Unit. Return uniquely named emitted sources and include nativeT16Table64bitIdVocab when used. Claim Complete only for a fully implemented declaration. For a field-level operation, exercise the emitted helper independently. Use the shipped wire runtime and the JDK. No sibling slot is required or available.

THE STANDARD
Read docs/PORT-KOTLIN.md, docs/PACKET-WIRE-ALGORITHM.md and docs/FIXED-FORM-ALGORITHM.md. This card follows SPEC-TABLES §§3,5. For wire cases, testdata/conformance/tables/MANIFEST.txt maps case IDs to schemas. Keep compiler-computed layout and digest values from IR. Read docs/PORTING.md for applicable techniques. Follow docs/SPEC-CONFORMANCE.md and docs/SPEC-TESTS.md, including docs/SPEC-TESTS-UNIT.md, docs/SPEC-TESTS-FUNCTIONAL.md and docs/SPEC-TESTS-NIGHTLY.md. This native gate is functional. Use the worker checkout and sourced SDK; Inky inference can run on a separate host.

THE TASK
Emit 64-bit vocabulary ID load, comparison and index resolution. Demonstrate identity across the low and wide vocabulary witnesses without narrowing to a machine-sized signed index.
Shared inputs: testdata/wire/tables/vocab9_low.bin testdata/wire/tables/vocab9_wide.bin testdata/wire/tables/vocab9_conn.bin.
Positive: compare native decoded field values and canonical re-encoding with the independent oracle. For text, dumps, or descriptors compare the corresponding canonical output.
Refusal: Refuse a vocabulary index past its declared entry count.
NegativeControl: Zero the upper 32 bits of a wide ID and show the key lookup or expected ID comparison fails.
Replace both failing witnesses in the owned Go test file. Call runSlotNative with emitted sources (include the foundation runtime) and a suite named sprint.SlotSuite. Run Kotlin 2.4.21, kotlin-test and JUnit Console on JDK 21. Assert actual behavior on both accepted and refused input. Read fixtures from the repo, keeping expected bytes separate from the implementation. Returning a fixture unchanged cannot establish a round-trip.

PUBLIC TEXT
Keep committed names and comments about the declared format and its observable behavior. Keep bench paths and sprint correspondence out of generated code.

REPORT
List the three owned paths changed, actual gate exit, positive and refusal case IDs, and discrepancy detected by NegativeControl.
