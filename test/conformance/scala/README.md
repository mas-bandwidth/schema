# Scala conformance harness

Source the fleet JDK 21 and Scala SDK environment. From the repository root run `make test-scala-corpus` to check the native runtime against the C++ ProbeBits bytes and logical length, the packet-end vectors, and the table length primitives. The suite reads its fixtures from `testdata/wire/`.

Run `make build/conformance-scala` to build the driver. Invoke `test/conformance/scala/harness-driver <derived-manifest> list` to list supported surfaces or pass `<derived-manifest> <surface> <outdir>` to run one. The foundation advertises an empty list. The shared [driver contract](../README.md) defines the manifest and output formats.

The compiler, embedded runtime fragments, and 36 sprint slots live in `internal/codegen/scala/`. The [port page](../../../docs/PORT-SCALA.md) describes code generation and the named native test gate for each slot.
