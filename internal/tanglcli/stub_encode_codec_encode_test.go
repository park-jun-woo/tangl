//ff:func feature=cli type=command control=selection
//ff:what stubEncodeCodec.Encode — forced error, broken tiling, or the inner codec's Doc
package tanglcli

import "github.com/park-jun-woo/tangl/pkg/tangeul/doc"

// Encode returns s.err when set; otherwise the inner codec's result, with the
// Blocks dropped when s.badTiling is set.
func (s *stubEncodeCodec) Encode(src []byte, path string) (*doc.Doc, error) {
	if s.err != nil {
		return nil, s.err
	}
	d, err := s.inner.Encode(src, path)
	switch {
	case err == nil && s.badTiling:
		d.Blocks = nil
		return d, nil
	default:
		return d, err
	}
}
