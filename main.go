// Command lev computes Levenshtein edit distance and ranks candidates by
// similarity to a target string — a tiny fuzzy finder.
//
//	lev kitten sitting mitten        # distance from "kitten" to each
//	cat words.txt | lev --top 5 kitten   # rank stdin lines, show best 5
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/sen-ltd/levenshtein-cli/levenshtein"
)

func main() {
	top := flag.Int("top", 0, "show only the best N matches (0 = all)")
	workers := flag.Int("workers", runtime.NumCPU(), "concurrent workers")
	asJSON := flag.Bool("json", false, "output JSON")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: lev [flags] <target> [candidate...]")
		fmt.Fprintln(os.Stderr, "  with no candidates, reads them from stdin (one per line)")
		flag.PrintDefaults()
	}
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		flag.Usage()
		os.Exit(2)
	}
	target := args[0]
	candidates := args[1:]

	// No inline candidates → read them from stdin (fuzzy-finder mode).
	if len(candidates) == 0 {
		sc := bufio.NewScanner(os.Stdin)
		sc.Buffer(make([]byte, 1024*1024), 8*1024*1024)
		for sc.Scan() {
			line := sc.Text()
			if line != "" {
				candidates = append(candidates, line)
			}
		}
		if err := sc.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "error reading stdin:", err)
			os.Exit(1)
		}
	}

	if len(candidates) == 0 {
		fmt.Fprintln(os.Stderr, "no candidates given")
		os.Exit(2)
	}

	ranked := levenshtein.Rank(target, candidates, *workers)
	if *top > 0 && *top < len(ranked) {
		ranked = ranked[:*top]
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(ranked)
		return
	}

	// Aligned table: distance, similarity %, candidate.
	w := 0
	for _, r := range ranked {
		if n := len([]rune(r.Candidate)); n > w {
			w = n
		}
	}
	for _, r := range ranked {
		fmt.Printf("%-*s  dist=%-3d  %5.1f%%\n", w, r.Candidate, r.Distance, r.Similarity*100)
	}
}
