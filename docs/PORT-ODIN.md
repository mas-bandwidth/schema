# The Odin port

Odin is a packet-wire target in the sense of
docs/PACKET-WIRE-ALGORITHM.md: a packet carries no form byte, no framing,
no terminator and no trailer; knowledge is in the generated code on both
ends. This page records the port's state and the design the feature
cards copy. It fills in as the cards land, the way PORT-LUAU.md records
a finished port.

**The pin.** Odin dev-2026-11 (nightly). A toolchain gate that refuses
an unresolved pin, in the shape of the other legs' gates, is owed.

## What is in the tree (branch `port/odin`)

- `compiler/target_odin.go` (behind `//go:build schema_leg_odin`) and
  `compiler/carries_odin.go` — the generator target and its carries list.
- `internal/codegen/odin/` — the emitter package (packet stub today),
  the `<lang>run` helper (`run.go`), and `runtime/` (package
  `schema_runtime`): `packet.odin` (the packet codec), `root.odin`
  (dispatch surface), and one `slot_<slot>.odin` per feature slot,
  each returning `.Refused` at base. Beside each runtime slot:
  `slot_<slot>.go` (emitter hook, refuses via `errUnported`) and
  `slot_<slot>_test.go` (the card's gate, red at base).
- `test/conformance/odin/harness-driver` + `ci.json` — the conformance
  harness entry (kept as `harness-driver` until parity).
- `docs/briefs/odin/` — the 36 feature-card briefs, rendered from
  `docs/briefs/SLOT-DIGESTS.md`.

Verified: `odin test internal/codegen/odin/runtime` is green (packet
tests: bit packing, ranged/degenerate/align/string, floats and
compressed float), and the packet codec's refusals match the
algorithm page.

## What is not yet done

- Carried constructs: every slot is a card (docs/briefs/odin/). The
  generator emits the packet skeleton until slots land.
- The techniques register column in docs/PORTING.md.
- The fixed-form (form 3) surface beyond the f-slot briefs, and the
  table wire beyond the t-slot briefs. Nothing from the table wire
  belongs in the packet codec.
