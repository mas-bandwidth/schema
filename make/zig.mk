# make/zig.mk — the ZIG leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# Scaffolded by `schema new-leg zig`. The emitter is a packet stub:
# `make test-zig` is the fixture. Drop the schema_leg_zig build tag on
# compiler/target_zig.go so `schema generate --lang zig` joins
# the builtins.

.PHONY: test-zig update-goldens-zig
test-zig:
	go test ./internal/codegen/zig -count=1
update-goldens-zig: ;
build/conformance-zig: ;
generated/bench/tables/zig/.stamp: ;

TEST_LEGS         += test-zig
CONFORMANCE_LEGS  += $(call unless_skipped,zig,build/conformance-zig)
BENCH_TABLES_LEGS += generated/bench/tables/zig/.stamp
GOLDENS_LEGS      += update-goldens-zig
