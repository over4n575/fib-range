package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunDefault(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errOut.String())
	}
	lines := strings.Fields(out.String())
	if len(lines) != 10 || lines[0] != "0" || lines[9] != "34" {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRunLimitAfterCount(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"100", "--limit", "50"}, &out, &errOut); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errOut.String())
	}
	lines := strings.Fields(out.String())
	if len(lines) != 10 || lines[len(lines)-1] != "34" {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRunUnknownFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--nope"}, &out, &errOut); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "unknown flag") {
		t.Fatalf("stderr = %q", errOut.String())
	}
}

func TestRunHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--help"}, &out, &errOut); code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "usage: fib") {
		t.Fatalf("stdout = %q", out.String())
	}
}

func TestParseArgsRejectsNegativeCount(t *testing.T) {
	if _, err := parseArgs([]string{"-1"}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestParseArgsRejectsNegativeLimit(t *testing.T) {
	if _, err := parseArgs([]string{"5", "--limit", "-2"}); err == nil {
		t.Fatal("expected an error")
	}
}
