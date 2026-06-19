// Package levenshtein computes edit distance and ranks candidates by
// similarity. Unicode-correct (operates on runes, not bytes) and memory-lean
// (two-row dynamic programming, O(min(m,n)) space).
package levenshtein

import (
	"sort"
	"sync"
)

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}

// Distance returns the Levenshtein edit distance between a and b — the
// minimum number of single-character insertions, deletions, or substitutions
// to turn one into the other.
//
// Two implementation points:
//   - It compares []rune, not bytes, so "café" vs "cafe" is 1 (not 2, which
//     a byte comparison of the 2-byte é would give), and CJK text works.
//   - It keeps only two rows of the DP matrix and makes the inner row the
//     shorter string, so memory is O(min(len(a), len(b))) instead of O(m*n).
func Distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	// Make rb the shorter operand → the rolling rows are as small as possible.
	if len(ra) < len(rb) {
		ra, rb = rb, ra
	}
	if len(rb) == 0 {
		return len(ra)
	}

	prev := make([]int, len(rb)+1)
	curr := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= len(ra); i++ {
		curr[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			curr[j] = min3(
				prev[j]+1,      // deletion
				curr[j-1]+1,    // insertion
				prev[j-1]+cost, // substitution / match
			)
		}
		prev, curr = curr, prev // O(1) row swap, reuse the buffer
	}
	return prev[len(rb)]
}

// Similarity maps the edit distance onto [0, 1]: 1.0 means identical, 0.0
// means nothing in common. Defined as (maxLen - distance) / maxLen using
// rune lengths. Two empty strings are defined as identical (1.0).
func Similarity(a, b string) float64 {
	la, lb := len([]rune(a)), len([]rune(b))
	max := la
	if lb > max {
		max = lb
	}
	if max == 0 {
		return 1.0
	}
	return float64(max-Distance(a, b)) / float64(max)
}

// Scored is one candidate's result against the target.
type Scored struct {
	Candidate  string  `json:"candidate"`
	Distance   int     `json:"distance"`
	Similarity float64 `json:"similarity"`
}

// Rank computes the distance from target to every candidate concurrently and
// returns them sorted by distance (ascending), ties broken alphabetically.
//
// The concurrency is deliberately simple and race-free: each worker pulls an
// index off a channel and writes only to results[i] for that index. Distinct
// indices mean distinct memory, so no mutex is needed around the slice — the
// classic Go "partition the output by index" pattern.
//
// workers <= 0 falls back to 1.
func Rank(target string, candidates []string, workers int) []Scored {
	results := make([]Scored, len(candidates))
	if len(candidates) == 0 {
		return results
	}
	if workers <= 0 {
		workers = 1
	}
	if workers > len(candidates) {
		workers = len(candidates)
	}

	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results[i] = Scored{
					Candidate:  candidates[i],
					Distance:   Distance(target, candidates[i]),
					Similarity: Similarity(target, candidates[i]),
				}
			}
		}()
	}
	for i := range candidates {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].Distance != results[j].Distance {
			return results[i].Distance < results[j].Distance
		}
		return results[i].Candidate < results[j].Candidate
	})
	return results
}
