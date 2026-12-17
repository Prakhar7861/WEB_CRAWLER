package crawler

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"time"
)

// Result has an error field, which JSON can't print well,
// so we convert to this shape first.
type jsonResult struct {
	URL       string `json:"url"`
	Status    int    `json:"status"`
	Title     string `json:"title"`
	LinkCount int    `json:"link_count"`
	Depth     int    `json:"depth"`
	Error     string `json:"error,omitempty"`
}

func WriteJSON(path string, results []Result) error {
	out := make([]jsonResult, 0, len(results))
	for _, r := range results {
		jr := jsonResult{
			URL:       r.URL,
			Status:    r.Status,
			Title:     r.Title,
			LinkCount: r.LinkCount,
			Depth:     r.Depth,
		}
		if r.Err != nil {
			jr.Error = r.Err.Error()
		}
		out = append(out, jr)
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Depth != out[j].Depth {
			return out[i].Depth < out[j].Depth
		}
		return out[i].URL < out[j].URL
	})

	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func PrintSummary(results []Result, elapsed time.Duration) {
	var errs, skipped int
	var broken []Result

	for _, r := range results {
		switch {
		case errors.Is(r.Err, errDisallowed):
			skipped++
		case r.Err != nil:
			errs++
			broken = append(broken, r)
		case r.Status >= 400:
			broken = append(broken, r)
		}
	}

	fmt.Println("---- summary ----")
	fmt.Printf("pages crawled:     %d\n", len(results)-skipped)
	fmt.Printf("fetch errors:      %d\n", errs)
	fmt.Printf("skipped by robots: %d\n", skipped)
	fmt.Printf("duration:          %s\n", elapsed.Round(time.Millisecond))

	fmt.Println("---- broken links ----")
	if len(broken) == 0 {
		fmt.Println("none")
		return
	}
	for _, r := range broken {
		if r.Err != nil {
			fmt.Printf("ERR  %s (%v)\n", r.URL, r.Err)
		} else {
			fmt.Printf("%d  %s\n", r.Status, r.URL)
		}
	}
}
