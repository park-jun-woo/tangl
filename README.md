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
| `cmd/tangl`, `internal/tanglcli` | CLI entry point and implementation | |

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
