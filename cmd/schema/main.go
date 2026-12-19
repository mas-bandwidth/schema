// The schema compiler CLI (SPEC §7).
//
//	schema check      [dir|files...|saved-file]      parse + typecheck; a saved file answers what it is by its leading bytes (§3)
//	schema generate   --lang cpp --out <dir> [dir]   emit generated code
//	schema testgen    [--lang go|lua|squirrel] [--out generated] [--verbose] [dir|files...]  emit the round-trip and damage tests of every table
//	schema id         [dir|files...]                 print the protocol id
//	schema projection [dir|files...]                 print the wire shape the id hashes
//	schema build-version [--facts] [dir|files...]    print the build version, or the cook projection it hashes
//	schema tables-baseline [--update --reason "..."]  print or move the tables baseline
//	schema lock       [--print] [dir|files...]       write the fixed tables' append-only lock
//	schema fmt        [dir|files...]                 canonicalize schema files in place — the ONLY command that writes one
//	schema pack       --root T --out F <dir>         a directory tree becomes one table's wire bytes
//	schema unpack     --root T --in  F <dir>         the wire bytes become the tree again
//	schema cook       --root T --in F --out C        the wire becomes the cooked form (§7)
//	schema cook-check <file.cook>                    validate an untrusted cook, offline
//	schema uncook     --root T --in C --out F        the cook becomes the wire again
//	schema version                                   print the build identity
//	schema new-leg    <lang> [--root .] [--verbose]  write a language-leg skeleton
//	schema pin        <version> <dir>... [--mixed-ok]  move every go:generate pin to <version>
//	schema help       [ai]                           the command list, or the guidance block for AI assistants
//
// Every command here is a few lines over the public API in
// github.com/mas-bandwidth/schema/v3/compiler: this binary holds the CLI's
// policy — which flags exist, what gets printed, what the exit code is, where
// the bytes land — and none of the compiler. Anything it can do, an embedder
// can do.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/mas-bandwidth/schema/v3/compiler"
	"github.com/mas-bandwidth/schema/v3/internal/atomicfile"
	"github.com/mas-bandwidth/schema/v3/ir"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	// The CLI's load policy: `fmt` is the ONLY command that writes a schema
	// file. Every other command reads the unit as it sits on disk and leaves
	// it byte for byte alone, so a read-only checkout, a sandboxed build, a
	// concurrent generation and an editor integration all work, and a command
	// that answers a question never edits the source it answered about.
	// Formatting changes no answer — the unit a canonical file declares is the
	// unit its unformatted twin declares, and the protocol id depends only on
	// the wire shape (SPEC §3.1) — so nothing here needs the repair to be on
	// disk. Success is silent; --verbose announces the files a command emitted,
	// and errors always reach stderr.
	c := compiler.New()
	verbose := false // set by each subcommand's --verbose flag before any file is loaded
	// Warnings are never quiet and never gated on --verbose: a warning nobody
	// reads is a warning that does not exist. Today they come from the tables
	// baseline's warn class (docs/SPEC-TABLES.md §18.2).
	c.OnWarn = func(msg string) { fmt.Fprintln(os.Stderr, "warning: "+msg) }

	switch os.Args[1] {
	// Accept every spelling a newcomer will try. `--version` costs nothing to
	// support and its absence reads as a broken tool.
	case "version", "--version", "-version", "-v":
		fmt.Println(compiler.UserAgent())
	case "help", "--help", "-help", "-h":
		// `schema help` is the command list; `schema help <topic>` prints one
		// topic to stdout, where a user redirects it into a file.
		if len(os.Args) > 2 {
			if err := helpTopic(os.Stdout, os.Args[2]); err != nil {
				fmt.Fprintln(os.Stderr, "schema: "+err.Error())
				os.Exit(2)
			}
			return
		}
		usage()
	case "check":
		fs := flag.NewFlagSet("check", flag.ExitOnError)
		fs.BoolVar(&verbose, "verbose", false, "report the package and protocol id on success")
		// §3.4'S RECORD SIZE GATE, and it is OFF by default. Two bounds are
		// always on and need no flag: a fixed table warns past 4096 bytes of
		// record body, and past 65536 it does not carry the fixed form at all
		// because no conforming reader decodes a record that size. This flag
		// is the third, a project's own POLICY: set it and a fixed table past
		// it does not compile, which is how a team makes *"effectively, fixed
		// tables should only be used for small things"* a gate rather than
		// advice. It is not a wire fact and moves neither of the other two.
		limit := fs.Int64("fixed-record-limit", 0, "refuse any FIXED table whose record body exceeds this many `bytes` (0 = no refusal; §3.4 warns at 4096 and drops the form at 65536 regardless)")
		_ = fs.Parse(os.Args[2:]) // ExitOnError: Parse never returns an error
		c.FixedRecordLimit = *limit
		c.TablesBaseline = true
		c.SchemaLock = true
		// WHAT THE LEADING BYTES SAY, FIRST (docs/SPEC-TABLES.md §3, "THE
		// FIRST BYTE"). A file handed to `check` is answered by its format
		// before anything else is said about it, on one line: `FORM <n>
		// <name>` for a form, which begins with its form byte; `COOK` or
		// `BLOCK FORM` with the byte order for an accelerator, which begins
		// with its magic; and beside each the command that validates it. Any
		// other first byte is a refusal that names the byte and lists what is
		// recognised. A tool that read a file and never told you which of the
		// five arms it was would be hiding the one fact the rest of the read
		// depends on.
		args, wires, err := splitWireFiles(fs.Args())
		if err != nil {
			fail(err)
		}
		// A REFUSED BYTE IS A FAILING CHECK: the exit is nonzero once the
		// unit, if one was named too, has had its own answer.
		lines, wireRefused := wireFormLines(wires)
		for _, l := range lines {
			fmt.Println(l)
		}
		// A CHECK OVER FILES ALONE IS FINISHED: there is no unit to compile,
		// and defaulting to the working directory would compile something the
		// caller never named.
		if len(wires) > 0 && len(args) == 0 {
			if wireRefused {
				os.Exit(1)
			}
			return
		}
		paths, err := compiler.GatherPaths(args)
		if err != nil {
			fail(err)
		}
		unit, err := c.Load(paths)
		if err != nil {
			fail(err)
		}
		// THE NO-BASELINE NOTICE (docs/SPEC-TABLES.md §18.1). The baseline is
		// opt-in, so a unit that declares tables and never committed one is
		// unguarded against every edit §4.1 marks silent — and nothing else in
		// the tool would ever mention it. One line, on stderr, and the exit
		// code is untouched: it is a nudge, not a gate, and committing a
		// baseline silences it.
		if notice := compiler.TablesBaselineNudge(unit, paths); notice != "" {
			fmt.Fprintln(os.Stderr, "notice: "+notice)
		}
		if verbose {
			fmt.Printf("ok: package %s, protocol id 0x%016x\n", unit.Package, unit.ProtocolId)
		}
		if wireRefused {
			os.Exit(1)
		}
	case "id":
		unit := loadUnit(c, os.Args[2:])
		fmt.Printf("0x%016x\n", unit.ProtocolId)
	case "projection":
		// What the protocol id actually hashes. Printable on purpose: a
		// wire-affecting fact missing from this text is a fact the id ignores,
		// and that is a review question, not an implementation detail.
		unit := loadUnit(c, os.Args[2:])
		fmt.Print(ir.WireProjection(unit))
	case "build-version":
		// THE BUILD VERSION (docs/SPEC-TABLES.md §20.7): everything cooked or
		// blocked is keyed by it, and the store's tuple is (asset hash, build
		// version). --facts prints the COOK PROJECTION it hashes, in the
		// tradition of `schema projection`: the facts are printable, readable
		// and diffable, or a fact missing from them is invisible.
		fs := flag.NewFlagSet("build-version", flag.ExitOnError)
		facts := fs.Bool("facts", false, "print the cook projection the build version hashes")
		_ = fs.Parse(os.Args[2:]) // ExitOnError: Parse never returns an error
		unit := loadUnit(c, fs.Args())
		if *facts {
			fmt.Print(ir.CookProjection(unit))
			break
		}
		fmt.Printf("0x%016x\n", ir.BuildVersion(unit))
	case "tables-baseline":
		// The TABLES BASELINE (docs/SPEC-TABLES.md §18). Printing is the default:
		// the same canonical projection the committed file holds, so a
		// pipeline can diff without writing anything. --update moves the file
		// and records WHY in its history — and never without --reason,
		// because an intentional break that nobody declared is the failure
		// this file exists to prevent.
		//
		// Neither mode runs the baseline check on load: --update is the tool
		// for moving a baseline the check is refusing, and it cannot be
		// blocked by the refusal it exists to resolve.
		fs := flag.NewFlagSet("tables-baseline", flag.ExitOnError)
		update := fs.Bool("update", false, "rewrite the unit's tables.baseline and record the move in its history")
		reason := fs.String("reason", "", "why the baseline moves — mandatory with --update, and written into the file's history")
		fs.BoolVar(&verbose, "verbose", false, "name the file written")
		_ = fs.Parse(os.Args[2:]) // ExitOnError: Parse never returns an error
		paths, err := compiler.GatherPaths(fs.Args())
		if err != nil {
			fail(err)
		}
		u, err := c.Load(paths)
		if err != nil {
			fail(err)
		}
		if !*update {
			if *reason != "" {
				fatalf("--reason belongs with --update: it records why a baseline MOVED")
			}
			fmt.Print(compiler.TablesBaselineText(u))
			break
		}
		path, rewrote, err := compiler.UpdateTablesBaseline(u, paths, *reason)
		if err != nil {
			fail(err)
		}
		if verbose {
			if rewrote {
				fmt.Printf("wrote %s\n", path)
			} else {
				fmt.Printf("%s is already current\n", path)
			}
		}
	case "lock":
		// THE SCHEMA LOCK (docs/SPEC-TABLES.md §2.10). Fixed tables evolve
		// APPEND-ONLY, and this is the file that holds the compiler to it.
		// WRITING IS THE DEFAULT here, where `tables-baseline` prints by
		// default, because the two commands do different things: moving a
		// baseline DECLARES a break and wants a reason, while writing a lock
		// declares nothing — every write this command accepts is an append,
		// and it refuses to write anything else.
		//
		// It does NOT run the lock check on load: this is the tool for
		// extending a lock, and the extension is exactly what the check
		// refuses — a lock the declaration has moved past is stale, and this
		// is the command that makes it current.
		fs := flag.NewFlagSet("lock", flag.ExitOnError)
		print := fs.Bool("print", false, "print the lock this unit would write, and write nothing")
		retire := fs.String("retire", "", "retire a locked layout (`Table@0x<hash>`) or a whole locked table (`Table`) — the lock's one non-append edit: nothing is removed, the entry or the block stays with its reason, and a retired table's declaration may then be dropped (docs/FIXED-FORM-BILL-READS-BACKWARD.md §11.4, §11.5)")
		reason := fs.String("reason", "", "the sentence that goes in the file beside a `--retire` mark, read years later by whoever asks why")
		writer := fs.String("writer", "", "capture trusted historical writer metadata for one locked Table@0x<hash>")
		from := fs.String("from", "", "historical schema unit for --writer; provenance is the caller's responsibility")
		legacyLayoutOnly := fs.Bool("legacy-layout-only", false, "explicitly trust --from source for an old layout-only key whose empty digest did not bind constraints")
		fs.BoolVar(&verbose, "verbose", false, "name the file written")
		_ = fs.Parse(os.Args[2:]) // ExitOnError: Parse never returns an error
		if (*writer != "" || *from != "" || *legacyLayoutOnly) && (*writer == "" || *from == "" || *retire != "" || *reason != "" || *print) {
			fail(fmt.Errorf("--writer and --from are paired and cannot combine with --print, --retire or --reason"))
		}
		paths, err := compiler.GatherPaths(fs.Args())
		if err != nil {
			fail(err)
		}
		u, err := c.Load(paths)
		if err != nil {
			fail(err)
		}
		if *writer != "" {
			oldPaths, err := compiler.GatherPaths([]string{*from})
			if err != nil {
				fail(err)
			}
			old, err := compiler.New().Load(oldPaths)
			if err != nil {
				fail(err)
			}
			path, rewrote, err := compiler.ImportSchemaLockWriterWithOptions(u, paths, *writer, old, compiler.SchemaLockWriterImportOptions{LegacyLayoutOnly: *legacyLayoutOnly})
			if err != nil {
				fail(err)
			}
			if verbose {
				if rewrote {
					fmt.Printf("captured writer metadata in %s\n", path)
				} else {
					fmt.Printf("%s already carries this writer metadata\n", path)
				}
			}
			break
		}
		if *print {
			fmt.Print(compiler.SchemaLockText(u))
			break
		}
		if *retire != "" {
			// THE ONE NON-APPEND EDIT (bill §11.4, §11.5), and it is a verb of
			// this command because the file has one writer.
			path, rewrote, err := compiler.RetireSchemaLock(u, paths, *retire, *reason)
			if err != nil {
				fail(err)
			}
			if verbose {
				if rewrote {
					fmt.Printf("retired %s in %s\n", *retire, path)
				} else {
					fmt.Printf("%s is already retired in %s\n", *retire, path)
				}
			}
			break
		}
		if *reason != "" {
			fail(fmt.Errorf("--reason belongs to --retire: every other write this command takes is an append, and an append declares nothing (docs/SPEC-TABLES.md §2.10)"))
		}
		path, rewrote, err := compiler.UpdateSchemaLock(u, paths)
		if err != nil {
			fail(err)
		}
		// THE LINEAGE'S OWN ADVISORY (docs/FIXED-FORM-BILL-READS-BACKWARD.md
		// §11.6), said where the person who moved the file sees it.
		for _, w := range compiler.SchemaLockWarnings(paths) {
			fmt.Fprintln(os.Stderr, "warning: "+w)
		}
		if verbose {
			if rewrote {
				fmt.Printf("wrote %s\n", path)
			} else {
				fmt.Printf("%s is already current\n", path)
			}
		}
	case "fmt":
		// THE ONE WRITER (SPEC §7.4). Every other command reads the unit and
		// leaves it alone, so canonicalizing a tree is this command's job and
		// nobody else's: editors, pre-commit hooks and `make fmt` run it, and a
		// pipeline that wants the repair asks for it here.
		fs := flag.NewFlagSet("fmt", flag.ExitOnError)
		fs.BoolVar(&verbose, "verbose", false, "list the files rewritten")
		migrate := fs.Bool("migrate", false, "one-shot migration: additionally accept the retired spellings ([ ... ] attribute blocks, [<= N] bounds) and rewrite them to the current grammar (SPEC §7.4)")
		_ = fs.Parse(os.Args[2:]) // ExitOnError: Parse never returns an error
		paths, err := compiler.GatherPaths(fs.Args())
		if err != nil {
			fail(err)
		}
		// one request: every source formats before any is written, and the
		// ones that change land together or not at all
		rewrote, err := formatSources(atomicfile.OS(), paths, *migrate)
		if err != nil {
			fail(err)
		}
		if verbose {
			for _, p := range rewrote {
				fmt.Printf("formatted %s\n", p)
			}
		}
	case "generate":
		fs := flag.NewFlagSet("generate", flag.ExitOnError)
		lang := fs.String("lang", "cpp", "target language ("+strings.Join(c.Targets(), ", ")+")")
		out := fs.String("out", "generated", "output directory")
		surface := fs.String("surface", "", "for --lang go or python: the table surfaces to emit, comma-separated from wire,fixed,json,cook,block,view,message,retain (default: all; SPEC-TABLES.md §8.8)")
		runtime := fs.String("runtime", "", "for --lang go: the table runtime, shared (default) or standalone (SPEC-TABLES.md §8.4)")
		cBounds := fs.String("c-bounds", "", "for --lang c, the `mode` of a packet WRITE of an integer field (int128 included) outside its declared range: assert (the default: a serialize_assert, gone under NDEBUG; SPEC §5) or refuse (in every build: serialize_write_fail latches the stream and the write returns 0, before any bit of the struct when the field is a direct scalar)")
		fs.BoolVar(&verbose, "verbose", false, "list the files emitted")
		limit := fs.Int64("fixed-record-limit", 0, "refuse any FIXED table whose record body exceeds this many `bytes` (0 = no refusal; §3.4 warns at 4096 and drops the form at 65536 regardless)")
		_ = fs.Parse(os.Args[2:]) // ExitOnError: Parse never returns an error
		surfaceSet := false
		runtimeSet := false
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "surface" {
				surfaceSet = true
			}
			if f.Name == "runtime" {
				runtimeSet = true
			}
		})
		if err := refuseSurfaceForTarget(surfaceSet, *lang); err != nil {
			fail(err)
		}
		if err := refuseRuntimeForTarget(runtimeSet, *runtime, *lang); err != nil {
			fail(err)
		}
		c.FixedRecordLimit = *limit
		c.TablesBaseline = true
		c.SchemaLock = true
		unit := loadUnit(c, fs.Args())
		opts := compiler.Options{"runtime": *runtime, "surface": *surface}
		if *cBounds != "" {
			if *lang != "c" {
				fatalf("--c-bounds is a C target option; --lang is %s", *lang)
			}
			opts["c-bounds"] = *cBounds
		}
		files, err := c.Generate(unit, *lang, opts)
		if err != nil {
			fail(err)
		}
		if err := os.MkdirAll(*out, 0o755); err != nil {
			fatalf("%v", err)
		}
		// A default go generate removes stale surface files it wrote on an
		// earlier run and no longer emits (SPEC-TABLES.md §8.8): only for
		// --lang go, and never when --surface is present.
		removeStale := *lang == "go" && !surfaceSet
		var schemaBases []string
		if removeStale {
			for _, f := range unit.Files {
				schemaBases = append(schemaBases, f.Base)
			}
		}
		if err := refuseGeneratedOverSources("generate", *out, files, fs.Args()); err != nil {
			fatalf("%v", err)
		}
		if err := writeGenerated(*out, files, *lang, removeStale, unit.Package, schemaBases, verbose); err != nil {
			fail(err)
		}
	case "testgen":
		// THE GENERATED TESTS (docs/SPEC-TABLES.md §16.11): one
		// <Base>Table_gen_test.go per unit file, beside what generate wrote.
		// The unit is loaded as generate loads it, so the tests are of the
		// same tables.
		fs := flag.NewFlagSet("testgen", flag.ExitOnError)
		lang := fs.String("lang", "go", "target language (go, lua or squirrel: every other target refuses testgen by name)")
		out := fs.String("out", "generated", "output directory: the directory generate wrote")
		fs.BoolVar(&verbose, "verbose", false, "list the files emitted")
		_ = fs.Parse(os.Args[2:]) // ExitOnError: Parse never returns an error
		c.TablesBaseline = true
		c.SchemaLock = true
		unit := loadUnit(c, fs.Args())
		files, err := c.Testgen(unit, *lang)
		if err != nil {
			fail(err)
		}
		if err := os.MkdirAll(*out, 0o755); err != nil {
			fatalf("%v", err)
		}
		if err := refuseGeneratedOverSources("testgen", *out, files, fs.Args()); err != nil {
			fatalf("%v", err)
		}
		if err := writeGenerated(*out, files, *lang, false, unit.Package, nil, verbose); err != nil {
			fail(err)
		}
	case "pack":
		// docs/SPEC-TABLES.md §17: the tree IS the table, the text in it is §16's,
		// and the output is §3's — no envelope of schema's own.
		fs := flag.NewFlagSet("pack", flag.ExitOnError)
		root := fs.String("root", "", "the root `table` the tree mirrors")
		out := fs.String("out", "", "file to write the root's wire bytes to; one run writes to an output at a time")
		// THE MESSAGE FORM (docs/SPEC-TABLES.md §3.3): the same tree and the
		// same text, written as the form byte and the root body alone. Its ids
		// live in the CONNECTION's announced table, so `--announce <file>`
		// writes that announcement beside the message — a receiver that has
		// not read one holds no table and refuses every message on the wire.
		message := fs.Bool("message", false, "write the `message` form (docs/SPEC-TABLES.md §3.3) instead of the variable form")
		announce := fs.String("announce", "", "with --message, also write the unit's announcement to this `file`; it and --out land together or not at all when one run writes to them")
		// THE PRIMITIVE IS A BATCH (docs/SPEC-TABLES.md §3.3): a number of
		// messages in one buffer, one count and one bit stream. --root and its
		// tree are the first message; each --batch names another, in order.
		var batch messageTrees
		fs.Var(&batch, "batch", "with --message, another message of the batch, as `Table=tree-dir` (repeatable)")
		fs.BoolVar(&verbose, "verbose", false, "print the read report even when it is silent, and name what the walk passed over")
		_ = fs.Parse(os.Args[2:]) // ExitOnError: Parse never returns an error
		dir, rest := packTree("pack", fs.Args())
		if *root == "" || *out == "" {
			fatalf("pack needs --root <Table> and --out <file>")
		}
		if *announce != "" && !*message {
			fatalf("--announce is the message form's own: pass --message beside it (docs/SPEC-TABLES.md §3.3)")
		}
		if len(batch) > 0 && !*message {
			fatalf("--batch is the message form's own: pass --message beside it (docs/SPEC-TABLES.md §3.3)")
		}
		outs := []outputPath{{"--out", *out}}
		if *announce != "" {
			outs = []outputPath{{"--announce", *announce}, {"--out", *out}}
		}
		// the tree, every --batch tree and every schema source are what this
		// run reads: no output may land on or in them
		ins := []outputPath{{"the tree argument", dir}}
		for _, m := range batch {
			ins = append(ins, outputPath{"--batch", m.Dir})
		}
		ins = append(ins, sourceInputs(rest)...)
		if err := refuseOutputsIntoInputs("pack", outs, ins); err != nil {
			fatalf("%v", err)
		}
		unit := loadUnit(c, rest)
		var bytes []byte
		var skipped []string
		var report compiler.TableReport
		var err error
		if *message {
			bytes, skipped, report, err = c.PackMessages(unit, append([]compiler.MessageTree{{Root: *root, Dir: dir}}, batch...))
		} else {
			bytes, skipped, report, err = c.Pack(unit, *root, dir)
		}
		if err != nil {
			fail(err)
		}
		// the report decides the exit code, and a run that exits nonzero must
		// leave NO output behind: a `.bin` newer than its prerequisites makes
		// the next `make` skip the rule and the failure vanish, and writing
		// `--announce` before the gate would replace a prior announcement
		// while leaving the prior message beside it. The gate runs first, and
		// the pair publishes after it, both files or neither: a failure writing
		// either keeps the earlier pair byte-for-byte. That holds when this run
		// is the only one writing to these outputs (publish.go).
		reportLine(report, verbose)
		var announcement []byte
		pub := []pairOutput{{outputPath{"--out", *out}, bytes}}
		if *announce != "" {
			announcement = c.Announce(unit)
			pub = []pairOutput{{outputPath{"--announce", *announce}, announcement}, pub[0]}
		}
		if err := publishOutputs("pack", pub, ins); err != nil {
			fatalf("%v", err)
		}
		if verbose {
			if *announce != "" {
				fmt.Printf("announced %s: %d bytes\n", *announce, len(announcement))
			}
			fmt.Printf("packed %s: %d bytes\n", *out, len(bytes))
			for _, name := range skipped {
				fmt.Printf("passed over %s: a hidden file that is not JSON\n", name)
			}
		}
	case "unpack":
		fs := flag.NewFlagSet("unpack", flag.ExitOnError)
		root := fs.String("root", "", "the root `table` the bytes carry")
		in := fs.String("in", "", "file holding the root's wire bytes")
		oneFile := fs.Bool("one-file", false, "write the root as one <Root>.json instead of a tree of fields")
		// A MESSAGE'S TABLE IS SOMEWHERE ELSE (docs/SPEC-TABLES.md §3.3), so
		// reading one takes the announcement that carried it: a message stored
		// on its own is not readable, and this flag is where the other half
		// comes from.
		announce := fs.String("announce", "", "read --in as the `message` form against the announcement in this file (docs/SPEC-TABLES.md §3.3)")
		var batch messageTrees
		fs.Var(&batch, "batch", "with --announce, another message of the batch, as `Table=tree-dir` (repeatable)")
		fs.BoolVar(&verbose, "verbose", false, "print the read report even when it is silent")
		_ = fs.Parse(os.Args[2:]) // ExitOnError: Parse never returns an error
		if *in == "" {
			fatalf("unpack needs --in <file>, and --root <Table> for a wire that is not an announcement")
		}
		wire, err := os.ReadFile(*in)
		if err != nil {
			fatalf("%v", err)
		}
		if *root == "" {
			unit := loadUnit(c, fs.Args())
			// HANDED AN ANNOUNCEMENT, unpack prints the VOCABULARY DECODED
			// (docs/SPEC-TABLES.md §3.3): one line an entry with its slot, its id,
			// the name this unit's closure gives it, its kind and its shape
			text, described, derr := c.DescribeAnnouncement(unit, wire)
			if derr != nil {
				noteWrongFile(*in, wire, ir.FileVariable) // an announcement is a form-1 file
				fail(derr)
			}
			fmt.Print(text)
			reportLine(described, verbose)
			return
		}
		dir, rest := packTree("unpack", fs.Args())
		unit := loadUnit(c, rest)
		var report compiler.TableReport
		if *announce != "" {
			announcement, aerr := os.ReadFile(*announce)
			if aerr != nil {
				fatalf("%v", aerr)
			}
			report, err = c.UnpackMessages(unit, append([]compiler.MessageTree{{Root: *root, Dir: dir}}, batch...), announcement, wire, *oneFile)
			if err != nil {
				noteWrongFile(*announce, announcement, ir.FileVariable)
				noteWrongFile(*in, wire, ir.FileMessage)
			}
		} else {
			if len(batch) > 0 {
				fatalf("--batch is the message form's own: pass --announce beside it (docs/SPEC-TABLES.md §3.3)")
			}
			unpack := c.Unpack
			if *oneFile {
				unpack = c.UnpackOneFile
			}
			report, err = unpack(unit, *root, wire, dir)
			if err != nil {
				noteWrongFile(*in, wire, ir.FileVariable, ir.FileFixed)
			}
		}
		if err != nil {
			fail(err)
		}
		reportLine(report, verbose)
		if verbose {
			fmt.Printf("unpacked %s into %s\n", *in, dir)
		}
	case "cook":
		// docs/SPEC-TABLES.md §7: the wire in, the COOKED FORM out — the header, the
		// region written verbatim with the root at its base, and the node
		// directory beside it for the tool. TOOLING BUILDS; THE GAME POINTS.
		fs := flag.NewFlagSet("cook", flag.ExitOnError)
		root := fs.String("root", "", "the root `table` the bytes carry")
		in := fs.String("in", "", "the wire file to cook, or a directory tree to pack and then cook")
		out := fs.String("out", "", "file to write the cook to; one run writes to an output at a time")
		byteOrder := fs.String("byte-order", "little", "the byte order the cook is produced in: little or big")
		attribution := fs.String("attribution", "", "write the attribution part to this file instead of into the cook, which then carries data alone; it and --out land together or not at all when one run writes to them")
		fs.BoolVar(&verbose, "verbose", false, "print the cook's header facts and the wire report")
		_ = fs.Parse(os.Args[2:]) // ExitOnError: Parse never returns an error
		if *root == "" || *in == "" || *out == "" {
			fatalf("cook needs --root <Table>, --in <file|dir> and --out <file>")
		}
		var opts compiler.CookOptions
		switch *byteOrder {
		case "little":
		case "big":
			opts.Big = true
		default:
			fatalf("--byte-order takes little or big, not %q", *byteOrder)
		}
		outs := []outputPath{{"--out", *out}}
		if *attribution != "" {
			outs = []outputPath{{"--attribution", *attribution}, {"--out", *out}}
		}
		// --in (a file, or a tree to pack first) and every schema source are
		// what this run reads: no output may land on or in them
		ins := append([]outputPath{{"--in", *in}}, sourceInputs(fs.Args())...)
		if err := refuseOutputsIntoInputs("cook", outs, ins); err != nil {
			fatalf("%v", err)
		}
		unit := loadUnit(c, fs.Args())
		wire, packed := cookInput(c, unit, *root, *in, verbose)
		bytes, cooked, report, err := c.Cook(unit, *root, wire, opts)
		if err != nil {
			if !packed {
				noteWrongFile(*in, wire, ir.FileVariable, ir.FileFixed)
			}
			fail(err)
		}
		// TWO READS, TWO REPORTS, EACH NAMED. `cook --in <dir>` packs the tree
		// and then cooks the wire, so it reads twice and reports twice — and
		// two identical unlabelled lines read as the cook having read one
		// input twice (#521 G-12). With a wire file for --in there is one read
		// and the line stays unlabelled.
		stage := ""
		if packed {
			stage = "cook"
		}
		reportLineStage(report, verbose, stage)
		// the cook and its attribution publish together or not at all, so a
		// failure writing either keeps the earlier pair byte-for-byte, when
		// this run is the only one writing to these outputs (publish.go)
		pub := []pairOutput{{outputPath{"--out", *out}, bytes}}
		if *attribution != "" {
			// the attribution is SEPARABLE (§6.3): a caller may place the two
			// parts together or apart, and a build that ships no tooling need
			// not carry the directory at all — the header then records its
			// length as zero and the file is just data (§7)
			data, side, err := compiler.CookSplitAttribution(bytes)
			if err != nil {
				fail(err)
			}
			bytes = data
			pub = []pairOutput{{outputPath{"--attribution", *attribution}, side}, {outputPath{"--out", *out}, bytes}}
		}
		if err := publishOutputs("cook", pub, ins); err != nil {
			fatalf("%v", err)
		}
		if verbose {
			fmt.Printf("cooked %s: %d bytes, build version 0x%016x, %s-endian, root %s, %d nodes, %d data bytes, %d attribution bytes\n",
				*out, len(bytes), cooked.BuildVersion, cooked.ByteOrder, cooked.Root, cooked.Nodes, cooked.DataBytes, cooked.AttribBytes)
			if *attribution != "" {
				fmt.Printf("wrote %s: %d attribution bytes, and the cook carries data alone\n", *attribution, cooked.AttribBytes)
			}
		}
	case "cook-check":
		// THE OFFLINE VALIDATOR (§7): a person's decision to run, never a
		// parameter on a load. The runtime keeps one `Open` — match the header
		// and point — and this is where a doubted file is checked, DATA against
		// ATTRIBUTION, following no reference and decoding no value.
		fs := flag.NewFlagSet("cook-check", flag.ExitOnError)
		root := fs.String("root", "", "the root `table` the cook must carry")
		attribution := fs.String("attribution", "", "read the attribution part from this file, for a cook that carries data alone")
		fs.BoolVar(&verbose, "verbose", false, "print what the check proved")
		_ = fs.Parse(os.Args[2:]) // ExitOnError: Parse never returns an error
		args := fs.Args()
		if len(args) == 0 {
			fatalf("cook-check needs the cooked file")
		}
		file, err := os.ReadFile(args[0])
		if err != nil {
			fatalf("%v", err)
		}
		if *attribution != "" {
			side, err := os.ReadFile(*attribution)
			if err != nil {
				fatalf("%v", err)
			}
			joined, err := compiler.CookJoinAttribution(file, side)
			if err != nil {
				noteWrongFile(args[0], file, ir.FileCook)
				fail(err)
			}
			file = joined
		}
		rest := args[1:]
		if len(rest) == 0 {
			rest = []string{"."}
		}
		unit := loadUnit(c, rest)
		res, err := c.CookCheck(unit, *root, file)
		if err != nil {
			noteWrongFile(args[0], file, ir.FileCook)
			fail(err)
		}
		if verbose {
			fmt.Printf("ok: build version 0x%016x, %s-endian, root %s, %d nodes, %d data bytes, %d attribution bytes, %d reference slots\n",
				res.BuildVersion, res.ByteOrder, res.Root, res.Nodes, res.DataBytes, res.AttribBytes, res.Pointers)
		}
	case "uncook":
		// The cook back onto the TOLERANT WIRE, which is the format of record
		// (§7). It is the round-trip proof and a tool's path; a runtime points
		// at a cook where it lies and never does this.
		fs := flag.NewFlagSet("uncook", flag.ExitOnError)
		root := fs.String("root", "", "the root `table` the cook carries")
		in := fs.String("in", "", "the cooked file")
		out := fs.String("out", "", "file to write the root's wire bytes to")
		attribution := fs.String("attribution", "", "read the attribution part from this file, for a cook that carries data alone")
		fs.BoolVar(&verbose, "verbose", false, "name the file written")
		_ = fs.Parse(os.Args[2:]) // ExitOnError: Parse never returns an error
		if *root == "" || *in == "" || *out == "" {
			fatalf("uncook needs --root <Table>, --in <file> and --out <file>")
		}
		// the cook, its attribution file and every schema source are what
		// this run reads: the output may not land on any of them
		outs := []outputPath{{"--out", *out}}
		ins := append([]outputPath{{"--in", *in}, {"--attribution", *attribution}}, sourceInputs(fs.Args())...)
		if err := refuseOutputsIntoInputs("uncook", outs, ins); err != nil {
			fatalf("%v", err)
		}
		file, err := os.ReadFile(*in)
		if err != nil {
			fatalf("%v", err)
		}
		if *attribution != "" {
			side, err := os.ReadFile(*attribution)
			if err != nil {
				fatalf("%v", err)
			}
			joined, err := compiler.CookJoinAttribution(file, side)
			if err != nil {
				noteWrongFile(*in, file, ir.FileCook)
				fail(err)
			}
			file = joined
		}
		unit := loadUnit(c, fs.Args())
		wire, err := c.Uncook(unit, *root, file)
		if err != nil {
			noteWrongFile(*in, file, ir.FileCook)
			fail(err)
		}
		if err := publishOutputs("uncook", []pairOutput{{outs[0], wire}}, ins); err != nil {
			fatalf("%v", err)
		}
		if verbose {
			fmt.Printf("uncooked %s into %s: %d wire bytes\n", *in, *out, len(wire))
		}
	case "pin":
		cmdPin(os.Args[2:])
	case "new-leg", "newleg":
		// A LANGUAGE-LEG SKELETON (docs/CONTRIBUTING.md, "Adding a language"):
		// files, makefile, harness, one passing fixture. Not a codec. The
		// writer is this command; fmt remains the only command that writes a
		// .schema file. Flags may sit before or after the language name so
		// `schema new-leg zig --verbose` is the same command as flags-first.
		lang, root, verbose, err := parseNewLegArgs(os.Args[2:])
		if err != nil {
			fail(err)
		}
		files, err := compiler.NewLeg(lang)
		if err != nil {
			fail(err)
		}
		if err := writeNewLeg(root, files, verbose); err != nil {
			fail(err)
		}
	default:
		usage()
		os.Exit(2)
	}
}

