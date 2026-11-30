tier: pro
PATHS: internal/codegen/scala/slot_T03TableInt128Fixed.go, internal/codegen/scala/runtime/slot_T03TableInt128Fixed.scala, internal/codegen/scala/slot_T03TableInt128Fixed_test.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_scala -v -count=1 -run "^TestSlot_Scala_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/scala/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_scala -v -count=1 -run "^TestSlot_Scala_T03TableInt128Fixed(|NegativeControl)$" ./internal/codegen/scala/'

TAGS: lang=scala slot=t03-table-int128-fixed surface=table wave=1

THE REPOSITORY
mas-bandwidth/schema, port/scala at the sprint stream's pinned base. The tagged compiler already calls emitT03TableInt128Fixed with checked ir.Unit. Return uniquely named emitted sources and include nativeT03TableInt128Fixed when used. Claim Complete only for a fully implemented declaration. For a field-level operation, exercise the emitted helper independently. Use the shipped wire runtime and the JDK. No sibling slot is required or available.

THE STANDARD
Read docs/PORT-SCALA.md, docs/PACKET-WIRE-ALGORITHM.md and docs/FIXED-FORM-ALGORITHM.md. This card follows SPEC-TABLES §§2,3,4. For wire cases, testdata/conformance/tables/MANIFEST.txt maps case IDs to schemas. Keep compiler-computed layout and digest values from IR. Read docs/PORTING.md for applicable techniques. Follow docs/SPEC-CONFORMANCE.md and docs/SPEC-TESTS.md, including docs/SPEC-TESTS-UNIT.md, docs/SPEC-TESTS-FUNCTIONAL.md and docs/SPEC-TESTS-NIGHTLY.md. This native gate is functional. Use the worker checkout and sourced SDK; Inky inference can run on a separate host.

THE TASK
Emit table wide-integer and fixed-point raw value codecs. Recover the full unsigned maximum from the shared scalar case; test a signed fixed value with a set sign bit using a minimal auxiliary declaration.
Shared inputs: testdata/conformance/tables/wire/scalars_uint128_max.bin testdata/conformance/tables/MANIFEST.txt.
Positive: compare native decoded field values and canonical re-encoding with the independent oracle. For text, dumps, or descriptors compare the corresponding canonical output.
Refusal: Reject truncated 16-byte scalar payloads.
NegativeControl: Discard the high half and detect loss of magnitude on the maximum pin.
Replace both failing witnesses in the owned Go test file. Call runSlotNative with emitted sources (include the foundation runtime) and a suite named sprint.SlotSuite. Run Scala 3.10.1, scala-cli test --server=false and MUnit on JDK 21. Assert actual behavior on both accepted and refused input. Read fixtures from the repo, keeping expected bytes separate from the implementation. Returning a fixture unchanged cannot establish a round-trip.

PUBLIC TEXT
Keep committed names and comments about the declared format and its observable behavior. Keep bench paths and sprint correspondence out of generated code.

REPORT
List the three owned paths changed, actual gate exit, positive and refusal case IDs, and discrepancy detected by NegativeControl.
