# Web Crawler

A concurrent web crawler written in Go. It respects robots.txt, limits requests per host, and writes results to JSON. Includes a small login demo.

## Usage

```
go run ./cmd/crawler -url "https://books.toscrape.com" -depth 1 -max-pages 50
go run ./cmd/crawler -url "https://books.toscrape.com" -depth 2 -workers 8 -delay 200ms -out out.json
go run ./cmd/logindemo
```

| Flag | Default | Meaning |
|---|---|---|
| -url | required | start URL (http or https) |
| -depth | 1 | how many links deep to follow |
| -workers | 4 | number of concurrent workers |
| -delay | 500ms | minimum gap between requests to one host |
| -out | results.json | output file |
| -max-pages | 100 | hard cap on pages queued |

Press Ctrl+C to stop early. Partial results are still written.

## Benchmark

60 pages from books.toscrape.com, depth 1, no delay.

| Workers | Duration |
|---|---|
| 1 | 17.2s |
| 10 | 4.7s |

Ten workers were about 3.7 times faster. The gain is below 10 times because the first page must finish before any links exist, and the server and network become the limit.

## Design

- **URL normalisation:** links are resolved against the page, fragments dropped, scheme and host lowercased, trailing slashes trimmed, and http and https treated as the same page.
- **Visited set:** a mutex-protected map whose TryAdd checks and inserts in one step, so two workers never take the same URL.
- **Worker pool:** workers read from a jobs channel. A pending counter goes up when a job is queued and down when it is fully processed. At zero the jobs channel is closed, which ends the workers and then the results channel.
- **Politeness:** robots.txt is fetched once per host and cached. A per-host limiter hands out request slots spaced by the delay.
- **Limits:** same host only, a depth limit, and a max-pages cap against crawler traps.
- **Shutdown:** Ctrl+C cancels a context passed into every request, workers drain the queue, and the results are written.
- **Logindemo:** uses a cookie jar, reads the CSRF token with goquery, posts the form, and checks for a logout link.

## Tests

```
go test -race ./...
```
