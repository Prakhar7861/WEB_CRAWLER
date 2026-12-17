package main

import (
	"context"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"time"
	"web-crawler/internal/crawler"
)

type Config struct {
	URL      string
	Depth    int
	Workers  int
	Delay    time.Duration
	Out      string
	MaxPages int
}

func parseFlags() (*Config, error) {
	cfg := &Config{}

	flag.StringVar(&cfg.URL, "url", "", "start URL to crawl")
	flag.IntVar(&cfg.Depth, "depth", 1, "max link depth")
	flag.IntVar(&cfg.Workers, "workers", 4, "number of concurrent workers")
	flag.DurationVar(&cfg.Delay, "delay", 500*time.Millisecond, "delay between requests per host")
	flag.StringVar(&cfg.Out, "out", "results.json", "output file")
	flag.IntVar(&cfg.MaxPages, "max-pages", 100, "max pages to crawl")
	flag.Parse()

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if c.URL == "" {
		return fmt.Errorf("-url is required")
	}
	u, err := url.Parse(c.URL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("-url must be a valid http or https URL")
	}
	if c.Workers < 1 {
		return fmt.Errorf("-workers must be at least 1")
	}
	if c.Depth < 0 {
		return fmt.Errorf("-depth cannot be negative")
	}
	if c.MaxPages < 1 {
		return fmt.Errorf("-max-pages must be at least 1")
	}
	if c.Delay < 0 {
		return fmt.Errorf("-delay cannot be negative")
	}
	return nil
}

func main() {
	cfg, err := parseFlags()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		flag.Usage()
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	start := time.Now()
	c := crawler.New(cfg.Workers, cfg.Delay, cfg.MaxPages)
	results := c.Run(ctx, cfg.URL, cfg.Depth)
	elapsed := time.Since(start)

	if ctx.Err() != nil {
		fmt.Println("\ninterrupted, saving partial results")
	}

	if err := crawler.WriteJSON(cfg.Out, results); err != nil {
		fmt.Fprintln(os.Stderr, "error writing output:", err)
		os.Exit(1)
	}

	crawler.PrintSummary(results, elapsed)
	fmt.Println("results written to", cfg.Out)
}
