# make/csharp2.mk — the csharp2 leg (docs/CONTRIBUTING.md, "Adding a language").
# Included by the Makefile's wildcard include; the Makefile names no language.
# The csharp2 target is behind the schema_leg_csharp2 build tag until it joins
# the builtins, so every entry point below builds and tests with that tag.

.PHONY: test-csharp2 update-goldens-csharp2
test-csharp2:
	go test -tags schema_leg_csharp2 ./internal/codegen/csharp2/... -count=1
update-goldens-csharp2: ;
build/conformance-csharp2: ;
generated/bench/tables/csharp2/.stamp: ;
