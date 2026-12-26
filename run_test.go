package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestRunStep(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, r.URL.Path)
	}))
	defer server.Close()
	for name, c := range map[string]struct {
		urls, onError string
		code          int
		saved         []string
	}{
		"success": {"/a\n/b\n", "stop", 0, []string{"a", "b"}},
		"stop":    {"/a\n/missing\n/b\n", "stop", 1, []string{"a"}},
		"skip":    {"/a\n/missing\n/b\n", "skip", 1, []string{"a", "b"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeFile(t, "urls.yml", strings.ReplaceAll(c.urls, "/", "- url: "+server.URL+"/"))
			writeFile(t, stepFileName, "input: urls.yml\noutput: ./x/output\nonerror: "+c.onError+"\n")
			if code := runStep("."); code != c.code {
				t.Errorf("code = %d", code)
			}
			entries, err := os.ReadDir("x/output")
			if err != nil || len(entries) != len(c.saved) {
				t.Fatalf("entries = %v, err = %v", entries, err)
			}
			for _, name := range c.saved {
				if content, err := os.ReadFile("x/output/" + fileName(server.URL+"/"+name)); err != nil || string(content) != "/"+name {
					t.Errorf("content = %s, err = %v", content, err)
				}
			}
		})
	}
}

func TestRunStepWithoutStepFile(t *testing.T) {
	if code := runStep(t.TempDir()); code != 1 {
		t.Errorf("code = %d", code)
	}
}
