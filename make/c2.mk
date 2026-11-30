# make/c2.mk — the c2 leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The c2 target lives behind the schema_leg_c2 build tag until it joins the
# builtins.

.PHONY: test-c2 update-goldens-c2
test-c2:
	go test -tags schema_leg_c2 ./internal/codegen/c2 -count=1
update-goldens-c2: ;
build/conformance-c2: ;
generated/bench/tables/c2/.stamp: ;

TEST_LEGS         += test-c2
CONFORMANCE_LEGS  += $(call unless_skipped,c2,build/conformance-c2)
BENCH_TABLES_LEGS += generated/bench/tables/c2/.stamp
GOLDENS_LEGS      += update-goldens-c2
