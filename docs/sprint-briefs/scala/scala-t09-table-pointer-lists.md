tier: pro
PATHS: internal/codegen/scala/slot_T09TablePointerLists.go, internal/codegen/scala/runtime/slot_T09TablePointerLists.scala, internal/codegen/scala/slot_T09TablePointerLists_test.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_scala -v -count=1 -run "^TestSlot_Scala_T09TablePointerLists(|NegativeControl)$" ./internal/codegen/scala/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_scala -v -count=1 -run "^TestSlot_Scala_T09TablePointerLists(|NegativeControl)$" ./internal/codegen/scala/'

TAGS: lang=scala slot=t09-table-pointer-lists surface=table wave=1

THE REPOSITORY
mas-bandwidth/schema, port/scala at the sprint stream's pinned base. The tagged compiler already calls emitT09TablePointerLists with checked ir.Unit. Return uniquely named emitted sources and include nativeT09TablePointerLists when used. Claim Complete only for a fully implemented declaration. For a field-level operation, exercise the emitted helper independently. Use the shipped wire runtime and the JDK. No sibling slot is required or available.

THE STANDARD
Read docs/PORT-SCALA.md, docs/PACKET-WIRE-ALGORITHM.md and docs/FIXED-FORM-ALGORITHM.md. This card follows SPEC-TABLES §§2.1,2.9,3.1. For wire cases, testdata/conformance/tables/MANIFEST.txt maps case IDs to schemas. Keep compiler-computed layout and digest values from IR. Read docs/PORTING.md for applicable techniques. Follow docs/SPEC-CONFORMANCE.md and docs/SPEC-TESTS.md, including docs/SPEC-TESTS-UNIT.md, docs/SPEC-TESTS-FUNCTIONAL.md and docs/SPEC-TESTS-NIGHTLY.md. This native gate is functional. Use the worker checkout and sourced SDK; Inky inference can run on a separate host.

THE TASK
Emit list-of-pointer traversal and stable first-encounter numbering. Verify shared elements preserve identity and the list preceding a scalar pointer determines its index.
Shared inputs: testdata/wire/tables/list_shared.bin testdata/wire/tables/list_before_pointer.bin testdata/wire/tables/fuzz-vectors/pointer_index_past_table.bin.
Positive: compare native decoded field values and canonical re-encoding with the independent oracle. For text, dumps, or descriptors compare the corresponding canonical output.
Refusal: Reject an index beyond the node table.
NegativeControl: Number the scalar pointer first and detect the index mismatch against the shared pin.
Replace both failing witnesses in the owned Go test file. Call runSlotNative with emitted sources (include the foundation runtime) and a suite named sprint.SlotSuite. Run Scala 3.10.1, scala-cli test --server=false and MUnit on JDK 21. Assert actual behavior on both accepted and refused input. Read fixtures from the repo, keeping expected bytes separate from the implementation. Returning a fixture unchanged cannot establish a round-trip.

PUBLIC TEXT
Keep committed names and comments about the declared format and its observable behavior. Keep bench paths and sprint correspondence out of generated code.

REPORT
List the three owned paths changed, actual gate exit, positive and refusal case IDs, and discrepancy detected by NegativeControl.
