//ff:func feature=tangl type=util control=sequence
//ff:what FuzzEncodeRoundTrip — en and ko sources that encode and validate keep their AST through .geul
package tangeul

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/codec/en"
	"github.com/park-jun-woo/tangl/pkg/codec/ko"
)

// FuzzEncodeRoundTrip runs every input through both codecs (fuzzRoundTrip):
// when a codec encodes it into a valid AST, WriteDoc→ReadDoc must succeed and
// return the same AST up to Line. Seeds are the repository's sample sources
// plus a chain and a blank-split case in each locale.
func FuzzEncodeRoundTrip(f *testing.F) {
	fuzzSeedFiles(f, "../parser/testdata/*.md")
	fuzzSeedFiles(f, "../../test/*.md")
	f.Add([]byte("## tangl:Subject\n- this document is `x`\n\n## tangl:See\n- see `s` from `a/s`\n\n## tangl:Cases\n- in case of `c`\n  - `a` is a general rule using `s`.`a`\n\n  - `b` is a general rule using `s`.`b`\n  - `d` is a general rule using `s`.`d`\n  - supersede in order: `a` > `b` > `d`\n  - do `s`.`h` when `a`\n"))
	f.Add([]byte("## tangl:주제\n- 이 문서는 `x` 이다\n\n## tangl:참조\n- `s` 는 `a/s` 에서 참조한다\n\n## tangl:사안\n- `c` 의 경우에\n  - `a` 는 `s`.`a` 쓰는 일반 규칙이다\n\n  - `b` 는 `s`.`b` 쓰는 일반 규칙이다\n  - `d` 는 `s`.`d` 쓰는 일반 규칙이다\n  - `a` > `b` > `d` 순서로 배제한다\n"))
	f.Fuzz(func(t *testing.T, src []byte) {
		fuzzRoundTrip(t, en.ENCodec{}, src)
		fuzzRoundTrip(t, ko.KoCodec{}, src)
	})
}
