# Kotlin conformance harness

Source the fleet JDK 21 and Kotlin SDK environment. From the repository root run `make test-kotlin-corpus` to check the native runtime against the C++ ProbeBits bytes and logical length, the packet-end vectors, and the table length primitives. The suite reads its fixtures from `testdata/wire/`.

Run `make build/conformance-kotlin` to build the driver. Invoke `test/conformance/kotlin/harness-driver <derived-manifest> list` to list supported surfaces or pass `<derived-manifest> <surface> <outdir>` to run one. The foundation advertises an empty list. The shared [driver contract](../README.md) defines the manifest and output formats.

The compiler, embedded runtime fragments, and 36 sprint slots live in `internal/codegen/kotlin/`. The [port page](../../../docs/PORT-KOTLIN.md) describes code generation and the named native test gate for each slot.
