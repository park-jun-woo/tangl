//ff:type feature=tangl type=model
//ff:what goIdentMirrorNote — why validate mirrors gen's naming functions instead of importing gen
package validate

// goIdentMirrorNote documents the mirrored naming functions (goIdent,
// goIdentExported, sanitizeWord, romanizeRune, romanizeHangul, packageName,
// normalizeInterval, internalFuncName, helperNames): validate must predict
// gen's Go identifiers exactly, but it cannot import gen because gen's own
// tests import validate (an import cycle in test). The copies are pinned to
// gen's exported wrappers (gen.GoIdent, gen.PackageName, ...) by
// TestGenNamingMirror, so any drift fails the validate tests.
type goIdentMirrorNote struct{}
