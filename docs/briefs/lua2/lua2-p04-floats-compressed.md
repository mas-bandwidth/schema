tier: pro
PATHS: internal/codegen/lua2/slot_p04-floats-compressed.go, internal/codegen/lua2/runtime/slot_p04-floats-compressed.lua, internal/codegen/lua2/slot_p04-floats-compressed_test.go, compiler/carries_lua2_p04-floats-compressed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/lua2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_lua2 -v -count=1 -run "^TestSlot_Lua2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/lua2/'
TAGS: lang=lua2 slot=p04-floats-compressed surface=packet wave=secondary

## THE REPOSITORY

mas-bandwidth/schema — in the clean-room schema workspace. The `lua2` target is the clean-room Lua 5.4 target of the schema compiler, built only from the four standard documents (`docs/SPEC.md`, `docs/SPEC-TABLES.md`, `docs/PACKET-WIRE-ALGORITHM.md` and `docs/FIXED-FORM-ALGORITHM.md`), gated behind the build tag `schema_leg_lua2` in package `internal/codegen/lua2` (docs/PORT-LUA2.md). The foundation is already carried — `bool` and the bare `uint8..uint64` packet and Form-1 table framing — and all 36 slots are pre-wired as stubs. This slot's four files exist and await this brief.

This slot proves the packet wire; it is one of the self-contained emit + runtime + test + carry-registration units named `p04-floats-compressed`.

## THE STANDARD

docs/PORT-LUA2.md restates the wire contract as steps for the packet and the table forms; where the two disagree the standard is the law and the port page is the bug. For this slot the law is:

- docs/SPEC.md §4.3 (field types and their wire encodings); docs/PACKET-WIRE-ALGORITHM.md §2.5 (compressed float write), §3.4 (compressed float read).
- float32/64: raw IEEE-754 bits; -0 and subnormals bit-exact; NaN and each infinity refused as non_finite_float on read.
- Compressed: steps=ceil(clamp((max-min)/res,1,4294967040)); wire_bits=bits_required(0,steps).
- Write: value checked finite and in [min,max] BEFORE quantizing; scaled rounds to f32 before +0.5; integer=floor(scaled+0.5) clamped to steps (quantization clamp only). No FMA.
- Read: integer>steps refuses; value=(integer/steps)*delta in f32, then +min.

Hardcode no fixture bytes: every golden is read from its corpus file and compared against the emitted unit's output (bytes, bit count, report verdict or pinned text), never re-pinned under an unchanged schema and never spelled out as a constant.

## THE TASK

Wire the `p04-floats-compressed` slot end to end, in the four files named in PATHS:

- `internal/codegen/lua2/slot_p04-floats-compressed.go` — the emitter source; the hook `registerSlot("p04-floats-compressed")` already runs and the slot is unimplemented at base, so this file fills in the construct's emit path.
- `internal/codegen/lua2/runtime/slot_p04-floats-compressed.lua` — the slot's runtime module, emitted beside the unit; currently a stub comment.
- `internal/codegen/lua2/slot_p04-floats-compressed_test.go` — the oracle: `TestSlot_Lua2_P04FloatsCompressed` and `TestSlot_Lua2_P04FloatsCompressedNegativeControl`.
- `compiler/carries_lua2_p04-floats-compressed.go` — calls `registerCarried("lua2", …)` for each SPEC-TABLES.md §2 construct the slot's codec brings online.

Corpus vectors: testdata/wire/compressed_probe.bin/.bits; bench_packet.bin; §6.4 float.txt/double.txt/compressed_float.txt.

Positive round-trip: compile the fixture schema, emit Lua with `Generate`, run it through the `lua2run` harness, and require the bytes, the bit count, the report verdict or the written text to match the standard's oracle.

Refusals: NaN bits; +Inf bits; compressed integer steps+1; off-range finite write.

`NegativeControl`: Write integer steps+1 into a compressed field copy; read must refuse. The guard behind it must turn the test red when removed.

## PUBLIC TEXT

Technical description only. floats and the compressed float: bare floats ride their finite IEEE-754 bits (NaN/infinity refused as non_finite_float), and the compressed float quantizes under the two-rounding rule with no fused multiply-add.

## REPORT

List the edited files in PATHS. Verify DONE-WHEN is green. This brief is one of the 36 rendered slot briefs in docs/briefs/lua2/.
