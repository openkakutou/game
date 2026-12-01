package differential

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	enginediff "github.com/openkakutou/engine/v2/differential"
)

// traceFile is a match folder's recorded Ikemen GO trace.
const traceFile = "ikemen.jsonl"

// CompareMatch plays a match folder (match.json, inputs.txt) through the
// game and compares it with the folder's recorded Ikemen GO trace. content
// holds the characters, the stage and common/.
func CompareMatch(dir string, content fs.FS) (enginediff.Result, error) {
	m, err := enginediff.LoadMatch(dir)
	if err != nil {
		return enginediff.Result{}, err
	}
	f, err := os.Open(filepath.Join(dir, traceFile))
	if err != nil {
		return enginediff.Result{}, fmt.Errorf("reading the Ikemen GO trace: %w", err)
	}
	defer f.Close()
	ikemen, err := ReadTrace(f)
	if err != nil {
		return enginediff.Result{}, fmt.Errorf("%s: %w", filepath.Join(dir, traceFile), err)
	}
	if len(ikemen) == 0 {
		return enginediff.Result{}, fmt.Errorf("%s: the trace has no frame", filepath.Join(dir, traceFile))
	}
	game, err := RunGame(m, content)
	if err != nil {
		return enginediff.Result{}, err
	}
	return Compare(ikemen, game), nil
}
