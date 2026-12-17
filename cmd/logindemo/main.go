package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const base = "http://quotes.toscrape.com"

func main() {
	jar, err := cookiejar.New(nil)
	if err != nil {
		fail(err)
	}
	client := &http.Client{Jar: jar, Timeout: 30 * time.Second}

	// 1. GET the login page and pull out the CSRF token.
	resp, err := client.Get(base + "/login")
	if err != nil {
		fail(err)
	}
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	resp.Body.Close()
	if err != nil {
		fail(err)
	}
	token, ok := doc.Find(`input[name="csrf_token"]`).Attr("value")
	if !ok {
		fail(fmt.Errorf("csrf token not found"))
	}
	fmt.Println("got csrf token:", token)

	// 2. POST the credentials. The site accepts any.
	form := url.Values{
		"csrf_token": {token},
		"username":   {"demo"},
		"password":   {"demo"},
	}
	resp, err = client.Post(base+"/login", "application/x-www-form-urlencoded",
		strings.NewReader(form.Encode()))
	if err != nil {
		fail(err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	// 3. Fetch the home page and look for a logout link.
	resp, err = client.Get(base + "/")
	if err != nil {
		fail(err)
	}
	defer resp.Body.Close()
	home, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		fail(err)
	}

	loggedIn := strings.Contains(strings.ToLower(home.Find(`a[href="/logout"]`).Text()), "logout")
	fmt.Println("logged in:", loggedIn)
	fmt.Println("first quote:", strings.TrimSpace(home.Find(".quote .text").First().Text()))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