// cookInput is `cook --in`: a wire file, or a DIRECTORY TREE, which is packed
// first through the existing engine (§17) so one command covers the pipeline
// the owner describes — tooling does the build, then cooks to the rad binary
// format, and the game just points at it and works.
// It answers whether it PACKED, which is whether the command read twice: the
// caller labels its own report when it did.
func cookInput(c *compiler.Compiler, unit *ir.Unit, root, in string, verbose bool) ([]byte, bool) {
	info, err := os.Stat(in)
	if err != nil {
		fatalf("%v", err)
	}
	if !info.IsDir() {
		wire, err := os.ReadFile(in)
		if err != nil {
			fatalf("%v", err)
		}
		return wire, false
	}
	wire, skipped, report, err := c.Pack(unit, root, in)
	if err != nil {
		fail(err)
	}
	reportLineStage(report, verbose, "pack")
	if verbose {
		for _, name := range skipped {
			fmt.Printf("passed over %s: a hidden file that is not JSON\n", name)
		}
	}
	return wire, true
}

// packTree splits pack's positional arguments: the FIRST is the tree, and
// anything after it names the unit's schema files. With nothing after it the
// unit is the working directory, which is where a schema tree usually sits
// beside its declarations.
func packTree(verb string, args []string) (string, []string) {
	if len(args) == 0 {
		fatalf("%s needs the directory the tree lives in", verb)
	}
	rest := args[1:]
	if len(rest) == 0 {
		rest = []string{"."}
	}
	return args[0], rest
}

