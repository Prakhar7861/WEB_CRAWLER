package crawler

import (
	"reflect"
	"testing"
)

func TestExtractLinks(t *testing.T) {
	tests := []struct {
		name string
		base string
		html string
		want []string
	}{
		{
			"relative links",
			"http://x.com/dir/",
			`<a href="a.html">A</a><a href="/b">B</a>`,
			[]string{"http://x.com/dir/a.html", "http://x.com/b"},
		},
		{
			"duplicate links",
			"http://x.com",
			`<a href="/a">1</a><a href="/a/">2</a><a href="https://x.com/a">3</a>`,
			[]string{"http://x.com/a"},
		},
		{
			"fragments stripped",
			"http://x.com",
			`<a href="/a#top">1</a><a href="/a#bottom">2</a>`,
			[]string{"http://x.com/a"},
		},
		{
			"bad schemes dropped",
			"http://x.com",
			`<a href="mailto:me@x.com">m</a><a href="javascript:void(0)">j</a><a href="/ok">ok</a>`,
			[]string{"http://x.com/ok"},
		},
		{
			"anchor without href",
			"http://x.com",
			`<a name="top">no href</a>`,
			nil,
		},
		{
			"empty page",
			"http://x.com",
			``,
			nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ExtractLinks(tc.base, tc.html)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestExtractTitle(t *testing.T) {
	tests := []struct {
		name string
		html string
		want string
	}{
		{"normal title", `<html><head><title>Hello</title></head></html>`, "Hello"},
		{"whitespace trimmed", `<title>
		  Spaced out  </title>`, "Spaced out"},
		{"title with numbers", `<title>Top 10 in 2026</title>`, "Top 10 in 2026"},
		{"missing title", `<html><body>hi</body></html>`, ""},
		{"empty page", ``, ""},
		{"first title wins", `<title>One</title><title>Two</title>`, "One"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ExtractTitle(tc.html); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
