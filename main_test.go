package main

import (
	"bytes"
	"testing"
)

func TestReadLogs(t *testing.T) {
	b := bytes.NewBufferString("203.0.113.99 - - [28/Apr/2026:20:14:25 +0000] \"GET /healthz HTTP/1.1\" 200 4371 \"https://t.co/abc\" \"curl/8.4.0\" 0.005\n")

	entries, error := readLog(b)
	if error != nil {
		t.Errorf("Expected no errors, got %v instead.\n", error)
	}

	if len(entries) == 0 {
		t.Errorf("Expected entries to non empty")
	}
}
