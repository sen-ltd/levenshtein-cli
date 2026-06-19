package levenshtein

import (
	"runtime"
	"testing"
)

func TestDistanceBasics(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"abc", "abc", 0},
		{"", "abc", 3},
		{"abc", "", 3},
		{"kitten", "sitting", 3}, // the textbook example
		{"flaw", "lawn", 2},
		{"gumbo", "gambol", 2},
		{"book", "back", 2},
		{"a", "b", 1},
	}
	for _, c := range cases {
		if got := Distance(c.a, c.b); got != c.want {
			t.Errorf("Distance(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestDistanceIsSymmetric(t *testing.T) {
	pairs := [][2]string{{"kitten", "sitting"}, {"flaw", "lawn"}, {"", "xyz"}}
	for _, p := range pairs {
		if Distance(p[0], p[1]) != Distance(p[1], p[0]) {
			t.Errorf("not symmetric for %q/%q", p[0], p[1])
		}
	}
}

func TestUnicodeAware(t *testing.T) {
	// é is 2 bytes in UTF-8; a byte-based algorithm would say 2, runes say 1.
	if d := Distance("café", "cafe"); d != 1 {
		t.Errorf(`Distance("café","cafe")=%d want 1 (rune-aware)`, d)
	}
	// Japanese: replace one character.
	if d := Distance("こんにちは", "こんばんは"); d != 2 {
		t.Errorf("Japanese distance=%d want 2", d)
	}
	// Emoji counts as one rune.
	if d := Distance("a🎉b", "ab"); d != 1 {
		t.Errorf("emoji distance=%d want 1", d)
	}
}

func TestSimilarity(t *testing.T) {
	if s := Similarity("abc", "abc"); s != 1.0 {
		t.Errorf("identical similarity=%v want 1.0", s)
	}
	if s := Similarity("", ""); s != 1.0 {
		t.Errorf("empty/empty similarity=%v want 1.0", s)
	}
	// "kitten"/"sitting": maxlen 7, distance 3 → (7-3)/7
	if s := Similarity("kitten", "sitting"); s < 0.571 || s > 0.572 {
		t.Errorf("similarity=%v want ~0.5714", s)
	}
	// completely different, same length → 0
	if s := Similarity("aaa", "bbb"); s != 0.0 {
		t.Errorf("disjoint similarity=%v want 0.0", s)
	}
}

func TestRankOrdersByDistance(t *testing.T) {
	got := Rank("kitten", []string{"sitting", "kitten", "mitten", "banana"}, 4)
	wantOrder := []string{"kitten", "mitten", "sitting", "banana"}
	for i, w := range wantOrder {
		if got[i].Candidate != w {
			t.Errorf("rank[%d]=%q want %q (full: %+v)", i, got[i].Candidate, w, got)
		}
	}
	if got[0].Distance != 0 {
		t.Errorf("best match distance=%d want 0", got[0].Distance)
	}
}

func TestRankTiesBrokenAlphabetically(t *testing.T) {
	// all distance 1 from "cat"
	got := Rank("cat", []string{"cot", "bat", "car"}, 2)
	want := []string{"bat", "car", "cot"}
	for i, w := range want {
		if got[i].Candidate != w {
			t.Errorf("tie order[%d]=%q want %q", i, got[i].Candidate, w)
		}
	}
}

func TestRankEmpty(t *testing.T) {
	if r := Rank("x", nil, 4); len(r) != 0 {
		t.Errorf("empty candidates should give empty result, got %d", len(r))
	}
}

// Rank must give identical results regardless of worker count — i.e. the
// concurrency is correct and deterministic (no races, no dropped indices).
func TestRankIsWorkerCountInvariant(t *testing.T) {
	cands := []string{"apple", "apply", "ample", "maple", "grape", "apples", "appl", "app", "z"}
	base := Rank("apple", cands, 1)
	for _, w := range []int{2, 3, 8, 100, runtime.NumCPU()} {
		got := Rank("apple", cands, w)
		if len(got) != len(base) {
			t.Fatalf("workers=%d: len %d != %d", w, len(got), len(base))
		}
		for i := range base {
			if got[i] != base[i] {
				t.Errorf("workers=%d differs at %d: %+v vs %+v", w, i, got[i], base[i])
			}
		}
	}
}
