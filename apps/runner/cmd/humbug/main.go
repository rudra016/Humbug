// Command humbug is the open-source CLI and local runner.
//
// Planned commands: login (device flow), converse (week 2), run --round (CI),
// and runner (claims jobs flagged runner=local over outbound HTTPS).
package main

import (
	"fmt"
	"os"
)

var version = "dev"

const usage = `humbug: test your product with simulated users

Usage:
  humbug converse    play one persona against your bot (humbug converse --help)
  humbug version     print the version
  humbug help        show this help

Coming next: login, run --round, runner
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		return
	}
	switch os.Args[1] {
	case "converse":
		os.Exit(converseCmd(os.Args[2:], os.Stdout, os.Stderr, os.LookupEnv))
	case "version", "--version", "-v":
		fmt.Println("humbug", version)
	case "help", "--help", "-h":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}
