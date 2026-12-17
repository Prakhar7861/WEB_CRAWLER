package crawler

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"
)

const maxBodyBytes = 5 << 20 // 5 MB

type FetchResult struct {
	URL    string
	Status int
	Body   []byte
	Err    error
}

var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

func Fetch(ctx context.Context, rawURL string) FetchResult {
	res := FetchResult{URL: rawURL}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		res.Err = err
		return res
	}
	req.Header.Set("User-Agent", "web-crawler-learning-project/1.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		res.Err = err
		return res
	}
	defer resp.Body.Close()

	res.Status = resp.StatusCode

	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "text/html") {
		return res
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		res.Err = err
		return res
	}
	res.Body = body
	return res
}
