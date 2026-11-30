// Scaffold/P02.fs — the test-only p02-int-bits stand-in (docs/PORT-FSHARP.md,
// REMAINING 1(a)): the packet scalars — bits(N), bool, the bare integers and
// reserved(N) — ride the CORE runtime alone (Writer.Bits/Bool/Int,
// Reader.Bits/Bool/Int), so there is nothing to install. The scaffold exists so
// `--scaffold p02` names a real selection: a slot gate that stands on the p02
// scalars passes it, and nothing is added to the Dispatch.
module Schema.FSharp.Scaffold.P02

open Schema.Runtime
open Schema.FSharp.Harness

[<Scaffold>]
type P02() =
    inherit Scaffold()
    override _.Name = "p02"
    override _.Install(_: Dispatch) = ()
