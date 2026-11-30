# make/lobster2.mk — the LOBSTER2 leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# Scaffolded by `schema new-leg lobster2`. The foundation emitter carries the
# packet bit stream and the form-1 table frame: `make test-lobster2` is its
# fixture. Drop the schema_leg_lobster2 build tag on compiler/target_lobster2.go
# so `schema generate --lang lobster2` joins the builtins.

.PHONY: test-lobster2 update-goldens-lobster2
test-lobster2:
	go test -tags schema_leg_lobster2 ./internal/codegen/lobster2 -count=1
update-goldens-lobster2: ;
build/conformance-lobster2: ;
generated/bench/tables/lobster2/.stamp: ;

TEST_LEGS         += test-lobster2
CONFORMANCE_LEGS  += $(call unless_skipped,lobster2,build/conformance-lobster2)
BENCH_TABLES_LEGS += generated/bench/tables/lobster2/.stamp
GOLDENS_LEGS      += update-goldens-lobster2
