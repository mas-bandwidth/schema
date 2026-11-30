.PHONY: foundation slots corpus
foundation:
	go test -tags schema_leg_scala -count=1 -skip '^TestSlot_' ./internal/codegen/scala/...
slots:
	go test -tags schema_leg_scala -count=1 -run '^TestSlot_' ./internal/codegen/scala/
corpus:
	test/conformance/scala/test.sh