// writeAtomic writes one output a person named through a temporary beside the
// destination and renames it into place, so a run that never reaches this line
// leaves nothing at all and a half-written file is never observable. An
// existing file keeps its mode; a new one is 0644, the mode every generated
// file in this tree carries. It is the one publisher every command writes
// through (internal/atomicfile): a path that is a symbolic link is followed,
// and the link stays; a directory that is not there is refused, not made.
func writeAtomic(path string, data []byte) error {
	txn := atomicfile.New()
	txn.With(outputFiles()).Write(path, data, 0o644)
	return txn.Commit()
}

// reportLine prints what a pack or unpack counted and decides the exit code. A
// silent report — the data matched the schema exactly — says nothing unless
// --verbose asks. A refusal is printed and EXITS NONZERO: a value the read
// refused is a thing a build pipeline has to be able to fail on, and §17's
// "reported, never fatal" is about the walk not stopping, not about the tool's
// exit code. A report that counts only lawful evolution — an unknown field from
// a newer writer, a widening — prints its line and exits 0.
func reportLine(r compiler.TableReport, verbose bool) {
	reportLineStage(r, verbose, "")
}

// reportLineStage is reportLine with the READ named. A command that reads once
// leaves the stage empty and prints "report:"; `cook --in <dir>` packs and then
// cooks, so it names "pack" and "cook" and the two lines are told apart.
func reportLineStage(r compiler.TableReport, verbose bool, stage string) {
	label := "report"
	if stage != "" {
		label = "report (" + stage + ")"
	}
	if r.Silent() {
		if verbose {
			fmt.Println(label + ": silent — the data matched the schema exactly")
		}
		return
	}
	if r.Refused {
		fmt.Printf("%s: refused: %s\n", label, r.Reason)
		os.Exit(1)
	}
	fmt.Printf("%s: unknown %d, widened %d\n", label, r.Unknown, r.Widened)
}

