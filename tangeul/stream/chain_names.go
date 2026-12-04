//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what chainNames — recover the n names of a priority chain from its first n-1 expanded edges
package stream

import "github.com/geul-org/gogeul/pkg/toulmin"

// chainNames recovers a chain's names from its canonical expansion: the first
// n-1 edges are N[0] supersedes N[1] ... N[n-1], so N[0] is their shared
// superseder and N[k] the superseded of edge k-1. An edge endpoint no node
// declared is an error.
func chainNames(d *dec, rel []toulmin.EdgePacket, n int) ([]string, error) {
	head, err := nodeNameOf(d, toulmin.TID(rel[0].Src))
	if err != nil {
		return nil, err
	}
	names := []string{head}
	for k := 1; k < n; k++ {
		name, err := nodeNameOf(d, toulmin.TID(rel[k-1].DstTID))
		if err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, nil
}
