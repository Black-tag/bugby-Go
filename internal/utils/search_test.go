package utils

import "testing"

func TestNormalizeSearchTerm(t *testing.T) {
	if got := NormalizeSearchTerm("  admin  "); got != "admin" {
		t.Fatalf("trim: got %q", got)
	}
	if got := NormalizeSearchTerm(""); got != "" {
		t.Fatalf("empty: got %q", got)
	}
}