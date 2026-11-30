tier: pro
PATHS: internal/codegen/moo2/slot_p04-floats-compressed.go, internal/codegen/moo2/runtime/slot_p04-floats-compressed.moo, internal/codegen/moo2/slot_p04-floats-compressed_test.go, compiler/carries_moo2_p04-floats-compressed.go
NEEDS: none
TEST: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_moo2 -v -count=1 -run "^TestSlot_Moo2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/moo2/'
DONE-WHEN: sh -c '. "$HOME/sdk/env.sh" 2>/dev/null || true; . "$HOME/sdk/java-home.sh" 2>/dev/null || true; go test -tags schema_leg_moo2 -v -count=1 -run "^TestSlot_Moo2_P04FloatsCompressed(|NegativeControl)$" ./internal/codegen/moo2/'
TAGS: lang=moo2 slot=p04-floats-compressed surface=packet wave=secondary

# moo2-p04-floats-compressed

## THE REPOSITORY

mas-bandwidth/schema — the `moo2` code generation target. The target is
registered as `--lang moo2` behind `//go:build schema_leg_moo2`
(compiler/target_moo2.go) and emits Moo 1.3.0 scripts (`.moo`) plus their
runtime from `internal/codegen/moo2` (see docs/PORT-MOO2.md). The generated
scripts are written in Moo 1.3.0, whose language is specified under
`docs/lang/moo/` (README.md, DESIGN.md, DETERMINISM.md, PATCHES.md): read those
four pages before you write any generated codec or any runtime code, and read
docs/PORT-MOO2.md for the target's file layout, naming, storage mapping and
harness.

The foundation (`internal/codegen/moo2/moo2.go` and
`internal/codegen/moo2/runtime.moo`) already carries `bool` and bare
`uint8..uint64` (plus `bits(N)`) on the packet wire, and `bool` plus
`uint8..uint64` scalars on the Form-1 table framing. The four files this card
edits are pre-wired and exist, returning an unimplemented verdict at base. Fill
them in place; do not add, rename or move any file outside the four named in
PATHS.

## THE STANDARD

Follow docs/PORT-MOO2.md for how a slot is built: one emitter half, one runtime
module, one test, one carry declaration, all pre-wired and filled in place. The
wire is the oracle's, not the shape's: implement the encoding exactly as the
algorithm pages state it, and let the shared oracle decide.

Read the oracle fixtures from testdata/ at test time (the `readFixture`
helper); never hardcode fixture bytes into the generated code, the runtime, or
the test. The generated codec and the runtime must be byte-deterministic
(docs/SPEC.md §6.1; docs/PACKET-WIRE-ALGORITHM.md §4), and the arithmetic runs
on Moo's number model — Q48.16 fixed point, no NaN, no infinity inside the VM
(docs/lang/moo/DESIGN.md "Boundary"; docs/lang/moo/DETERMINISM.md item 18) —
never on platform libm.

This slot's spec is docs/SPEC.md §4.3 (float wire rows) and docs/PACKET-WIRE-ALGORITHM.md §2.5 (compressed float, write) and §3.4 (compressed float, read).

The behaviour to implement, and to hold in the oracle:

- float32/64: raw IEEE-754 bits; -0 and subnormals bit-exact; NaN and each infinity refused as non_finite_float on read.
- Compressed: steps=ceil(clamp((max-min)/res,1,4294967040)); wire_bits=bits_required(0,steps).
- Write: value checked finite and in [min,max] BEFORE quantizing; scaled rounds to f32 before +0.5; integer=floor(scaled+0.5) clamped to steps (quantization clamp only). No FMA.
- Read: integer>steps refuses; value=(integer/steps)*delta in f32, then +min.

## THE TASK

Implement the slot end to end.

1. Emitter half — `internal/codegen/moo2/slot_p04-floats-compressed.go`. Replace the
   `registerSlot("p04-floats-compressed", ...)` hook with the `ir.Unit` walk for float32/float64 and compressed-float fields and
   the emission of its `.moo` codec into `Generate`. Refuse every construct
   the slot does not carry, by name, so a unit that uses it answers a named
   refusal rather than a silent skip.
2. Runtime module — `internal/codegen/moo2/runtime/slot_p04-floats-compressed.moo`. Provide
   the Moo 1.3.0 functions the generated codec calls (the finite-float check on the raw IEEE pattern and the two-rounding compressed quantization with folded step constants), emitted
   byte-identically beside every unit, using only Moo 1.3.0's standard
   library and the foundation runtime (`runtime.moo`).
3. Test — `internal/codegen/moo2/slot_p04-floats-compressed_test.go`, behind
   `//go:build schema_leg_moo2`, exposing `TestSlot_Moo2_P04FloatsCompressed` and
   `TestSlot_Moo2_P04FloatsCompressedNegativeControl`. Generate the corpus fixture from the
   declared schema, run it under `moo2run`, and compare the decoded bytes and
   verdict against the oracle.
4. Carry declaration — `compiler/carries_moo2_p04-floats-compressed.go`. Add one
   `registerCarried("moo2", ...)` call naming the constructs this slot carries
   (compiler/carries.go), behind `//go:build schema_leg_moo2`.

Positive round-trip: testdata/wire/compressed_probe.bin/.bits; bench_packet.bin; §6.4 float.txt/double.txt/compressed_float.txt.

Refusals: NaN bits; +Inf bits; compressed integer steps+1; off-range finite write.

NegativeControl: write integer steps+1 into a compressed field copy; the read must refuse.

## PUBLIC TEXT

Floats ride their raw IEEE-754 bits, -0 and subnormals bit-exact; a NaN or an infinity is refused as non_finite_float. Compressed floats quantize with the two-rounding step formula, checked finite and in-range before quantizing, no FMA, and refuse an integer above steps on read.

## REPORT

When the slot is done, report the DONE-WHEN command exiting 0 and list the
edited files in PATHS.
