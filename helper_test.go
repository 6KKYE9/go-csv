package main

import (
	"os"
	"testing"
)

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

func readFile(t *testing.T, path string) [][]string {
	t.Helper()
	recs, err := readRows(path)
	if err != nil {
		t.Fatal(err)
	}
	return recs
}