func usage() {
	fmt.Fprintf(os.Stderr, `usage:
  schema check      [--verbose] [--fixed-record-limit N] [saved-file] [dir|files...]
  schema generate   [--lang <target>] [--out generated] [--verbose] [--fixed-record-limit N] [dir|files...]
  schema testgen    [--lang go|lua|squirrel] [--out generated] [--verbose] [dir|files...]
  schema id         [dir|files...]
  schema projection [dir|files...]
  schema build-version [--facts] [dir|files...]
  schema tables-baseline [--update --reason "..."] [--verbose] [dir|files...]
  schema lock       [--print] [--verbose] [dir|files...]
  schema fmt        [--verbose] [dir|files...]
  schema pack       --root <Table> --out <file> [--message [--announce <file>] [--batch <Table>=<dir>]...] [--verbose] <tree-dir> [dir|files...]
  schema unpack     --root <Table> --in  <file> [--announce <file>] [--one-file] [--verbose] <tree-dir> [dir|files...]
  schema cook       --root <Table> --in  <file|tree-dir> --out <file> [--byte-order little|big] [--attribution <file>] [--verbose] [dir|files...]
  schema cook-check [--root <Table>] [--attribution <file>] [--verbose] <file.cook> [dir|files...]
  schema uncook     --root <Table> --in  <file.cook> --out <file> [--attribution <file>] [--verbose] [dir|files...]
  schema version
  schema new-leg    <lang> [--root .] [--verbose]
  schema pin        <version> <dir>... [--mixed-ok]
  schema help       [ai]

help ai prints a block to paste into a project's AGENTS.md or CLAUDE.md: what
the .schema files are, the commands, and the guide for AI assistants
(docs/AI.md).

check handed a SAVED FILE rather than a schema source says what it is first, on
one line, from its leading bytes (docs/SPEC-TABLES.md §3): FORM 1 the variable
form, FORM 2 the message form or FORM 3 the fixed form for a file that begins
with its form byte; COOK or BLOCK FORM, with the byte order, for a file that
begins with a cook's or a block's magic (§7.1, §19.1). Beside each it names the
command that validates the file: unpack for a form, cook-check for a cook. Any
other first byte is refused by name, with the list of what is recognised.
unpack, cook, cook-check and uncook handed a file of a format they do not read
name the format the same way before they exit nonzero.

fmt is the only command that writes a schema file (schemafmt — one style, no
options); a file already in format is not touched. Every other command reads
the unit as it sits on disk and leaves it alone, so a read-only tree works and
a check never edits what it checked. Success is silent: --verbose lists the
files a command wrote. pack, unpack and cook exit nonzero when their read
refuses the input; a report that counts only lawful evolution prints its line
and exits 0.

pack --message --announce and cook --attribution write one artifact in two
files, and a run publishes both or neither: a failure leaves the earlier pair
as it was. That holds when one run writes to an output at a time. One
publisher per destination is the contract, as with any compiler: schema takes
no lock, and two runs writing the same output at once can leave one run's
file beside the other's. Give concurrent runs their own outputs, or run them
one after the other.

pack, cook and uncook refuse an output that names what the command reads: its
input file, any path inside a tree it reads (the tree argument, a --batch
tree, cook --in as a tree) or a schema source of the unit. generate and
testgen refuse a file that resolves to a schema source. The answer is the
file system's, so a symlink or another spelling of the same entry is refused
too, and nothing is written.

unpack writes every tree or none: the tree argument and each --batch tree
must be a directory of its own (two that are one directory, or one inside
another, are refused before anything is written, whether or not they exist
yet), and a failure writing any tree puts the others back as they were and
leaves no directory it made. An entry in a tree that names no field is never
touched.

testgen writes the round-trip and damage tests of every table beside the code
generate wrote: Go emits one <Base>Table_gen_test.go, Lua one
<Base>Table_gen_test.lua and Squirrel one <Base>Table_gen_test.nut per schema
file (docs/SPEC-TABLES.md §16.11); go test, the lua leg and the squirrel leg run
them. Every other --lang is refused by name.

A FIXED table's record body warns past 4096 bytes and stops carrying the fixed
form past 65536, which is the size no conforming reader decodes
(docs/SPEC-TABLES.md §3.4) — every read and write copies the whole of it, and
fixed tables are for small things. --fixed-record-limit turns that advice into
a gate: a fixed table past the limit given does not compile.

pin moves every file or none: a refusal, or a write that fails part way,
exits 1 with every generate.go the entry it was. A generate.go that is a
symbolic link is followed: the file it names is rewritten and the link is
left as it is.
`)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "schema: "+format+"\n", args...)
	os.Exit(1)
}

