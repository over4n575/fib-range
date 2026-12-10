package main

import (
	"bytes"
	"testing"
)

func TestRunRejectsNegativeLimit(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"5", "--limit", "-2"}, &out, &errOut); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", out.String())
	}
	if !bytes.Contains(errOut.Bytes(), []byte("limit must be zero or greater")) {
		t.Fatalf("stderr = %q", errOut.String())
	}
}
