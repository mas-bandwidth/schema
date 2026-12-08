tier: pro
PATHS: internal/codegen/scala/slot_F02FixedFormEvolution.go, internal/codegen/scala/runtime/slot_F02FixedFormEvolution.scala, internal/codegen/scala/slot_F02FixedFormEvolution_test.go
NEEDS: scala-f01-fixed-form-core
TEST: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_scala -v -count=1 -run "^TestSlot_Scala_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/scala/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_scala -v -count=1 -run "^TestSlot_Scala_F02FixedFormEvolution(|NegativeControl)$" ./internal/codegen/scala/'

TAGS: lang=scala slot=f02-fixed-form-evolution surface=fixed wave=1

THE REPOSITORY
mas-bandwidth/schema, port/scala at the sprint stream's pinned base. The tagged compiler already calls emitF02FixedFormEvolution with checked ir.Unit. Return uniquely named emitted sources and include nativeF02FixedFormEvolution when used. Claim Complete only for a fully implemented declaration. For a field-level operation, exercise the emitted helper independently. Use the shipped wire runtime and the JDK. Reuse f01’s native fixed-header and record-framing helpers. Pass the historical writer layout and width selected from the checked lineage when opening an older record.

THE STANDARD
Read docs/PORT-SCALA.md, docs/PACKET-WIRE-ALGORITHM.md and docs/FIXED-FORM-ALGORITHM.md. This card follows docs/SPEC-TABLES.md §21.2, docs/SPEC-TABLES.md §21.5, docs/FIXED-FORM-ALGORITHM.md §5, docs/FIXED-FORM-ALGORITHM.md §5.2, docs/FIXED-FORM-ALGORITHM.md §5.3. For wire cases, testdata/conformance/tables/MANIFEST.txt maps case IDs to schemas. Keep compiler-computed layout and digest values from IR. Read docs/PORTING.md for applicable techniques. Follow docs/SPEC-CONFORMANCE.md and docs/SPEC-TESTS.md, including docs/SPEC-TESTS-UNIT.md, docs/SPEC-TESTS-FUNCTIONAL.md and docs/SPEC-TESTS-NIGHTLY.md. This native gate is functional. Implement Form 3 from docs/FIXED-FORM-ALGORITHM.md. Use docs/FIXED-FORM-ALGORITHM.md §7 for the byte oracle. Run `make tables-fixedform-corpus` to materialize it. Compare one applicable native result against the reference bytes or verdict in that corpus; internal/fixedvector reads the cross-version expectations directly from the reference manifest.

THE TASK
Select the writer layout by hash from checked compiler lineage and use f01 framing with that layout. Exercise the v1 and v2 records named in the manifest against the v3 reader, plus a current-layout record. Project a widened field and initialize a new default. Compare projected fields to the reference JSON and the read verdict to reports.txt.
Shared inputs: test/tables/fixedevo testdata/conformance/tables/MANIFEST.txt testdata/conformance/tables/reports.txt testdata/conformance/tables/wire/fixedevo_v3_min.bin testdata/conformance/tables/report-values/fixedevo_v1_as_v3.json testdata/conformance/tables/report-values/fixedevo_v2_as_v3.json.
Positive: compare native decoded field values and canonical re-encoding with the independent oracle. For text, dumps, or descriptors compare the corresponding canonical output.
Refusal: Refuse an unknown layout hash before reading the record.
NegativeControl: Apply the current offset to the historic record and detect the wrong projected value.
Replace both failing witnesses in the owned Go test file. Call runSlotNative with emitted sources (include the foundation runtime) and a suite named sprint.SlotSuite. Run Scala 3.10.1, scala-cli test --server=false and MUnit on JDK 21. Assert actual behavior on both accepted and refused input. Read fixtures from the repo, keeping expected bytes separate from the implementation. Returning a fixture unchanged cannot establish a round-trip.

PUBLIC TEXT
Keep committed names and comments about the declared format and its observable behavior. Keep bench paths and sprint correspondence out of generated code.

REPORT
List the three owned paths changed, actual gate exit, positive and refusal case IDs, and discrepancy detected by NegativeControl.
