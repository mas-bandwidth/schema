tier: pro
PATHS: internal/codegen/scala/slot_F02FixedFormEvolution.go, internal/codegen/scala/runtime/slot_F02FixedFormEvolution.scala, internal/codegen/scala/slot_F02FixedFormEvolution_test.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_scala -v -count=1 -run "^TestSlot_Scala_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/scala/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_scala -v -count=1 -run "^TestSlot_Scala_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/scala/'

TAGS: lang=scala slot=f02-fixed-form-evolution surface=fixed wave=1

THE REPOSITORY
mas-bandwidth/schema, port/scala at the sprint stream's pinned base. The tagged compiler already calls emitF02FixedFormEvolution with checked ir.Unit. Return uniquely named emitted sources and include nativeF02FixedFormEvolution when used. Claim Complete only for a fully implemented declaration. For a field-level operation, exercise the emitted helper independently. Use the shipped wire runtime and the JDK. No sibling slot is required or available.

THE STANDARD
Read docs/PORT-SCALA.md, docs/PACKET-WIRE-ALGORITHM.md and docs/FIXED-FORM-ALGORITHM.md. This card follows SPEC-TABLES §21; FIXED-FORM-ALGORITHM §5. For wire cases, testdata/conformance/tables/MANIFEST.txt maps case IDs to schemas. Keep compiler-computed layout and digest values from IR. Read docs/PORTING.md for applicable techniques. Follow docs/SPEC-CONFORMANCE.md and docs/SPEC-TESTS.md, including docs/SPEC-TESTS-UNIT.md, docs/SPEC-TESTS-FUNCTIONAL.md and docs/SPEC-TESTS-NIGHTLY.md. This native gate is functional. Use the worker checkout and sourced SDK; Inky inference can run on a separate host. Implement Form 3 from docs/FIXED-FORM-ALGORITHM.md. Follow its §7 byte oracle and make tables-fixedform-corpus. Compare one applicable native result against the reference bytes or verdict in that corpus; internal/fixedvector reads the cross-version expectations directly from the reference manifest.

THE TASK
Emit fixed-form plan selection for one historical layout and one current layout using recorded compiler lineage. Resolve each manifest report's input, project a widened field and initialize a new default; compare values and counters.
Shared inputs: test/tables/fixedevo testdata/conformance/tables/report-values/fixedevo_v1_as_v3.json testdata/conformance/tables/report-values/fixedevo_v2_as_v3.json testdata/conformance/tables/MANIFEST.txt.
Positive: compare native decoded field values and canonical re-encoding with the independent oracle. For text, dumps, or descriptors compare the corresponding canonical output.
Refusal: Refuse an unknown layout hash before reading the record.
NegativeControl: Apply the current offset to the historic record and detect the wrong projected value.
Replace both failing witnesses in the owned Go test file. Call runSlotNative with emitted sources (include the foundation runtime) and a suite named sprint.SlotSuite. Run Scala 3.10.1, scala-cli test --server=false and MUnit on JDK 21. Assert actual behavior on both accepted and refused input. Read fixtures from the repo, keeping expected bytes separate from the implementation. Returning a fixture unchanged cannot establish a round-trip.

PUBLIC TEXT
Keep committed names and comments about the declared format and its observable behavior. Keep bench paths and sprint correspondence out of generated code.

REPORT
List the three owned paths changed, actual gate exit, positive and refusal case IDs, and discrepancy detected by NegativeControl.
