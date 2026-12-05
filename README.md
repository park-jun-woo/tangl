# tangl

[한국어](README.ko.md)

TANGEUL is a markdown policy language compiled onto the [toulmin](https://github.com/park-jun-woo/toulmin) rule engine, which this module imports as a dependency (`github.com/park-jun-woo/toulmin/go/pkg/toulmin`, v0.10.0). A `tangl:Cases` block compiles straight to a `toulmin.Graph` and only judges; execution is the ordered `do` statements of a `tangl:Provides` endpoint body or a `tangl:Internal` trigger body, each conditioned on a case (`when`/`unless`) or unconditional, with a static effect summary for audit (compensation via `undo` is decision pending). This repository holds the TANGEUL toolchain: parser, validator, evaluator, Go code generator, EN/KO codecs, the `.geul` binary stream, and the `tangl` CLI.

## Install

```bash
go install github.com/park-jun-woo/tangl/cmd/tangl@latest
```

## Usage

```bash
tangl encode policy.md -o policy.geul   # absorb the .md surface into a .geul stream (locale auto-detected)
tangl check policy.geul                 # validate + lint
tangl effects policy.geul pay           # static effect summary of endpoint "pay"
tangl gen policy.geul -o pay_gen.go     # compile the document to Go source
tangl decode policy.geul                # render the stream back to text (mode-1, byte-identical)
tangl decode policy.geul --locale ko    # render the same stream as a Korean audit surface (mode-2)
```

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
| `pkg/tangeul/registry` | TANGL packages: See path kind, package loading, the package check | `registry.DiagnosePackage`, `registry.CheckPackage`, `registry.TanglImports` |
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
