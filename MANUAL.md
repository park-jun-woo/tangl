# tangl — Manual for AI Agents

tangl is TANGEUL, a markdown policy language compiled onto the toulmin rule engine (`github.com/park-jun-woo/toulmin/go/pkg/toulmin`, imported as a dependency, v0.9.1). For engine concepts (Graph, Rule, Spec, Ground, h-Categoriser, evaluation flow), see the toulmin MANUAL: https://github.com/park-jun-woo/toulmin/blob/main/MANUAL.md

Module: `github.com/park-jun-woo/tangl`. Install the CLI: `go install github.com/park-jun-woo/tangl/cmd/tangl@latest`.

## Packages

| Package | Description | README |
|---|---|---|
| `tangl` (root) | Runtime used by generated code: saga compensation, once guards | see "Key API by Package" below |
| `ast`, `parser`, `validate`, `effects`, `eval`, `gen`, `materialize`, `types` | AST, markdown parser, validator/lint, effect summary, reference evaluator, Go codegen, list materialization, field types | see "Key API by Package" below |
| `codec/en`, `codec/ko`, `codec/scan` | EN/KO surface codecs over a shared locale-blind span scanner | `TANGEUL.en.md`, `TANGEUL.ko.md` |
| `tangeul` | TANGEUL binary stream: the `.geul` SSOT the CLI operates on (load/save, AST+prose tiling) | `tangeul/README.md` |
| `cmd/tangl`, `internal/tanglcli` | CLI entry point and implementation | `test/README.md` |

## How to Navigate

1. Read `codebook.yaml` — project vocabulary
2. Full read only the files you need, then work (the repo follows filefunc: one function per file)

---

## TANGEUL — Markdown Policy Language

TANGEUL compiles a markdown document straight into a `toulmin` defeats
graph plus saga-style execution. The old prototype parser/validate has been fully
replaced by the pipeline below (the root package `tangl` is the runtime;
parsing/validation/codegen live in dedicated subpackages). For the
full English-language grammar reference — the `do`/`undo`/`once`/`when`/`is`/
`a`/`rule`/`don't`/`run` keyword surface, cascade timing, and effect
summaries — see [TANGEUL.en.md](./TANGEUL.en.md).

### Document Shape (7 sections, in order)

| Section | Purpose |
|---|---|
| `tangl:Subject` | names the document (`this document is \`name\``) |
| `tangl:See` | imports (`see \`alias\` from \`pkg/path\``) |
| `tangl:Definitions` | constants, struct types, inline JSON string-list Specs, and registry-loaded file Specs |
| `tangl:Rules` | named expression or host predicates; owns `with` criteria and `grounded on` fact contracts |
| `tangl:Cases` | binds named Rules to general/counter/except graph roles and case-specific qualifier/level; also owns attacks, supersedes, checking, and `do`/`undo`/`run` edges |
| `tangl:Provides` | external entry points (endpoints) that `run` or `check` cases |
| `tangl:Internal` | event/tick-driven triggers with no external caller |

### Evaluate/Run Duality

A `Provides` or `Internal` entry either `check`s a case — compiles to
`Graph.Evaluate` (pure judgment, no side effects) — or `run`s a case —
compiles to `Graph.Run` (judgment + `RunOn`-driven execution). A `do` edge
fires when its node prevails (`Activated && verdict > 0`); `once` guards it (`tangl.OnceDone` /
`tangl.OnceMark`) so a retried tick or request does not repeat the action.
Its paired `undo` is pushed onto a saga compensation stack
(`tangl.PushCompensation`) at the moment the `do` succeeds, and is replayed
LIFO (`tangl.Compensate`) only if a later step in the same pass fails. A
fully successful pass calls `tangl.CommitCompensation` to discard the stack;
an unrecoverable failure escalates cause + compensation error together via
`tangl.Review` as a `*tangl.ReviewError`.

### Effect Summary

`effects.Closure` statically walks an endpoint's `run` case graph
(following `run <case> when <node>` edges in document order) and returns the
ordered `do`/`undo` actions reachable from it — an audit trail of "what can
this endpoint actually do" without executing anything. `checking` edges
(Evaluate-only, no side effects) are excluded from the closure.

### Key API by Package

| Package | Role | Key API |
|---|---|---|
| `tangl` (root) | runtime used by generated code: saga compensation + once guards | `Required(ctx, fields...) error`, `ErrRequired`, `InitCompensation(ctx)`, `PushCompensation(ctx, fn)`, `Compensate(ctx) error`, `CommitCompensation(ctx)`, `OnceDone(ctx, key) bool`, `OnceMark(ctx, key)`, `Review(ctx, cause, comp) error`, `ReviewError{Cause, Compensate}` |
| `ast` | locale-independent AST types | `Document`, `Case`, `Node`, `InlineRule`, `Exec`, `Endpoint`, `Definition`, `Ref`, `Role` |
| `parser` | markdown → AST | `Parse(path string) (*ast.Document, error)`, `ParseSource(src, path string) (*ast.Document, error)` |
| `tangeul` | binary SSOT stream: `.geul` load/save + AST/prose tiling | `Load`, `Save`, `EqualIgnoringLine`; en/ko surface codecs implement `doc.Codec` (see `TANGEUL.en.md`, `TANGEUL.ko.md`) |
| `validate` | structural checks + advisories | `Validate(doc *ast.Document) error` (duplicate names, dangling refs, qualifier/force outside `[0, 1]`, undo-without-do, checking/run/attack cycles — collects all violations), `Lint(doc *ast.Document) []string` (warns on unguarded `do` reachable from `tangl:Internal` and on certainty gates outside `(50%, 100%]`) |
| `effects` | static effect-summary analyzer | `Closure(doc *ast.Document, endpoint string) ([]Entry, error)`; `Entry{Kind, Func, Once, Case, Node}` |
| `gen` | AST → Go source | `Generate`, `GenerateWithOptions` — definitions and materialized list Specs, rules, case graphs, endpoints, internal triggers, `gofmt`-ed |
| `materialize` | eagerly snapshots file-backed Definitions | `DefinitionLoaderRegistry`, `DefinitionLoadRequest`, `DefinitionSnapshot`, `Lists` |
| `types` | base field types for `Definitions` | `Valid(typeName string, v any) bool` — text/number/integer/boolean/date/time/currency/quantity/email/url |