// fail reports a driver error and exits nonzero: a unit's diagnostics one per
// line with a count — there is no first error worth privileging when a file
// has twenty — and anything else as the single line it is. A refusal batch is
// dated once: when any diagnostic cites a spec section, one 'schema <version>'
// line follows the count.
func fail(err error) {
	if diags, ok := errors.AsType[compiler.Diagnostics](err); ok {
		for _, e := range diags {
			fmt.Fprintln(os.Stderr, e)
		}
		fmt.Fprintf(os.Stderr, "schema: %d error(s)\n", len(diags))
		if diags.HasSection() {
			// the dating line is the last line Diagnostics.Error builds, so the
			// CLI prints the one the public API composes rather than its own
			s := diags.Error()
			fmt.Fprintln(os.Stderr, s[strings.LastIndex(s, "\n")+1:])
		}
		os.Exit(1)
	}
	fatalf("%v", err)
}

// refuseSurfaceForTarget checks the flag by presence, including --surface=;
// Go and Python accept it, and other targets refuse it by name.
func refuseSurfaceForTarget(surfaceSet bool, lang string) error {
	if surfaceSet && lang != "go" && lang != "python" {
		return fmt.Errorf("the %s target refuses the --surface flag by name; only the go and python targets honor it (SPEC-TABLES.md §8.8)", lang)
	}
	return nil
}

