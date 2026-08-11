package main

import (
	"math/big"
	"testing"
)

func TestFibTermsFirstTen(t *testing.T) {
	want := []string{"0", "1", "1", "2", "3", "5", "8", "13", "21", "34"}
	got := FibTerms(10, nil)
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].String() != want[i] {
			t.Fatalf("term %d = %s, want %s", i, got[i], want[i])
		}
	}
}

func TestFibTermsLimit(t *testing.T) {
	got := FibTerms(100, big.NewInt(50))
	if len(got) != 10 {
		t.Fatalf("len = %d, want 10", len(got))
	}
	if got[len(got)-1].String() != "34" {
		t.Fatalf("last = %s, want 34", got[len(got)-1])
	}
}

func TestFibTermsZeroCount(t *testing.T) {
	if got := FibTerms(0, nil); len(got) != 0 {
		t.Fatalf("len = %d, want 0", len(got))
	}
}

func TestFibTermsLimitZero(t *testing.T) {
	got := FibTerms(5, big.NewInt(0))
	if len(got) != 1 || got[0].String() != "0" {
		t.Fatalf("got %v, want [0]", got)
	}
}

func TestFibTermsLarge(t *testing.T) {
	got := FibTerms(101, nil)
	if len(got) != 101 {
		t.Fatalf("len = %d, want 101", len(got))
	}
	if got[100].String() != "354224848179261915075" {
		t.Fatalf("F(100) = %s", got[100])
	}
}
