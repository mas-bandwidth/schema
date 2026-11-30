tier: pro
PATHS: internal/codegen/kotlin/slot_f01-fixed-form-core.go, internal/codegen/kotlin/runtime/slot_f01-fixed-form-core.kt, internal/codegen/kotlin/slot_f01-fixed-form-core_test.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/kotlin/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_F01FixedFormCore(|NegativeControl)$" ./internal/codegen/kotlin/'

TAGS: lang=kotlin slot=f01-fixed-form-core surface=fixed wave=1

THE REPOSITORY
mas-bandwidth/schema, port/kotlin at the sprint stream's pinned base. The tagged compiler already calls emitF01FixedFormCore with checked ir.Unit. Return uniquely named emitted sources and include nativeF01FixedFormCore when used. Claim Complete only for a fully implemented declaration. For a field-level operation, exercise the emitted helper independently. Use the shipped wire runtime and the JDK. No sibling slot is required or available.

THE STANDARD
Read docs/PORT-KOTLIN.md, docs/PACKET-WIRE-ALGORITHM.md and docs/FIXED-FORM-ALGORITHM.md. This card follows docs/SPEC-TABLES.md §3.4, docs/FIXED-FORM-ALGORITHM.md §1, docs/FIXED-FORM-ALGORITHM.md §2, docs/FIXED-FORM-ALGORITHM.md §3, docs/FIXED-FORM-ALGORITHM.md §4. For wire cases, testdata/conformance/tables/MANIFEST.txt maps case IDs to schemas. Keep compiler-computed layout and digest values from IR. Read docs/PORTING.md for applicable techniques. Follow docs/SPEC-CONFORMANCE.md and docs/SPEC-TESTS.md, including docs/SPEC-TESTS-UNIT.md, docs/SPEC-TESTS-FUNCTIONAL.md and docs/SPEC-TESTS-NIGHTLY.md. This native gate is functional. Implement Form 3 from docs/FIXED-FORM-ALGORITHM.md. Use docs/FIXED-FORM-ALGORITHM.md §7 for the byte oracle. Run `make tables-fixedform-corpus` to materialize it. Compare one applicable native result against the reference bytes or verdict in that corpus; internal/fixedvector reads the cross-version expectations directly from the reference manifest.

THE TASK
Emit current-layout fixed header validation and record framing using IR-provided layout bytes/hash and record width. Expose framing with explicit expected writer layout identity and record width so f02 can call it with a known historical layout. Exercise it here with only the current layout. Read and reframe the golden record; decode a scalar with the computed offset in a simple auxiliary root.
Shared inputs: test/tables/fixedevo testdata/conformance/tables/wire/fixedevo_v3_min.bin testdata/conformance/tables/wire/sp_fixed_reserved_byte_1.bin.
Positive: compare native decoded field values and canonical re-encoding with the independent oracle. For text, dumps, or descriptors compare the corresponding canonical output.
Refusal: Refuse the shared nonzero reserved-byte case.
NegativeControl: Flip a single bit of the expected layout hash, leaving the payload and width untouched, and detect the mismatch.
Replace both failing witnesses in the owned Go test file. Call runSlotNative with emitted sources (include the foundation runtime) and a suite named sprint.SlotSuite. Run Kotlin 2.4.21, kotlin-test and JUnit Console on JDK 21. Assert actual behavior on both accepted and refused input. Read fixtures from the repo, keeping expected bytes separate from the implementation. Returning a fixture unchanged cannot establish a round-trip.

PUBLIC TEXT
Keep committed names and comments about the declared format and its observable behavior. Keep bench paths and sprint correspondence out of generated code.

REPORT
List the three owned paths changed, actual gate exit, positive and refusal case IDs, and discrepancy detected by NegativeControl.
