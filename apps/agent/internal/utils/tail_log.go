package utils

import (
	"bytes"
	"os"
)

// TailLog returns the last `lines` non-empty lines of the given file.
// It is used by the IPC layer so the Desktop can show recent activity
// without duplicating log logic. If the file does not exist it returns
// an empty slice (no error), so a fresh install has a clean Dashboard.
func TailLog(path string, lines int) ([]string, error) {
	if lines <= 0 {
		lines = 100
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	// Walk backwards through bytes looking for newlines, keeping the last
	// `lines` newline-delimited chunks.
	// Non-empty lines only: consecutive newlines collapse.
	var result []string
	start := len(data)
	for i := len(data) - 1; i >= 0 && len(result) < lines; i-- {
		if data[i] == '\n' {
			line := bytes.TrimSpace(data[i+1 : start])
			if len(line) > 0 {
				result = append(result, string(line))
			}
			start = i
		}
	}
	if start > 0 {
		line := bytes.TrimSpace(data[:start])
		if len(line) > 0 && len(result) < lines {
			result = append(result, string(line))
		}
	}

	// result accumulated in reverse order; flip it.
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return result, nil
}
