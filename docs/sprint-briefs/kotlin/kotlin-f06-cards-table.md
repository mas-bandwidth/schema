tier: pro
PATHS: internal/codegen/kotlin/slot_f06-cards-table.go, internal/codegen/kotlin/runtime/slot_f06-cards-table.kt, internal/codegen/kotlin/slot_f06-cards-table_test.go
NEEDS: kotlin-t04-table-strings-bytes, kotlin-t12-table-optionals
TEST: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_F06CardsTable(|NegativeControl)$" ./internal/codegen/kotlin/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_F06CardsTable(|NegativeControl)$" ./internal/codegen/kotlin/'

TAGS: lang=kotlin slot=f06-cards-table surface=fixed wave=1

THE REPOSITORY
mas-bandwidth/schema, port/kotlin at the sprint stream's pinned base. The tagged compiler already calls emitF06CardsTable with checked ir.Unit. Return uniquely named emitted sources and include nativeF06CardsTable when used. Claim Complete only for a fully implemented declaration. For a field-level operation, exercise the emitted helper independently. Use the shipped wire runtime and the JDK. Use the landed t04 string codec and t12 optional-field support for Card.body.

THE STANDARD
Read docs/PORT-KOTLIN.md, docs/PACKET-WIRE-ALGORITHM.md and docs/FIXED-FORM-ALGORITHM.md. This card follows tables/cards/conformance/FORMAT.md; SPEC-TABLES §§3,16. For wire cases, testdata/conformance/tables/MANIFEST.txt maps case IDs to schemas. Keep compiler-computed layout and digest values from IR. Read docs/PORTING.md for applicable techniques. Follow docs/SPEC-CONFORMANCE.md and docs/SPEC-TESTS.md, including docs/SPEC-TESTS-UNIT.md, docs/SPEC-TESTS-FUNCTIONAL.md and docs/SPEC-TESTS-NIGHTLY.md. This native gate is functional. Use the worker checkout and sourced SDK; Inky inference can run on a separate host.

THE TASK
Implement the Card facade's optional string body using the generated string and optional-field operations. Enforce the facade’s 65536-byte body limit from tables/cards/conformance/FORMAT.md. Decode the body in the populated Card fixture, compare to its JSON value, and verify canonical re-encoding of the body span. Scope this slot to body handling.
Shared inputs: tables/cards/conformance/cases/card-populated.json tables/cards/conformance/expected/card-populated.wire tables/cards/conformance/cases/bounds-body-65537.json tables/cards/conformance/expected/body-65537.refused.
Positive: compare native decoded field values and canonical re-encoding with the independent oracle. For text, dumps, or descriptors compare the corresponding canonical output.
Refusal: Refuse the over-limit body; include the 65536-byte accepting twin.
NegativeControl: Change the limit by one and detect a flipped boundary verdict.
Replace both failing witnesses in the owned Go test file. Call runSlotNative with emitted sources (include the foundation runtime) and a suite named sprint.SlotSuite. Run Kotlin 2.4.21, kotlin-test and JUnit Console on JDK 21. Assert actual behavior on both accepted and refused input. Read fixtures from the repo, keeping expected bytes separate from the implementation. Returning a fixture unchanged cannot establish a round-trip.

PUBLIC TEXT
Keep committed names and comments about the declared format and its observable behavior. Keep bench paths and sprint correspondence out of generated code.

REPORT
List the three owned paths changed, actual gate exit, positive and refusal case IDs, and discrepancy detected by NegativeControl.
