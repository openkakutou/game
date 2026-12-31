package framecheck

import (
	"encoding/json"
	"fmt"
	"os"
)

// record is a figures file: per match, what a check measured.
type record[F any] struct {
	Matches map[string]F `json:"matches"`
}

// ReadRecord reads the figures of file.
func ReadRecord[F any](file string) (map[string]F, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var r record[F]
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return r.Matches, nil
}

// WriteRecord writes the figures to file.
func WriteRecord[F any](file string, figures map[string]F) error {
	data, err := json.MarshalIndent(record[F]{Matches: figures}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, append(data, '\n'), 0o644)
}
