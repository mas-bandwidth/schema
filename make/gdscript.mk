# make/gdscript.mk — the GDSCRIPT leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# Scaffolded by `schema new-leg gdscript`. The emitter is a packet stub:
# `make test-gdscript` is the fixture. Drop the schema_leg_gdscript build tag on
# compiler/target_gdscript.go so `schema generate --lang gdscript` joins
# the builtins.

.PHONY: test-gdscript update-goldens-gdscript
test-gdscript:
	go test ./internal/codegen/gdscript -count=1
update-goldens-gdscript: ;
build/conformance-gdscript: ;
generated/bench/tables/gdscript/.stamp: ;

TEST_LEGS         += test-gdscript
CONFORMANCE_LEGS  += $(call unless_skipped,gdscript,build/conformance-gdscript)
BENCH_TABLES_LEGS += generated/bench/tables/gdscript/.stamp
GOLDENS_LEGS      += update-goldens-gdscript
