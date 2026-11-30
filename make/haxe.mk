# make/haxe.mk — the HAXE leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The leg registers itself at the end of this file.
#
# Scaffolded by `schema new-leg haxe`. The emitter is a packet stub:
# `make test-haxe` is the fixture. Drop the schema_leg_haxe build tag on
# compiler/target_haxe.go so `schema generate --lang haxe` joins
# the builtins.

.PHONY: test-haxe update-goldens-haxe
test-haxe:
	go test ./internal/codegen/haxe -count=1
update-goldens-haxe: ;
build/conformance-haxe: ;
generated/bench/tables/haxe/.stamp: ;

TEST_LEGS         += test-haxe
CONFORMANCE_LEGS  += $(call unless_skipped,haxe,build/conformance-haxe)
BENCH_TABLES_LEGS += generated/bench/tables/haxe/.stamp
GOLDENS_LEGS      += update-goldens-haxe
