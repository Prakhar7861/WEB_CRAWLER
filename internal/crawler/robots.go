package crawler

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sync"

	"github.com/temoto/robotstxt"
)

const userAgent = "web-crawler-learning-project"

var errDisallowed = errors.New("disallowed by robots.txt")

type Robots struct {
	mu    sync.Mutex
	cache map[string]*robotstxt.RobotsData
}

func NewRobots() *Robots {
	return &Robots{cache: make(map[string]*robotstxt.RobotsData)}
}

// Allowed reports whether the crawler may fetch rawURL.
func (r *Robots) Allowed(ctx context.Context, rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}

	r.mu.Lock()
	data, ok := r.cache[u.Host]
	r.mu.Unlock()

	if !ok {
		data = r.load(ctx, u)
		r.mu.Lock()
		r.cache[u.Host] = data
		r.mu.Unlock()
	}

	return data.TestAgent(u.RequestURI(), userAgent)
}

func (r *Robots) load(ctx context.Context, u *url.URL) *robotstxt.RobotsData {
	robotsURL := u.Scheme + "://" + u.Host + "/robots.txt"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, robotsURL, nil)
	if err != nil {
		return allowAll()
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := httpClient.Do(req)
	if err != nil {
		return allowAll()
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return allowAll()
	}

	data, err := robotstxt.FromStatusAndBytes(resp.StatusCode, body)
	if err != nil {
		return allowAll()
	}
	return data
}

func allowAll() *robotstxt.RobotsData {
	data, _ := robotstxt.FromBytes([]byte(""))
	return data
}
