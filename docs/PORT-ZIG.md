# The Zig port

Zig is a packet-wire target in the sense of
docs/PACKET-WIRE-ALGORITHM.md: a packet carries no form byte, no framing,
no terminator and no trailer; knowledge is in the generated code on both
ends. This page records the port's state and the design the feature
cards copy. It fills in as the cards land, the way PORT-LUAU.md records
a finished port.

**The pin.** Zig 0.17.1. A toolchain gate that refuses an unresolved
pin, in the shape of the other legs' gates, is owed.

## What is in the tree (branch `port/zig`)

- `compiler/target_zig.go` (behind `//go:build schema_leg_zig`) and
  `compiler/carries_zig.go` — the generator target and its carries list.
- `internal/codegen/zig/` — the emitter package (packet stub today),
  the `<lang>run` helper (`run.go`), and `runtime/`: `packet.zig` (the
  packet codec), `root.zig` (dispatch over the 36 pre-wired slots),
  and one `slot_<slot>.zig` per feature slot, each refusing at base.
  Beside each runtime slot: `slot_<slot>.go` (emitter hook, refuses via
  `errUnported`) and `slot_<slot>_test.go` (the card's gate, red at base).
- `test/conformance/zig/harness-driver` + `ci.json` — the conformance
  harness entry (kept as `harness-driver` until parity).
- `docs/briefs/zig/` — the 36 feature-card briefs, rendered from
  `docs/briefs/SLOT-DIGESTS.md`.

Verified: the runtime's `zig build test` equivalent (`zig test` on
`internal/codegen/zig/runtime/root.zig`) is green, 42 tests including
every slot's base refusal, and the packet tests cover the algorithm's
refusals.

## What is not yet done

- Carried constructs: every slot is a card (docs/briefs/zig/). The
  generator emits the packet skeleton until slots land.
- The techniques register column in docs/PORTING.md.
- The fixed-form (form 3) surface beyond the f-slot briefs, and the
  table wire beyond the t-slot briefs. Nothing from the table wire
  belongs in the packet codec.
