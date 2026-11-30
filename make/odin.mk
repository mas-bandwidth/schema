# make/odin.mk — the ODIN leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# Scaffolded by `schema new-leg odin`. The emitter is a packet stub:
# `make test-odin` is the fixture. Drop the schema_leg_odin build tag on
# compiler/target_odin.go so `schema generate --lang odin` joins
# the builtins.

.PHONY: test-odin update-goldens-odin
test-odin:
	go test ./internal/codegen/odin -count=1
update-goldens-odin: ;
build/conformance-odin: ;
generated/bench/tables/odin/.stamp: ;

TEST_LEGS         += test-odin
CONFORMANCE_LEGS  += $(call unless_skipped,odin,build/conformance-odin)
BENCH_TABLES_LEGS += generated/bench/tables/odin/.stamp
GOLDENS_LEGS      += update-goldens-odin
