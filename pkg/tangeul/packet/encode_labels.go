//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what encodeLabels — serialize an EXPR label table: a count word then one UTF8-TEXT Value per label
package packet

import (
	"errors"

	"github.com/geul-org/gogeul/pkg/core"
	"github.com/geul-org/gogeul/pkg/toulmin"
)

// encodeLabels serializes an EXPR label table: a count word, then each label as
// an embedded UTF8-TEXT Value record (verbatim bytes). The table keeps an
// ExprPacket self-contained, so it round-trips without TEXT records. A label
// fails to encode only past the record size limit (2^32-1 words); every such
// error is collected and returned joined, and the words are then not usable.
func encodeLabels(labels []string) ([]core.Word, error) {
	out := []core.Word{core.Word(len(labels))}
	var errs []error
	for _, l := range labels {
		ws, err := toulmin.PutValue(nil, core.EncodeBytesValue(core.CodecUTF8TextEven, []byte(l)))
		out = append(out, ws...)
		errs = append(errs, err)
	}
	return out, errors.Join(errs...)
}
