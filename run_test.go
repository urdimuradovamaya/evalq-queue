package main

import (
	"io"
	"path/filepath"
	"testing"
)

func TestRunRejectsZeroLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "evalq.json")
	err := run([]string{"run", "--limit", "0", "--queue", path}, io.Discard)
	if err == nil {
		t.Fatal("expected an error for --limit 0")
	}
}

func TestRunOnEmptyQueue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "evalq.json")
	if err := run([]string{"run", "--limit", "3", "--queue", path}, io.Discard); err != nil {
		t.Fatalf("run on empty queue: %v", err)
	}
}
