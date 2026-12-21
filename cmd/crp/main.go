// Command crp is the command-line tool for the Cryptographic Resilience Platform.
//
// No module is implemented yet. The tool reports the status of each module
// and nothing else. See ROADMAP.md.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/ekingarthurhub/cryptographic-resilience-platform/internal/status"
)

// version is set at build time for releases, for example:
//
//	go build -ldflags "-X main.version=v0.1.0" ./cmd/crp
var version = "dev"

const usage = `crp: Cryptographic Resilience Platform (early development)

Usage:
  crp status    Show the development status of each module
  crp version   Show the version
  crp help      Show this message

No module is implemented yet. See ROADMAP.md.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return 0
	}
	switch args[0] {
	case "status":
		for _, m := range status.Modules() {
			fmt.Fprintf(stdout, "%d. %-38s %s\n", m.Number, m.Name, m.Status)
		}
		return 0
	case "version":
		fmt.Fprintln(stdout, version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "crp: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}
