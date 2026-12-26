package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFileName(t *testing.T) {
	for rawURL, want := range map[string]string{
		"https://www.example.com/file1.txt":       "www.example.com-file1.txt",
		"HTTP://example.com:8080/a/b?c=1&d=%20#e": "example.com-8080-a-b-c=1&d=%20#e",
		"https://example.com/<>\"\\|*/日本語":        "example.com--------日本語",
		"https://example.com/?u=https://a/b":      "example.com--u=https---a-b",
		"https://user:pass@example.com/a":         "user-pass@example.com-a",
		"https://example.com/a.":                  "example.com-a-",
		"https://example.com/a ":                  "example.com-a-",
		"https://..":                              ".-",
	} {
		if got := fileName(rawURL); got != want {
			t.Errorf("%s: fileName = %q, want %q", rawURL, got, want)
		}
	}
}

func TestFileNameLength(t *testing.T) {
	name := "a-" + strings.Repeat("b", 253)
	if got := fileName("https://a/" + strings.Repeat("b", 253)); got != name {
		t.Errorf("255 bytes: fileName = %q", got)
	}
	long := "https://a/" + strings.Repeat("b", 254)
	got := fileName(long)
	if len(got) != 255 || got != name[:238]+"-"+shortHash(long) {
		t.Errorf("256 bytes: fileName = %q", got)
	}
	if other := fileName(long + "c"); other == got || other[:239] != got[:239] {
		t.Errorf("fileName = %q", other)
	}
	for _, padding := range []string{"", "b", "bb"} {
		if got := fileName("https://a/" + padding + strings.Repeat("日", 100)); !utf8.ValidString(got) || len(got) > 255 || len(got) < 253 {
			t.Errorf("fileName = %q, %d bytes", got, len(got))
		}
	}
}

func TestFetchLongURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "body")
	}))
	defer server.Close()
	dir := t.TempDir()
	r := testRequest(t, requestConfig{URL: server.URL + "/" + strings.Repeat("a", 1000)})
	if err := fetch(r, dir, 0); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 || len(entries[0].Name()) != 255 {
		t.Errorf("entries = %v", entries)
	}
}