// refuseRuntimeForTarget returns an error when a non-Go target is handed the
// --runtime flag (refused by name, including the empty `--runtime=`) or when
// the Go target is handed a value other than shared or standalone
// (SPEC-TABLES.md §8.4).
func refuseRuntimeForTarget(runtimeSet bool, runtime, lang string) error {
	if runtimeSet && lang != "go" {
		return fmt.Errorf("the %s target refuses the --runtime flag by name; only the go target honors it (SPEC-TABLES.md §8.4)", lang)
	}
	if lang == "go" && runtime != "" && runtime != "shared" && runtime != "standalone" {
		return fmt.Errorf("go option runtime=%q is not a runtime: use shared (the default) or standalone (docs/SPEC-TABLES.md §8.4)", runtime)
	}
	return nil
}

// wireFile is one argument that named a SAVED FILE rather than a schema
// source: its path, and its leading bytes, which say what it is (§3, §7.1,
// §19.1).
type wireFile struct {
	path string
	head []byte
}

// noteWrongFile is called when a command's read of a data file has refused,
// before the refusal is reported: when the file is one of the formats schema
// writes and NOT one this command reads, it says which, through the classifier
// `check` prints from, so "not a cook" or "newer_form" over a file of another
// format comes with that format's name and the command that does read it. A
// file of the right format that failed for another reason gains no line: the
// error already says what is wrong with it.
func noteWrongFile(path string, data []byte, reads ...ir.FileKind) {
	class := ir.ClassifyFile(data)
	if class.Format != nil && !slices.Contains(reads, class.Kind()) {
		fmt.Fprintf(os.Stderr, "schema: %s is %s\n", path, class.Line())
	}
}

