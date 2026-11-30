# make/js2.mk — the js2 leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# js2 is gated behind the schema_leg_js2 build tag: its reserved words, its
# target and its emitter all carry the tag, so the leg's tests build with it.

.PHONY: test-js2 update-goldens-js2
test-js2:
	go test -tags schema_leg_js2 ./internal/codegen/js2 -count=1
update-goldens-js2: ;
build/conformance-js2: ;
generated/bench/tables/js2/.stamp: ;

TEST_LEGS         += test-js2
CONFORMANCE_LEGS  += $(call unless_skipped,js2,build/conformance-js2)
BENCH_TABLES_LEGS += generated/bench/tables/js2/.stamp
GOLDENS_LEGS      += update-goldens-js2
