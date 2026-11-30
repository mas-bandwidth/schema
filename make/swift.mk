# make/swift.mk — the SWIFT leg (docs/CONTRIBUTING.md, "Adding a language";
# docs/PORT-SWIFT.md is the port's design).
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# Scaffolded by `schema new-leg swift`. The emitter is the packet/table
# foundation shell: `make test-swift` runs its Go tests — the runtime oracle
# against the committed wire pins and the generated package's build — under
# the pinned toolchain on PATH. Drop the schema_leg_swift build tag on
# compiler/target_swift.go so `schema generate --lang swift` joins the
# builtins.

.PHONY: test-swift update-goldens-swift
test-swift:
	go test ./internal/codegen/swift/... -count=1
update-goldens-swift: ;
build/conformance-swift: ;
generated/bench/tables/swift/.stamp: ;

TEST_LEGS         += test-swift
CONFORMANCE_LEGS  += $(call unless_skipped,swift,build/conformance-swift)
BENCH_TABLES_LEGS += generated/bench/tables/swift/.stamp
GOLDENS_LEGS      += update-goldens-swift