// splitWireFiles separates the arguments that name SAVED FILES from the ones
// that name schema sources. A schema source is a `.schema` file or a directory
// of them; anything else that exists as a regular file is a saved file, and
// its leading bytes are the whole of what this command can say about it
// without being told which root it is.
//
// A path that does not exist is left in the schema arguments, so its "no such
// file" comes from the loader that owns that message and not from here.
func splitWireFiles(args []string) (schemas []string, wires []wireFile, err error) {
	for _, a := range args {
		if strings.HasSuffix(a, ".schema") {
			schemas = append(schemas, a)
			continue
		}
		// `Ships.Schema` is a schema source in the wrong spelling, never a
		// saved file: read as one, its `p` would be refused as a form byte
		// and the source would go unchecked
		if strings.EqualFold(filepath.Ext(a), ".schema") {
			return nil, nil, fmt.Errorf("%s: a schema file's extension is .schema in lowercase; rename the file", a)
		}
		info, err := os.Stat(a)
		if err != nil || info.IsDir() {
			schemas = append(schemas, a)
			continue
		}
		// EIGHT BYTES ARE ALL THIS READS: the width of a magic, of which a
		// form byte is the first. A tool that slurped a gigabyte to print one
		// line would be answering a cheap question expensively.
		f, err := os.Open(a) //nolint:gosec // the path is the caller's own argument
		if err != nil {
			fatalf("%v", err)
		}
		var head [ir.FileHeadBytes]byte
		// a short file is classified by what it holds; a read that failed is
		// not a short file, and classifying its first bytes would name it wrong
		n, err := io.ReadFull(f, head[:])
		_ = f.Close()
		if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			fatalf("%s: %v", a, err)
		}
		wires = append(wires, wireFile{path: a, head: head[:n]})
	}
	return schemas, wires, nil
}

// wireFormLines is each saved file's format line (docs/SPEC-TABLES.md §3),
// `<path>: <line>`, and whether any byte was refused.
func wireFormLines(wires []wireFile) (lines []string, refused bool) {
	for _, f := range wires {
		line := ir.FileLine(f.head)
		lines = append(lines, f.path+": "+line)
		if strings.HasPrefix(line, "REFUSED") {
			refused = true
		}
	}
	return lines, refused
}

// loadUnit gathers the unit's files and compiles them, exiting nonzero on any
// error.
func loadUnit(c *compiler.Compiler, args []string) *ir.Unit {
	paths, err := compiler.GatherPaths(args)
	if err != nil {
		fail(err)
	}
	u, err := c.Load(paths)
	if err != nil {
		fail(err)
	}
	return u
}

// sourceInputs names every schema source a command's unit arguments load, as
// inputs no output may resolve to (SPEC.md §7: fmt is the only command that
// writes a schema file). Arguments that do not gather name nothing here: the
// load that follows reports them.
func sourceInputs(args []string) []outputPath {
	if len(args) == 0 {
		args = []string{"."}
	}
	paths, err := compiler.GatherPaths(args)
	if err != nil {
		return nil
	}
	ins := make([]outputPath, len(paths))
	for i, p := range paths {
		ins[i] = outputPath{sourceInput, p}
	}
	return ins
}

// refuseGeneratedOverSources holds generate and testgen to the same rule as
// every other writing command: a file about to be written under dir may not
// resolve to a schema source the unit was loaded from.
func refuseGeneratedOverSources(verb, dir string, files map[string][]byte, unitArgs []string) error {
	outs := make([]outputPath, 0, len(files))
	for name := range files {
		outs = append(outs, outputPath{"the generated file", filepath.Join(dir, name)})
	}
	sort.Slice(outs, func(i, j int) bool { return outs[i].path < outs[j].path })
	return refuseSourceOutputs(verb, outs, sourceInputs(unitArgs))
}

