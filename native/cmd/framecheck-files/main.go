// Command framecheck-files writes the content, the replays and the names of the two matches of internal/framecheck, for the
// programs that play them elsewhere: the native program's -bench and the browser checks (docs/testing.md).
//
//	go run ./cmd/framecheck-files -out DIR -rounds 5
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/openkakutou/game/native/internal/framecheck"
)

func main() {
	out := flag.String("out", "", "the folder to write")
	rounds := flag.Int("rounds", 5, "the rounds each replay plays")
	flag.Parse()
	if *out == "" || *rounds < 2 {
		fmt.Fprintln(os.Stderr, "usage: framecheck-files -out DIR [-rounds N, at least 2]")
		os.Exit(2)
	}
	if err := framecheck.WriteFiles(*out, *rounds); err != nil {
		fmt.Fprintln(os.Stderr, "framecheck-files:", err)
		os.Exit(1)
	}
}
