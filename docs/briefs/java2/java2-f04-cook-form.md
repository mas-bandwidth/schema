tier: pro
PATHS: internal/codegen/java2/slot_f04-cook-form.go, internal/codegen/java2/runtime/slot_f04-cook-form.java, internal/codegen/java2/slot_f04-cook-form_test.go, compiler/carries_java2_f04-cook-form.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_F04CookForm(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_F04CookForm(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=f04-cook-form surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the fixed form exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the layout is the writer's whole type flattened, sent once per carrier and never in a record, and the reader is ONE path over one plan (docs/FIXED-FORM-ALGORITHM.md §1–§4). A count or length past its bound refuses by name before any destination byte is written, and reads refuse, never clamp. The oracle is the internal/fixedvector vectors and the pinned `*.dump` / conformance goldens, read and rewritten byte-exactly. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is f04-cook-form, charged with docs/SPEC-TABLES.md §7 (cook form); docs/FIXED-FORM-ALGORITHM.md §2 (framings).
- cook framing (little-endian SCHMCOOK class) and the canonical node dump; cook/<case>.dump is the oracle
- cook-write endian files are reproduced byte-exactly per order

## THE TASK

Fill `internal/codegen/java2/slot_f04-cook-form.go` — the emission hook, registered from its `init` via `registerSlot("f04-cook-form", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("f04-cook-form")`. Land `internal/codegen/java2/runtime/slot_f04-cook-form.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_f04-cook-form.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_F04CookForm` in `internal/codegen/java2/slot_f04-cook-form_test.go`): read each cook case, emit its canonical node dump, and compare against the pinned cook/<case>.dump.
- **Corpus**: conformance cook/<case>.dump, cook-write/<name>.
- **Refusals**: dump differs by one node; endian swap must not match the LE file.
- **NegativeControl** (`TestSlot_Java2_F04CookFormNegativeControl`): Swap two input bytes in a temp copy; the dump must differ.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_F04CookForm` and `TestSlot_Java2_F04CookFormNegativeControl` verdicts (both green), and list the four edited files in PATHS.
