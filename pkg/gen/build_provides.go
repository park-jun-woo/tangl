//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what buildProvides — renders every tangl:Provides entry in document order
package gen

import "strings"

// buildProvides renders every tangl:Provides entry as an exported
// endpoint function, in document order. An endpoint with do statements is
// an error (checkEndpointDos).
func buildProvides(w *strings.Builder, gc *genContext) error {
	for _, ep := range gc.Doc.Provides {
		if err := checkEndpointDos(ep); err != nil {
			return err
		}
		renderEndpoint(w, ep)
	}
	return nil
}
