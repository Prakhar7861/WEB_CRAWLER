package crawler

import "testing"

func TestNormalize(t *testing.T) {
	tests := []struct {
		name   string
		base   string
		href   string
		want   string
		wantOK bool
	}{
		{"https becomes http", "http://x.com", "https://x.com/a", "http://x.com/a", true},
		{"http vs https trailing slash", "http://x.com", "https://x.com/a/", "http://x.com/a", true},
		{"relative link", "http://x.com/dir/", "page.html", "http://x.com/dir/page.html", true},
		{"root relative link", "http://x.com/dir/page", "/other", "http://x.com/other", true},
		{"parent relative link", "http://x.com/a/b/", "../c", "http://x.com/a/c", true},
		{"fragment stripped", "http://x.com", "/a#top", "http://x.com/a", true},
		{"uppercase scheme and host", "http://x.com", "HTTP://X.COM/a", "http://x.com/a", true},
		{"path case preserved", "http://x.com", "/Abc", "http://x.com/Abc", true},
		{"many trailing slashes", "http://x.com", "/a///", "http://x.com/a", true},
		{"bare host", "http://x.com", "http://x.com", "http://x.com/", true},
		{"bare host with slash", "http://x.com", "http://x.com/", "http://x.com/", true},
		{"spaces trimmed", "http://x.com", "  /a  ", "http://x.com/a", true},
		{"empty href is the base page", "http://x.com/a", "", "http://x.com/a", true},
		{"mailto rejected", "http://x.com", "mailto:me@x.com", "", false},
		{"javascript rejected", "http://x.com", "javascript:void(0)", "", false},
		{"ftp rejected", "http://x.com", "ftp://x.com/file", "", false},
		{"no host rejected", "http://x.com", "http://", "", false},
		{"bad base rejected", "://bad", "/a", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Normalize(tc.base, tc.href)
			if ok != tc.wantOK || got != tc.want {
				t.Errorf("Normalize(%q, %q) = (%q, %v), want (%q, %v)",
					tc.base, tc.href, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}
