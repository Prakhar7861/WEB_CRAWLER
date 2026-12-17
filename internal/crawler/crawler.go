package crawler

import (
	"context"
	"sync"
	"sync/atomic"
)

type Crawler struct {
	workers int
	visited *Visited
	robots  *Robots
	pending int64
	jobs    chan Job
	results chan Result
}

func New(workers int) *Crawler {
	return &Crawler{
		workers: workers,
		visited: NewVisited(),
		robots:  NewRobots(),
		jobs:    make(chan Job, 10000),
		results: make(chan Result, 100),
	}
}

func (c *Crawler) enqueue(j Job) {
	if !c.visited.TryAdd(j.URL) {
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
		c.process(ctx, job, maxDepth)
		c.done()
	}
}

func (c *Crawler) process(ctx context.Context, job Job, maxDepth int) {
	if !c.robots.Allowed(ctx, job.URL) {
		c.results <- Result{URL: job.URL, Depth: job.Depth, Err: errDisallowed}
		return
	}

	fr := Fetch(ctx, job.URL)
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
