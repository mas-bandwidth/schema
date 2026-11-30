tier: pro
PATHS: internal/codegen/kotlin/slot_f04-cook-form.go, internal/codegen/kotlin/runtime/slot_f04-cook-form.kt, internal/codegen/kotlin/slot_f04-cook-form_test.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_F04CookForm(|NegativeControl)$" ./internal/codegen/kotlin/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" && . "$HOME/sdk/java-home.sh" && go test -tags schema_leg_kotlin -v -count=1 -run "^TestSlot_Kotlin_F04CookForm(|NegativeControl)$" ./internal/codegen/kotlin/'

TAGS: lang=kotlin slot=f04-cook-form surface=fixed wave=1

THE REPOSITORY
mas-bandwidth/schema, port/kotlin at the sprint stream's pinned base. The tagged compiler already calls emitF04CookForm with checked ir.Unit. Return uniquely named emitted sources and include nativeF04CookForm when used. Claim Complete only for a fully implemented declaration. For a field-level operation, exercise the emitted helper independently. Use the shipped wire runtime and the JDK. No sibling slot is required or available.

THE STANDARD
Read docs/PORT-KOTLIN.md, docs/PACKET-WIRE-ALGORITHM.md and docs/FIXED-FORM-ALGORITHM.md. This card follows SPEC-TABLES §§7.3,7.6. For wire cases, testdata/conformance/tables/MANIFEST.txt maps case IDs to schemas. Keep compiler-computed layout and digest values from IR. Read docs/PORTING.md for applicable techniques. Follow docs/SPEC-CONFORMANCE.md and docs/SPEC-TESTS.md, including docs/SPEC-TESTS-UNIT.md, docs/SPEC-TESTS-FUNCTIONAL.md and docs/SPEC-TESTS-NIGHTLY.md. This native gate is functional. Use the worker checkout and sourced SDK; Inky inference can run on a separate host.

THE TASK
Emit checked cook-header and self-relative reference access for Scene. Materialize the same little-endian fixture as the Go conformance harness using go run ./test/cookgen --bytes 4096 --root Scene --out <temp-file> from the repository root. Follow Scene.head and the first ListNode.next, and compare the target offsets with Scene.dump. Use the cook header and region extents for bounds checks.
Shared inputs: tables/pointers/Graph.schema test/cookgen/main.go test/conformance/harness/run.go testdata/conformance/tables/MANIFEST.txt testdata/conformance/tables/cook/Scene.dump.
Positive: compare native decoded field values and canonical re-encoding with the independent oracle. For text, dumps, or descriptors compare the corresponding canonical output.
Refusal: Reject an offset beyond its declared region before dereferencing.
NegativeControl: Redirect an in-range next pointer to a different record and detect the changed target offset against the dump.
Replace both failing witnesses in the owned Go test file. Call runSlotNative with emitted sources (include the foundation runtime) and a suite named sprint.SlotSuite. Run Kotlin 2.4.21, kotlin-test and JUnit Console on JDK 21. Assert actual behavior on both accepted and refused input. Read fixtures from the repo, keeping expected bytes separate from the implementation. Returning a fixture unchanged cannot establish a round-trip.

PUBLIC TEXT
Keep committed names and comments about the declared format and its observable behavior. Keep bench paths and sprint correspondence out of generated code.

REPORT
List the three owned paths changed, actual gate exit, positive and refusal case IDs, and discrepancy detected by NegativeControl.