### Syntax-directed list Definitions

An inline JSON string array is a built-in list Spec, not a plain constant:

```markdown
- `blocked domains` means ["spam.example", "mail.example"]
```

Only JSON `[]string` is accepted. An entry whose first non-space character is `[` is reserved for this form; malformed, numeric, mixed, nested, or trailing JSON is a load error rather than a silent constant downgrade.

A file-backed list names a consumer registry loader and a string path:

```markdown
- `blocked domains` reads `JSON list` from "./blocked.json"
```

`CompileDocument` and `GenerateWithOptions` eagerly resolve every file Definition once. Relative paths are resolved against `Document.Path`; missing registry entries and loader/file/parse failures abort compilation or generation. The loader returns a portable string-list snapshot, so eval and generated Go use identical data. Generated code embeds the snapshot and performs no file IO or init-time panic.

### Rule declarations, Case bindings, and priority chains

New documents declare predicate properties in Rules:

```markdown
## tangl:Rules
- `blocked` uses `policy`.`IsBlocked` with `blocked domains` grounded on `request`

## tangl:Cases
- in case of `access`
  - `blocked` is a counter rule, level fail
```

Legacy Case-local `using`/`with`/`grounded on` remains readable only when no same-name Rules declaration exists. Repeating those properties in a same-name Case binding is an error.

`` supersede in order: `A` > `B` > `C` `` is the compact form of `A→B`, `A→C`, and `B→C`. A chain requires at least three distinct registered names. Source declarations remain available for codec roundtrip; graph generation emits each same-direction pair once, while cycles remain errors.

### TANGEUL — the binary stream the CLI operates on

Since Phase 007 the `tangl` CLI is **`.geul`-only**: it no longer parses
`.md` directly. `tangl encode <file.md>` absorbs an authored markdown surface
into a `.geul` file (the `tangeul` package — AST + verbatim prose
spans, locale-independent, the single source of truth; the file is exactly one
GEUL t002 DOC whose records follow the TOULMIN codec, see
`tangeul/README.md` §Binary format), and every other
subcommand (`check`/`ast`/`effects`/`gen`) loads that `.geul`. The authoring
locale (en or ko) is auto-detected from the first `## tangl:` section header's
keyword (English `Subject`/`Cases`/… vs Korean `주제`/`사안`/…) and resolved to
the matching registered `doc.Codec`; the whole document is one locale. `tangl
decode` renders a stream back to text — byte-identically (mode 1) or
regenerated into a target locale (mode 2, `--locale en|ko`), so an EN-authored
`.geul` can be rendered as a Korean audit surface and vice versa. Because the
stream does not store authored line numbers, `check`-stage diagnostics
normalize their `path:line` prefix to `<file>.geul:0`; structural errors
caught during `encode` (e.g. section order) still carry the original `.md`
line.

### Example

```
$ tangl encode parser/testdata/transfer.md -o transfer.geul

$ tangl check transfer.geul
ok

$ tangl effects transfer.geul transfer
do   bank.withdraw        once (can withdraw / balance sufficient)
undo bank.refund               (can withdraw / balance sufficient)
do   bank.deposit         once (can deposit / recipient valid)
do   log.TransferComplete      (can deposit / recipient valid)

$ tangl gen transfer.geul | head -10
// Code generated by tangl. DO NOT EDIT.

package transfer

import (
	bank "bank/core"
	tangl "github.com/park-jun-woo/tangl"
	log "github.com/park-jun-woo/tangl/log"
	toulmin "github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)
```

---

## Commands

```bash
tangl encode <file.md> [-o out.geul]       # absorb a .md surface into a .geul stream (locale auto-detected)
tangl decode <file.geul> [--locale en|ko]  # render a stream back to text (default: mode-1 byte-identical; --locale: mode-2)
tangl check <file.geul>                     # validate + lint; prints "ok" or errors, lint warnings go to stderr
tangl ast <file.geul>                       # load and print the AST as indented JSON
tangl effects <file.geul> <endpoint>        # print the static do/undo effect summary reachable from <endpoint>
tangl effects <subject>.<endpoint> --dir DIR  # same, resolving <subject> by scanning DIR for a matching .geul (default DIR ".")
tangl gen <file.geul> [-o out.go]           # generate Go source for <file.geul> (stdout, or -o/--out path)
