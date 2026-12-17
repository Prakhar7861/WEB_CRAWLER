package crawler

import (
	"context"
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

type Crawler struct {
	workers  int
	maxPages int64
	queued   int64
	host     string
	limiter  *Limiter
	visited  *Visited
	robots   *Robots
	pending  int64
	jobs     chan Job
	results  chan Result
}

func New(workers int, delay time.Duration, maxPages int) *Crawler {
	return &Crawler{
		workers:  workers,
		maxPages: int64(maxPages),
		limiter:  NewLimiter(delay),
		visited:  NewVisited(),
		robots:   NewRobots(),
		jobs:     make(chan Job, 10000),
		results:  make(chan Result, 100),
	}
}

func (c *Crawler) enqueue(j Job) {
	u, err := url.Parse(j.URL)
	if err != nil || u.Host != c.host {
		return
	}
	if !c.visited.TryAdd(j.URL) {
		return
	}
	if atomic.AddInt64(&c.queued, 1) > c.maxPages {
		return
	}
	atomic.AddInt64(&c.pending, 1)
	c.jobs <- j
}

func (c *Crawler) done() {
	if atomic.AddInt64(&c.pending, -1) == 0 {
		close(c.jobs)
	}
}

// Run crawls from startURL down to maxDepth and returns all results.
func (c *Crawler) Run(ctx context.Context, startURL string, maxDepth int) []Result {
	var wg sync.WaitGroup
	for i := 0; i < c.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.worker(ctx, maxDepth)
		}()
	}

	start, ok := Normalize(startURL, "")
	if !ok {
		start = startURL
	}

	su, _ := url.Parse(start)
	c.host = su.Host

	c.enqueue(Job{URL: start, Depth: 0})

	go func() {
		wg.Wait()
		close(c.results)
	}()

	var all []Result
	for r := range c.results {
		all = append(all, r)
	}
	return all
}

func (c *Crawler) worker(ctx context.Context, maxDepth int) {
	for job := range c.jobs {
		if ctx.Err() == nil {
			c.process(ctx, job, maxDepth)
		}
		c.done() // always call done, even when skipping, so pending drains to zero
	}
}

func (c *Crawler) process(ctx context.Context, job Job, maxDepth int) {
	if !c.robots.Allowed(ctx, job.URL) {
		c.results <- Result{URL: job.URL, Depth: job.Depth, Err: errDisallowed}
		return
	}

	u, _ := url.Parse(job.URL)
	if err := c.limiter.Wait(ctx, u.Host); err != nil {
		return // cancelled while waiting
	}

	fr := Fetch(ctx, job.URL)
	if ctx.Err() != nil {
		return // cancelled mid-fetch, so drop this half-finished page
	}
	res := Result{URL: job.URL, Status: fr.Status, Depth: job.Depth, Err: fr.Err}

	if fr.Err == nil && fr.Body != nil {
		html := string(fr.Body)
		res.Title = ExtractTitle(html)
		links := ExtractLinks(job.URL, html)
		res.LinkCount = len(links)

		if job.Depth < maxDepth {
			for _, l := range links {
				c.enqueue(Job{URL: l, Depth: job.Depth + 1})
			}
		}
	}
	c.results <- res
}
