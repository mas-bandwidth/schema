# make/python2.mk — the PYTHON2 leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# The foundation surface lives behind the schema_leg_python2 build tag: the
# target and its oracle suite build and run only when the tag is set.

.PHONY: test-python2 update-goldens-python2
test-python2:
	go test -tags schema_leg_python2 ./internal/codegen/python2 -count=1
update-goldens-python2: ;
build/conformance-python2: ;
generated/bench/tables/python2/.stamp: ;

TEST_LEGS         += test-python2
CONFORMANCE_LEGS  += $(call unless_skipped,python2,build/conformance-python2)
BENCH_TABLES_LEGS += generated/bench/tables/python2/.stamp
GOLDENS_LEGS      += update-goldens-python2
