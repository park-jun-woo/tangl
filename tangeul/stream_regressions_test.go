//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what TestStreamRegressions — encode→Save→Load keeps the parser AST for chains and blank-split cases (en/ko)
package tangeul

import (
	"encoding/json"
	"testing"
)

// TestStreamRegressions pins .geul round trips that used to lose structure:
// a supersede priority chain kept only its first expanded edge (B1), and a
// case statement after a blank line or prose inside the case fell out of the
// case (B2), and edges written before their nodes lost the node names. Each row encodes with the named codec, saves, loads and requires
// the loaded AST to equal the parser AST up to Line.
func TestStreamRegressions(t *testing.T) {
	const enHead = "## tangl:Subject\n- this document is `x`\n\n## tangl:See\n- see `s` from `a/s`\n\n## tangl:Cases\n- in case of `c`\n"
	const koHead = "## tangl:주제\n- 이 문서는 `x` 이다\n\n## tangl:참조\n- `s` 는 `a/s` 에서 참조한다\n\n## tangl:사안\n- `c` 의 경우에\n"
	const enNodes = "  - `a` is a general rule using `s`.`a`\n  - `b` is a general rule using `s`.`b`\n  - `d` is a general rule using `s`.`d`\n  - `e` is a general rule using `s`.`e`\n"
	const koNodes = "  - `a` 는 `s`.`a` 쓰는 일반 규칙이다\n  - `b` 는 `s`.`b` 쓰는 일반 규칙이다\n  - `d` 는 `s`.`d` 쓰는 일반 규칙이다\n  - `e` 는 `s`.`e` 쓰는 일반 규칙이다\n"
	rows := []struct {
		name, locale, src string
	}{
		{"en chain of three", "en", enHead + enNodes + "  - supersede in order: `a` > `b` > `d`\n"},
		{"ko chain of three", "ko", koHead + koNodes + "  - `a` > `b` > `d` 순서로 배제한다\n"},
		{"en chain of four then edge", "en", enHead + enNodes + "  - supersede in order: `a` > `b` > `d` > `e`\n  - `e` supersedes `a`\n"},
		{"ko chain between edges", "ko", koHead + koNodes + "  - `e` 면 `a` 배제한다\n  - `a` > `b` > `d` 순서로 배제한다\n  - `d` 면 `e` 배제한다\n"},
		{"en two chains", "en", enHead + enNodes + "  - supersede in order: `a` > `b` > `d`\n  - supersede in order: `e` > `d` > `b`\n"},
		{"en blank line before node", "en", enHead + "  - `a` is a general rule using `s`.`a`\n\n  - `b` is a general rule using `s`.`b`\n"},
		{"en blank line before exec", "en", enHead + "  - `a` is a general rule using `s`.`a`\n\n  - do `s`.`h` when `a`\n"},
		{"en empty item inside case", "en", enHead + "  - `k` is required\n  - \n  - `a` is a general rule using `s`.`a`\n  - do `s`.`h` when `a`\n"},
		{"en blank then second case", "en", enHead + "  - `a` is a general rule using `s`.`a`\n\n- in case of `c2`\n  - `b` is a general rule using `s`.`b`\n\n  - do `s`.`h` when `b`\n"},
		{"ko blank line before node and exec", "ko", koHead + "  - `a` 는 `s`.`a` 쓰는 일반 규칙이다\n\n  - `b` 는 `s`.`b` 쓰는 일반 규칙이다\n  - `a` 이면 `s`.`h` 실행한다\n"},
		{"en edges before their nodes", "en", enHead + "  - do `s`.`h` when `a`\n  - don't `a` when `b`\n  - `b` supersedes `a`\n  - supersede in order: `b` > `a` > `d`\n  - `a` is a general rule using `s`.`a`\n  - `b` is a counter rule using `s`.`b`\n  - `d` is a general rule using `s`.`d`\n"},
		{"ko nested item inside case", "ko", koHead + "  - `k` 는 필수다\n    - `m` 는 필수다\n  - `a` 는 `s`.`a` 쓰는 일반 규칙이다\n  - `a` 이면 `s`.`h` 실행한다\n"},
	}
	for _, r := range rows {
		want, got := roundTripCodec(t, r.locale, r.src)
		if !EqualIgnoringLine(want, got) {
			wj, _ := json.Marshal(want.Cases)
			gj, _ := json.Marshal(got.Cases)
			t.Errorf("%s: AST drifted\n got %s\nwant %s", r.name, gj, wj)
		}
	}
}
