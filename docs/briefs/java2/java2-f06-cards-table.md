tier: pro
PATHS: internal/codegen/java2/slot_f06-cards-table.go, internal/codegen/java2/runtime/slot_f06-cards-table.java, internal/codegen/java2/slot_f06-cards-table_test.go, compiler/carries_java2_f06-cards-table.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_F06CardsTable(|NegativeControl)$" ./internal/codegen/java2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_java2 -v -count=1 -run "^TestSlot_Java2_F06CardsTable(|NegativeControl)$" ./internal/codegen/java2/'
TAGS: lang=java2 slot=f06-cards-table surface=fixed wave=secondary

## THE REPOSITORY

mas-bandwidth/schema, in the clean-room schema workspace.

## THE STANDARD

The `java2` target implements the fixed form exactly as the standard states it (docs/PORT-JAVA2.md, THE WIRE CONTRACT and THE RUNTIME): the layout is the writer's whole type flattened, sent once per carrier and never in a record, and the reader is ONE path over one plan (docs/FIXED-FORM-ALGORITHM.md §1–§4). A count or length past its bound refuses by name before any destination byte is written, and reads refuse, never clamp. The oracle is the internal/fixedvector vectors and the pinned `*.dump` / conformance goldens, read and rewritten byte-exactly. The generator and runtime must never hardcode the expected fixture bytes — they read the committed fixtures and are proven by the round-trip.

This slot is f06-cards-table, charged with docs/FIXED-FORM-ALGORITHM.md §1–§4 (fixed-form core); tables/cards.
- cards compose the table form for Card.schema; the cards testdata is the oracle
- order is fixed identity first, then the table constructs Card.schema uses

## THE TASK

Fill `internal/codegen/java2/slot_f06-cards-table.go` — the emission hook, registered from its `init` via `registerSlot("f06-cards-table", ...)` — so `Generate` emits this slot's constructs instead of returning `UnimplementedSlot("f06-cards-table")`. Land `internal/codegen/java2/runtime/slot_f06-cards-table.java` with the runtime support the generated code calls, and record the carried constructs in `compiler/carries_java2_f06-cards-table.go` on the file-name-order rule.

- **Positive round-trip** (`TestSlot_Java2_F06CardsTable` in `internal/codegen/java2/slot_f06-cards-table_test.go`): read the cards testdata wire and write it back, comparing against the pinned cards bytes.
- **Corpus**: tables/cards, tables/cards/testdata.
- **Refusals**: composition order wrong (bytes differ); packet-typed field violating packet refusals.
- **NegativeControl** (`TestSlot_Java2_F06CardsTableNegativeControl`): Flip a byte in a cards wire copy; the read refuses or the rewrite differs, never silently accepts.

## PUBLIC TEXT

Technical description only. Land the four files listed in PATHS together; the slot's positive round-trip, its named refusals and its negative control all go green under the DONE-WHEN command.

## REPORT

Report the `TestSlot_Java2_F06CardsTable` and `TestSlot_Java2_F06CardsTableNegativeControl` verdicts (both green), and list the four edited files in PATHS.
