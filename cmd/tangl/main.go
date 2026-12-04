//ff:func feature=cli type=command control=sequence
//ff:what main — tangl CLI entrypoint
package main

import (
	"os"

	"github.com/park-jun-woo/tangl/internal/tanglcli"
)

// main runs the tangl CLI and exits with its status: 0 success (warnings
// only), 1 invalid input document or I/O failure, 2 usage mistake, 3 internal
// error (a recovered panic).
func main() {
	os.Exit(tanglcli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
