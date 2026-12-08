package main

import (
	"bytes"
	"testing"
)

func TestRunRejectsSmallMaxBytes(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--max-bytes", "1"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}
