# make/moo2.mk — the MOO2 leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# The moo2 emitter is the clean-room packet + Form-1/Form-3 foundation; the
# schema_leg_moo2 build tag keeps the target out of the builtins until the
# packet surface has claims in compiler/*_test.go.

.PHONY: test-moo2 update-goldens-moo2
test-moo2:
	go test -tags schema_leg_moo2 ./internal/codegen/moo2/... -count=1
update-goldens-moo2: ;
build/conformance-moo2: ;
generated/bench/tables/moo2/.stamp: ;

TEST_LEGS         += test-moo2
CONFORMANCE_LEGS  += $(call unless_skipped,moo2,build/conformance-moo2)
BENCH_TABLES_LEGS += generated/bench/tables/moo2/.stamp
GOLDENS_LEGS      += update-goldens-moo2
