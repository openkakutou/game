package mode

import (
	"embed"
	"fmt"
)

// builtinFiles holds the built-in mode files: every .jsonc file of this
// folder.
//
//go:embed *.jsonc
var builtinFiles embed.FS

// BuiltIn returns the built-in modes, the embedded files, in file-name order.
func BuiltIn() ([]Mode, error) {
	entries, err := builtinFiles.ReadDir(".")
	if err != nil {
		return nil, fmt.Errorf("listing the built-in modes: %w", err)
	}
	var modes []Mode
	for _, entry := range entries {
		name := entry.Name()
		src, err := builtinFiles.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("reading the built-in %s: %w", name, err)
		}
		m, err := Parse(name, src)
		if err != nil {
			return nil, err
		}
		modes = append(modes, m)
	}
	return modes, nil
}
