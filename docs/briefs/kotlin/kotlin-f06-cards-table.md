tier: pro
PATHS: internal/codegen/kotlin/slot_f06-cards-table.go, internal/codegen/kotlin/runtime/slot_f06-cards-table.kt, internal/codegen/kotlin/slot_f06-cards-table_test.go
NEEDS: kotlin-f01-fixed-form-core, kotlin-t04-table-strings-bytes, kotlin-t05-table-blobs, kotlin-t12-table-optionals
TEST: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_F06CardsTable(|NegativeControl)$" ./internal/codegen/kotlin/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_F06CardsTable(|NegativeControl)$" ./internal/codegen/kotlin/'

TAGS: lang=kotlin slot=f06-cards-table surface=fixed wave=1

THE REPOSITORY
mas-bandwidth/schema, port/kotlin at the sprint stream's pinned base. The tagged compiler already calls emitF06CardsTable with checked ir.Unit. Return uniquely named emitted sources and include nativeF06CardsTable when used. Claim Complete only for a fully implemented declaration. For a field-level operation, exercise the emitted helper independently. Use the shipped wire runtime and the JDK. Use the landed t05 blob-node lookup and the JDK text codec for the Card body.

THE STANDARD
Read docs/PORT-KOTLIN.md, docs/PACKET-WIRE-ALGORITHM.md and docs/FIXED-FORM-ALGORITHM.md. This card follows docs/SPEC-TABLES.md §2.5, docs/SPEC-TABLES.md §3.1, docs/SPEC-TABLES.md §16.2, tables/cards/conformance/FORMAT.md. For wire cases, testdata/conformance/tables/MANIFEST.txt maps case IDs to schemas. Keep compiler-computed layout and digest values from IR. Read docs/PORTING.md for applicable techniques. Follow docs/SPEC-CONFORMANCE.md and docs/SPEC-TESTS.md, including docs/SPEC-TESTS-UNIT.md, docs/SPEC-TESTS-FUNCTIONAL.md and docs/SPEC-TESTS-NIGHTLY.md. This native gate is functional.

THE TASK
Read Card.body from tables/cards/Card.schema as a nullable *string reference to a UTF-8 blob node (docs/SPEC-TABLES.md §2.5). Use t05 to resolve the reference. Preserve both null and present-empty values. Extract the populated body and check its text and canonical body bytes against the shared fixtures. Enforce the facade’s 65536-byte body ceiling.
Shared inputs: tables/cards/Card.schema tables/cards/conformance/cases/card-populated.json tables/cards/conformance/expected/card-populated.wire tables/cards/conformance/cases/bounds-body-65536.json tables/cards/conformance/expected/body-65536.wire tables/cards/conformance/cases/bounds-body-65537.json tables/cards/conformance/expected/body-65537.refused.
Positive: compare native decoded field values and canonical re-encoding with the independent oracle. For text, dumps, or descriptors compare the corresponding canonical output.
Refusal: Refuse the over-limit body; include the 65536-byte accepting twin.
NegativeControl: Change the limit by one and detect a flipped boundary verdict.
Replace both failing witnesses in the owned Go test file. Call runSlotNative with emitted sources (include the foundation runtime) and a suite named sprint.SlotSuite. Run Kotlin 2.4.21, kotlin-test and JUnit Console on JDK 21. Assert actual behavior on both accepted and refused input. Read fixtures from the repo, keeping expected bytes separate from the implementation. Returning a fixture unchanged cannot establish a round-trip.

PUBLIC TEXT
Keep committed names and comments about the declared format and its observable behavior. Keep bench paths and sprint correspondence out of generated code.

REPORT
List the three owned paths changed, actual gate exit, positive and refusal case IDs, and discrepancy detected by NegativeControl.
