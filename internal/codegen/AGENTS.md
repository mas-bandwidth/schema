# AGENTS.md — generated map of internal/codegen/

Do not edit. `make map` regenerates this file. Root: [AGENTS.md](../../AGENTS.md). Rules: [CONTRIBUTING.md](../../docs/CONTRIBUTING.md).

| dir | purpose | guard | command |
| --- | --- | --- | --- |
| `c/` | C packet emitter | `go test ./internal/codegen/c` | `go test ./internal/codegen/c` |
| `ccommon/` | C/C++ shared emit bits | `go test ./internal/codegen/c` | `go test ./internal/codegen/c` |
| `cfmt/` | C house layout pass | `make tables-c-clean` | `go test ./internal/codegen/cfmt` |
| `cpp/` | C++ packet emitter (reference) | `go test ./internal/codegen/cpp` | `go test ./internal/codegen/cpp` |
| `cpptable/` | C++ table emitter (reference) | `go test ./internal/codegen/cpptable` | `go test ./internal/codegen/cpptable` |
| `cqualify/` | C package qualification | `go test ./internal/codegen/cqualify` | `go test ./internal/codegen/cqualify` |
| `csharp/` | C# packet emitter | `go test ./internal/codegen/csharp` | `go test ./internal/codegen/csharp` |
| `cstable/` | C# table emitter | `go test ./internal/codegen/cstable` | `go test ./internal/codegen/cstable` |
| `ctable/` | C table emitter | `go test ./internal/codegen/ctable` | `go test ./internal/codegen/ctable` |
| `dart/` | Dart packet emitter | `go test ./internal/codegen/dart` | `go test ./internal/codegen/dart` |
| `darttable/` | Dart table emitter | `go test ./internal/codegen/darttable` | `go test ./internal/codegen/darttable` |
| `elixir/` | Elixir packet emitter | `go test ./internal/codegen/elixirtable` | `go test ./internal/codegen/elixirtable` |
| `elixirtable/` | Elixir table emitter | `go test ./internal/codegen/elixirtable` | `go test ./internal/codegen/elixirtable` |
| `genheader/` | generated-header URL line, shared by every emitter | `go test ./compiler -run TestGeneratedHeader` | `go test ./compiler -run TestGeneratedHeader` |
| `golang/` | Go packet emitter | `go test ./internal/codegen/golang` | `go test ./internal/codegen/golang` |
| `goose/` | Goose type emitter (docs/PORT-GOOSE.md) | `go test ./internal/codegen/goose` | `go test ./internal/codegen/goose/...` |
| `goosetable/` | Goose table emitter (docs/PORT-GOOSE.md) | `go test ./internal/codegen/goosetable` | `go test ./internal/codegen/goosetable` |
| `gotable/` | Go table emitter | `go test ./internal/codegen/gotable` | `go test ./internal/codegen/gotable` |
| `java/` | Java packet emitter | `go test ./internal/codegen/java` | `go test ./internal/codegen/java` |
| `javatable/` | Java table emitter | `go test ./internal/codegen/javatable` | `go test ./internal/codegen/javatable` |
| `js/` | JS packet emitter | `go test ./internal/codegen/js` | `go test ./internal/codegen/js` |
| `jstable/` | JS table emitter | `go test ./internal/codegen/jstable` | `go test ./internal/codegen/jstable` |
| `lobster/` | Lobster type emitter and packet wire (docs/PORT-LOBSTER.md) | `make test-lobster` | `go test ./internal/codegen/lobster/...` |
| `lobstertable/` | Lobster table emitter (docs/PORT-LOBSTER.md) | `make test-lobster` | `go test ./internal/codegen/lobstertable` |
| `lua/` | Lua packet emitter (docs/PORT-LUA.md) | `make test-lua` | `go test ./internal/codegen/lua` |
| `luatable/` | Lua table emitter (docs/PORT-LUA.md) | `make test-lua` | `go test ./internal/codegen/luatable` |
| `luau/` | Luau type emitter (docs/PORT-LUAU.md) | `go test ./internal/codegen/luau` | `go test ./internal/codegen/luau/...` |
| `luautable/` | Luau table emitter (docs/PORT-LUAU.md) | `go test ./internal/codegen/luautable` | `go test ./internal/codegen/luautable` |
| `moo/` | moo packet emitter | `make test-moo` | `make test-moo` |
| `mootable/` | moo table emitter | `make test-moo-tables` | `make test-moo-tables` |
| `python/` | Python emitter and runtime (docs/PORT-PYTHON.md) | `make test-python` | `make test-python` |
| `pythontable/` | Python table emitter (docs/PORT-PYTHON.md) | `go test ./internal/codegen/pythontable` | `make test-python` |
| `ruby/` | Ruby emitter and runtime (docs/PORT-RUBY.md) | `make test-ruby` | `make test-ruby` |
| `rubytable/` | Ruby table emitter and runtime (docs/PORT-RUBY.md) | `go test ./internal/codegen/rubytable` | `make test-ruby` |
| `rust/` | Rust packet emitter | `go test ./internal/codegen/rust` | `go test ./internal/codegen/rust` |
| `rusttable/` | Rust table emitter | `go test ./internal/codegen/rusttable` | `go test ./internal/codegen/rusttable` |
| `squirrel/` | Squirrel packet emitter | `go test ./internal/codegen/squirrel` | `go test ./internal/codegen/squirrel` |
| `squirreltable/` | Squirrel table emitter | `go test ./internal/codegen/squirreltable` | `go test ./internal/codegen/squirreltable` |
| `swift/` | Swift emitter and runtime (docs/PORT-SWIFT.md) | `go test -tags schema_leg_swift ./internal/codegen/swift/...` | `go test -tags schema_leg_swift ./internal/codegen/swift/...` |
| `unity/` | Unity C# packet emitter (docs/UNITY.md) | `go test ./internal/codegen/unity` | `go test ./internal/codegen/unity` |
| `unitytable/` | Unity C# table emitter (docs/UNITY.md) | `go test ./compiler -run TestUnityTable` | `make unity-tables` |
