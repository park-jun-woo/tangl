# tangl

[한국어](README.ko.md)

TANGEUL is a markdown policy language compiled onto the [toulmin](https://github.com/park-jun-woo/toulmin) rule engine, which this module imports as a dependency (`github.com/park-jun-woo/toulmin/go/pkg/toulmin`, v0.10.0). A `tangl:Cases` block compiles straight to a `toulmin.Graph` and only judges; execution is the ordered `do` statements of a `tangl:Provides` endpoint body or a `tangl:Internal` trigger body, each conditioned on a case (`when`/`unless`) or unconditional, with a static effect summary for audit (compensation via `undo` is decision pending). This repository holds the TANGEUL toolchain: parser, validator, evaluator, Go code generator, EN/KO codecs, the `.geul` binary stream, and the `tangl` CLI.

Judgment has three layers: an atomic judgment is a rule function (a Go host function, or a comparison of tanglstd's `expression` package such as `IsAtLeast`, `IsIn`, `IsNotEmpty`, declared as a `tangl:Rules` host rule); combination (warrants, rebuttals, exceptions, `don't`/`supersede` edges, `checking` another case) is a case; the conclusion is the toulmin evaluation. The expression-rule grammar (`` `n` when <condition> ``) is removed (TGP-020).

## Install

```bash
go install github.com/park-jun-woo/tangl/cmd/tangl@latest
```

## Usage

```bash
tangl encode policy.md -o policy.geul   # absorb the .md surface into a .geul stream (locale auto-detected)
tangl check policy.md                   # check one document (.md or .geul): validate + lint + Funcs
tangl check services/                   # package-check every TANGL package under it, recursively
tangl effects policy.geul pay           # static effect summary of endpoint "pay"
tangl gen services/ --target go -o out/ # check, then generate every package under it: out/<package dir>/*.go
tangl gen policy.md -t go -o out/       # check, then generate the package of the document's directory into out/
tangl gen policy.geul -t go             # check, then generate one .geul document to stdout (-o DIR: DIR/policy.go)
tangl decode policy.geul                # render the stream back to text (mode-1, byte-identical)
tangl decode policy.geul --locale ko    # render the same stream as a Korean audit surface (mode-2)
```

`tangl check <path>` on a file checks only that file, as a package of one document (the single-document rules): a `.md` is parsed in the language (Korean or English) of its `## tangl:` section headers, a `.geul` is read with its tiling verified. On a directory it walks everything under it, and every directory holding TANGL documents is one package and gets the package check (`registry.CheckPackage`: the per-document rules plus the package rules). Directories without TANGL documents and non-TANGL files are skipped. Documents (packages) without errors then get the Funcs check (`gen.CheckFuncs`). Every diagnostic, error or warning, is one line on stderr, `path:line:col: CODE severity: message` (e.g. `orders/b.md:7:3: TGV-030 error: …`), sorted by path, line and column; line and column are 1-based, 0 when unknown. Funcs check errors are diagnostics too (TGV-033 to TGV-037, and TGV-040 when a referenced Go package cannot be read), sorted among the others. With no error, `ok` goes to stdout and the exit status is 0 (warnings alone succeed); with an error it is 1.

`.tgignore` in the directory given to `tangl check <dir>` or `tangl gen <dir>` leaves directories out of that walk. Its syntax and behaviour are gitignore's (the same as filefunc's `.ffignore`): `#` comments, `!` re-includes and the last matching pattern wins, a trailing `/` matches directories only, a leading or inner `/` anchors to that directory, `*`/`?`/`[...]` never cross `/`, `**` spans directories, and nothing inside an ignored directory can be re-included. Only that one file is read — not one in a parent directory — and without it nothing is left out; there are no default exclusions. A left-out directory is no package: it is not checked and not generated. A checked document whose See names a left-out TANGL package is an error (TGV-039), since its generated code would import a package that is not generated. A file named directly (`tangl check a.md`, `tangl gen a.md`) is processed whatever `.tgignore` says. `.tgignore` decides directories (packages): a pattern that names a single document file does not take it out of its package.

`tangl gen <path> --target go -o <folder>` first checks `<path>` exactly as `tangl check <path>` does (a directory: every package under it; a `.md`: the package of its directory; a `.geul`: that document), Funcs check included. Any error diagnostic stops it: the same lines `tangl check` prints go to stderr, exit 1, nothing is generated. Warnings go to stderr and generation goes on. `--target` (`-t`) is required and `go` is the only target; a missing or unknown one is a usage error (exit 2). A directory or `.md` is generated package by package (`tango.Translate`) into `-o`, at the package's place relative to the input (`services/shop` → `out/shop`): one `.go` per document, named after the document file, plus `tangl_helpers.go`. Only those files are written — a file of the same name is overwritten, every other file under `-o` is left alone, nothing is deleted. A `.geul` is one document (helpers inline): to stdout without `-o`, to `<folder>/<name>.go` with it (an `-o` ending in `.go` is an error). Generated code imports another TANGL package by the Go import path of that package's **document** directory, and calls the host functions of its own package unqualified, so it builds as is when `-o` is the input directory itself (`tangl gen services -t go -o services`).

Errors print once to stderr (usage text only for usage errors). Exit status: 0 success (warnings only), 1 validation/parse or I/O error, 2 usage error, 3 internal error. See [MANUAL.md](MANUAL.md#commands).

```
$ tangl encode pkg/parser/testdata/transfer.md -o transfer.geul

$ tangl check transfer.geul
ok

$ tangl effects transfer.geul transfer
do   bank.withdraw        once (can withdraw / balance sufficient)
undo bank.refund               (can withdraw / balance sufficient)
do   bank.deposit         once (can deposit / recipient valid)
do   log.TransferComplete      (can deposit / recipient valid)
```

This output was produced under the previous case-attached model and is out of date; under the current spec the effect summary is the endpoint's own `do` statements (the updated output is pending).

## Packages

| Package | Description | Key API |
|---|---|---|
| `pkg/tangl` | Runtime used by generated code: saga compensation, once guards | `Required`, `InitCompensation`, `PushCompensation`, `Compensate`, `OnceDone`, `Review` |
| `pkg/ast`, `pkg/parser` | Locale-independent AST; markdown to AST | `parser.Parse` |
| `pkg/validate`, `pkg/effects` | Structural checks and lint; static effect-summary analyzer | `validate.Diagnose`, `validate.Validate`, `effects.Closure` |
| `pkg/diag` | Coded diagnostics (code, severity, position, message) shared by the parsers and the validator; codes in [DIAGNOSTICS.ko.md](DIAGNOSTICS.ko.md) | `diag.Diagnostic`, `diag.List`, `diag.FromError` |
| `pkg/eval`, `pkg/gen`, `pkg/materialize`, `pkg/types` | Reference evaluator; Go codegen; file-backed list snapshots; field types | `eval.CompileDocument`, `gen.GenerateWithOptions` |
| `pkg/codec/en`, `pkg/codec/ko`, `pkg/codec/scan` | EN and KO surface codecs over a shared locale-blind span scanner | `codec/en.ENCodec`, `codec/ko.KoCodec` |
| `pkg/tangeul` | TANGEUL binary SSOT (`.geul` = one GEUL t002 DOC, TOULMIN codec): load/save, AST+prose tiling | `tangeul.Load`, `tangeul.Save` |
| `pkg/tangeul/registry` | TANGL packages: See path kind, package loading, the package check | `registry.DiagnosePackage`, `registry.CheckPackage`, `registry.TanglImports`, `registry.ReadDocument`, `registry.PackageDirs` |
| `pkg/tango` | Single entry point of the direct translation path (`.md` → `.go`, not via `.geul`) | `tango.Translate` |
| `cmd/tangl`, `internal/tanglcli` | CLI entry point and implementation | |

## tango — the direct translation path

`pkg/tango` is the single entry point of the direct path that translates `.md` documents to Go without going through `.geul`. The long-term canonical path is `.md → .geul → .go`; tango bridges `.md → .go` directly in the meantime.

`tango.Translate(dirs, opts)` checks each directory (one directory, one TANGL package) — Korean and English documents, the language told by their `## tangl:` section headers — with `registry.CheckPackage` (parse TGP, per-document rules, package rules and references TGV/TGL). If any diagnostic is an error, nothing is generated and the error diagnostics are returned. Otherwise the calls are checked against Funcs (`gen.CheckFuncs`) and each package is generated with `gen.GeneratePackage`. Only `registry.TanglImports` decides the import paths of TANGL-package references. The output is `<document file name>.go` beside each document plus `tangl_helpers.go` per package; writing them is the caller's job.

## Documentation

- [TANGEUL.en.md](TANGEUL.en.md) — English grammar reference
- [TANGEUL.ko.md](TANGEUL.ko.md) — Korean grammar reference
- [MANUAL.md](MANUAL.md) — manual for AI agents
- [DIAGNOSTICS.ko.md](DIAGNOSTICS.ko.md) — diagnostic codes and the validation rulebook (Korean)
- [test/README.md](test/README.md) — example documents and verification notes
- [pkg/tangeul/README.md](pkg/tangeul/README.md) — binary stream format

## Testing

```bash
go test ./...
```

## License

MIT. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