// messageTrees is the repeatable `--batch <Table>=<tree-dir>` flag: the
// messages of a BATCH after the first, in the order they ride
// (docs/SPEC-TABLES.md §3.3). Which root each message is, is the
// application's, so the tool asks rather than guessing.
type messageTrees []compiler.MessageTree

func (t *messageTrees) String() string { return "" }

func (t *messageTrees) Set(value string) error {
	root, dir, found := strings.Cut(value, "=")
	if !found || root == "" || dir == "" {
		return fmt.Errorf("--batch takes Table=tree-dir, and %q is not one", value)
	}
	*t = append(*t, compiler.MessageTree{Root: root, Dir: dir})
	return nil
}

// parseNewLegArgs accepts flags before or after the language name, so
// `schema new-leg zig --root .` is one command with `schema new-leg --root . zig`.
func parseNewLegArgs(args []string) (lang, root string, verbose bool, err error) {
	root = "."
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--verbose" || a == "-verbose":
			verbose = true
		case a == "--root" || a == "-root":
			if i+1 >= len(args) {
				return "", "", false, fmt.Errorf("new-leg --root needs a directory")
			}
			i++
			root = args[i]
		case strings.HasPrefix(a, "--root="):
			root = strings.TrimPrefix(a, "--root=")
		case a == "--":
			pos = append(pos, args[i+1:]...)
			i = len(args)
		case strings.HasPrefix(a, "-"):
			return "", "", false, fmt.Errorf("new-leg: unknown flag %s", a)
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) != 1 {
		return "", "", false, fmt.Errorf("new-leg needs the language name: schema new-leg zig")
	}
	return pos[0], root, verbose, nil
}

// writeNewLeg writes compiler.NewLeg's files under root. It refuses to
// overwrite, and it refuses a directory that is not a schema tree, so a
// misplaced invocation cannot scatter a language leg into an unrelated
// folder. fmt remains the only command that writes a .schema file.
func writeNewLeg(root string, files map[string][]byte, verbose bool) error {
	info, err := os.Stat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("new-leg --root %s is not a directory", root)
	}
	for _, need := range []string{"Makefile", "compiler", "make", "internal/codegen"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(need))); err != nil {
			return fmt.Errorf("new-leg writes a schema language leg: %s is not a schema tree (missing %s)", root, need)
		}
	}
	names := make([]string, 0, len(files))
	for name := range files {
		if !filepath.IsLocal(name) || strings.Contains(name, "\\") {
			return fmt.Errorf("new-leg path %q is not a local path", name)
		}
		if strings.HasSuffix(name, ".schema") {
			return fmt.Errorf("new-leg must not write a .schema file (%s); fmt is the only command that writes one", name)
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return writeNewLegConfined(root, names, files, verbose)
}

// newLegBeforeCreate runs between the preflight and each file's creation; it
// is nil outside the tests, which use it to race a file in where one is about
// to land.
var newLegBeforeCreate func(rel string)

// writeNewLegConfined lays the named files into root, confined to it. Every
// output goes through an os.Root, so no path — a symlink planted in the tree
// or raced in later included — resolves outside --root; a preflight refuses,
// by name, any output whose path is or passes through a symlink, a file where
// a directory goes, and any file that already exists, before anything is
// written; and each file is then created O_CREATE|O_EXCL, so one that appears
// after the preflight (a file or a dangling symlink alike) is refused rather
// than written through. Only "does not exist" counts as free: any other lookup
// error is reported. A failure part-way removes what this run created, so a
// refusal leaves the tree as it found it.
func writeNewLegConfined(root string, names []string, files map[string][]byte, verbose bool) (err error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	for _, name := range names {
		if perr := newLegPreflight(r, name); perr != nil {
			return perr
		}
	}
	var written []string // the files this run created
	var made []string    // the directories this run created, outermost first
	defer func() {
		if err == nil {
			return
		}
		// a file the rollback could not remove is a half-written leg left in
		// the tree: the refusal names it
		for _, w := range slices.Backward(written) {
			if rerr := r.Remove(filepath.FromSlash(w)); rerr != nil {
				err = errors.Join(err, fmt.Errorf("the rollback left %s: %w", w, rerr))
			}
		}
		for _, d := range slices.Backward(made) {
			_ = r.Remove(filepath.FromSlash(d)) // errdiscard: fails, harmlessly, on a directory not empty; the files above are the leg
		}
	}()
	for _, name := range names {
		if derr := newLegMkdirs(r, path.Dir(name), &made); derr != nil {
			return derr
		}
		if newLegBeforeCreate != nil {
			newLegBeforeCreate(name)
		}
		mode := os.FileMode(0o644)
		if compiler.NewLegExec(name) {
			mode = 0o755
		}
		f, oerr := r.OpenFile(filepath.FromSlash(name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if errors.Is(oerr, fs.ErrExist) {
			return fmt.Errorf("%s appeared while new-leg was writing — it never overwrites a file", name)
		}
		if oerr != nil {
			return fmt.Errorf("%s: %w", name, oerr)
		}
		written = append(written, name)
		_, werr := f.Write(files[name])
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			return fmt.Errorf("%s: %w", name, werr)
		}
		if verbose {
			fmt.Printf("wrote %s\n", filepath.Join(root, filepath.FromSlash(name)))
		}
	}
	return nil
}

// newLegPreflight walks rel one element at a time with Lstat, so no link is
// followed: a symlink anywhere on the path is refused, as is a file where a
// directory goes and a final file that already exists; the first element that
// does not exist ends the walk, since everything below it is free too.
func newLegPreflight(r *os.Root, rel string) error {
	elems := strings.Split(rel, "/")
	for i := range elems {
		p := strings.Join(elems[:i+1], "/")
		info, err := r.Lstat(filepath.FromSlash(p))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("new-leg cannot tell whether %s exists: %w", rel, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("new-leg refuses %s: %s is a symlink, and every output stays a plain path inside --root", rel, p)
		}
		if i == len(elems)-1 {
			if info.IsDir() {
				return fmt.Errorf("new-leg refuses %s: it is already a directory", rel)
			}
			return fmt.Errorf("new-leg refuses to overwrite %s", rel)
		}
		if !info.IsDir() {
			return fmt.Errorf("new-leg refuses %s: %s is not a directory", rel, p)
		}
	}
	return nil
}

// newLegMkdirs creates the directories on dir that are missing, recording each
// one it made in made (outermost first) so a failed run can remove them again.
func newLegMkdirs(r *os.Root, dir string, made *[]string) error {
	if dir == "." || dir == "/" {
		return nil
	}
	elems := strings.Split(dir, "/")
	for i := range elems {
		p := strings.Join(elems[:i+1], "/")
		if _, err := r.Lstat(filepath.FromSlash(p)); err == nil {
			continue
		}
		if err := r.Mkdir(filepath.FromSlash(p), 0o755); err != nil {
			return fmt.Errorf("new-leg cannot make %s: %w", p, err)
		}
		*made = append(*made, p)
	}
	return nil
}
