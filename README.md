# levenshtein-cli (`lev`)

A tiny fuzzy finder for the terminal, in Go. Computes **Levenshtein edit
distance** and ranks candidates by similarity — Unicode-correct, memory-lean,
and concurrent.

```
$ lev kitten sitting mitten kitten banana
kitten   dist=0    100.0%
mitten   dist=1     83.3%
sitting  dist=3     57.1%
banana   dist=6      0.0%

$ printf 'apple\napply\nmaple\ngrape\n' | lev --top 3 apple
apple  dist=0   100.0%
apply  dist=1    80.0%
maple  dist=2    60.0%
```

## Build & run

No live demo — it's a CLI. Build with Go, or run the container.

```sh
go test ./... -race      # unit tests + race detector
go run . kitten sitting  # 1
```

Or via Docker (static binary, non-root):

```sh
docker build -t lev .
docker run --rm lev kitten sitting mitten
cat words.txt | docker run --rm -i lev --top 5 needle   # fuzzy-find from a list
```

## Three hinges

### 1. Two-row DP → O(min(m,n)) memory

The full Levenshtein DP is an (m+1)×(n+1) matrix, but each cell only depends
on the row above and the cell to the left. So you keep **two rows** and roll
them — and by making the inner row the *shorter* string, memory is
O(min(m,n)), not O(m·n):

```go
if len(ra) < len(rb) { ra, rb = rb, ra } // shorter string drives row width
prev := make([]int, len(rb)+1)
curr := make([]int, len(rb)+1)
// ... fill curr from prev ...
prev, curr = curr, prev                   // O(1) swap, buffer reused
```

### 2. Unicode correctness: runes, not bytes

`é` is two bytes in UTF-8. A byte-based distance says `café` → `cafe` is 2;
the correct answer is 1. Operating on `[]rune` fixes this and makes CJK and
emoji work:

```go
if d := Distance("café", "cafe"); d != 1 { ... }       // 1, not 2
if d := Distance("こんにちは", "こんばんは"); d != 2 { ... } // 2
if d := Distance("a🎉b", "ab"); d != 1 { ... }          // 1 (emoji = 1 rune)
```

### 3. Race-free concurrency by index partitioning

`Rank` fans the distance computations out across workers. The trick that
avoids a mutex: each worker writes only to `results[i]` for the index it
pulled off the channel. Distinct indices → distinct memory → no data race.

```go
for w := 0; w < workers; w++ {
    go func() {
        for i := range jobs { results[i] = score(i) } // only results[i]
    }()
}
```

Correctness is pinned by a test that asserts the ranking is **identical for
any worker count** (1, 2, 8, 100, NumCPU), and the suite runs under `go test
-race`.

## Usage

```
lev [flags] <target> [candidate...]
  --top N       show only the best N matches (0 = all)
  --workers N   concurrent workers (default: NumCPU)
  --json        output JSON
```

With no inline candidates, `lev` reads them from stdin (one per line).

## Architecture

```
levenshtein/levenshtein.go  — Distance, Similarity, Rank (stdlib only)
main.go                     — CLI (args or stdin), table / JSON output
```

Zero external dependencies. Tests live in `levenshtein/levenshtein_test.go`.

## License

MIT

<!-- sen-publish:links -->
## Links

- 📝 記事: https://qiita.com/sen-ltd/items/48588109b63377e3fc8e
- 📝 dev.to: https://dev.to/sendotltd/a-fuzzy-finder-cli-in-go-two-row-edit-distance-unicode-correctness-and-mutex-free-concurrency-2209
<!-- /sen-publish:links -->
