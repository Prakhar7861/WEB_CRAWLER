# Web Crawler

A concurrent web crawler written in Go. It respects robots.txt, limits requests per host, and writes results to JSON. Includes a small login demo.

## Quick start

You need [Go](https://go.dev/dl/) installed. Use the version in `go.mod` or newer. Check yours with `go version`.

```
git clone https://github.com/Prakhar7861/WEB_CRAWLER.git
cd WEB_CRAWLER
go run ./cmd/crawler -url "https://books.toscrape.com" -depth 1 -max-pages 20
```

That's it. Go downloads the dependencies (goquery and robotstxt) automatically on the first run, and there are no API keys or config files.

To run the tests, or to build a standalone binary:

```
go test -race ./...
go build -o crawler ./cmd/crawler
./crawler -url "https://books.toscrape.com" -depth 1
```

The crawl writes `results.json` in the folder you run it from. Git ignores that file, so it won't be in a fresh clone.

## Usage

```
go run ./cmd/crawler \
  -url "https://books.toscrape.com" \
  -depth 1 -max-pages 50

go run ./cmd/crawler \
  -url "https://books.toscrape.com" \
  -depth 2 -workers 8 -delay 200ms -out out.json

go run ./cmd/logindemo
```

### Flags

- `-url` (required): start URL, http or https
- `-depth` (default `1`): how many links deep to follow
- `-workers` (default `4`): number of concurrent workers
- `-delay` (default `500ms`): minimum gap between requests to one host
- `-out` (default `results.json`): output file
- `-max-pages` (default `100`): hard cap on pages queued

Press Ctrl+C to stop early. Partial results are still written.

## Benchmark

![Benchmark: 1 worker took 17.2s, 10 workers took 4.7s](benchmark.png)

60 pages from books.toscrape.com, depth 1, no delay. Ten workers were about 3.7 times faster than one (17.2s vs 4.7s). The gain is below 10 times because the first page must finish before any links exist, and the server and network become the limit.

## Project structure

![Project structure](project-structure.png)

The entry points in `cmd/` are thin. All the real logic lives in `internal/crawler`, one file per concern, in the order the project was built.

## Design

![Crawler architecture](architecture.png)

### How the pieces fit together

1. **main** parses the flags, creates a context that Ctrl+C can cancel, and puts the start URL into the jobs channel.
2. **Workers** are N goroutines that pull jobs from that channel. Each one checks robots.txt, waits for its host's turn, fetches the page, and extracts the title and links.
3. **New links** go back into the jobs channel with depth plus one. Links already seen, from another host, past the depth limit, or over the page cap are dropped first.
4. **Results** flow into a second channel, and the collector gathers them in Run, then main writes results.json and prints the summary.
5. **Shared state** is what every worker touches: the visited set, the robots cache, the host limiter, and the pending counter. The first three are guarded by a mutex, and the counter is atomic.
6. **Finishing:** the pending counter goes up when a job is queued and down when it's fully processed. At zero the jobs channel closes, the workers exit, and the results channel closes.

The colours in the diagram show the three kinds of things: goroutines in green, channels in purple, and shared state in orange.

### Key decisions

- **URL normalisation:** links are resolved against the page, fragments dropped, scheme and host lowercased, trailing slashes trimmed, and http and https treated as the same page.
- **Visited set:** a mutex-protected map whose TryAdd checks and inserts in one step, so two workers never take the same URL.
- **Politeness:** robots.txt is fetched once per host and cached. A per-host limiter hands out request slots spaced by the delay.
- **Limits:** same host only, a depth limit, and a max-pages cap against crawler traps.
- **Shutdown:** Ctrl+C cancels a context passed into every request, workers drain the queue, and the results are written.
- **Logindemo:** uses a cookie jar, reads the CSRF token with goquery, posts the form, and checks for a logout link.

## Tests

```
go test -race ./...
```
