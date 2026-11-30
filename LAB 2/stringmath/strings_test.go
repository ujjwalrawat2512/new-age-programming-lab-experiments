package stringmath

import "testing"

func TestReverseUnicode(t *testing.T) {
	got := Reverse("Go✓")
	if got != "✓oG" {
		t.Fatalf("Reverse() = %q, want %q", got, "✓oG")
	}
}

func TestCountVowelsCaseInsensitive(t *testing.T) {
	got := CountVowels("AEiou - rhythm")
	if got != 5 {
		t.Fatalf("CountVowels() = %d, want 5", got)
	}
}
