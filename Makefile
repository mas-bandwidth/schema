.PHONY: foundation slots corpus
foundation:
	go test -tags schema_leg_kotlin -count=1 -skip '^TestSlot_' ./internal/codegen/kotlin/...
slots:
	go test -tags schema_leg_kotlin -count=1 -run '^TestSlot_' ./internal/codegen/kotlin/
corpus:
	test/conformance/kotlin/test.sh
