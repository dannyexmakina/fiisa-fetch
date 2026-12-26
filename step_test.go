package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o666); err != nil {
		t.Fatal(err)
	}
}

func loadContent(t *testing.T, content string) (*step, error) {
	t.Helper()
	file := filepath.Join(t.TempDir(), stepFileName)
	writeFile(t, file, content)
	return loadStep(file)
}

func TestLoadStepRequestFile(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, "urls.yml", "- url: https://example.com/a.txt\n- url: https://example.com/\n  method: post\n")
	s, err := loadContent(t, "name: a\nsubcommand: fetch\ninput: urls.yml\noutput: ./output\ntimeout: 60s\nonerror: skip\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(s.requests) != 2 || s.requests[0].fileName != "example.com-a.txt" || s.requests[1].fileName != "example.com-" {
		t.Errorf("requests = %+v", s.requests)
	}
	if s.requests[0].method != "GET" || s.requests[1].method != "POST" || s.timeout != time.Minute || !s.skip {
		t.Errorf("step = %+v", s)
	}
}

func TestLoadStepRequests(t *testing.T) {
	s, err := loadContent(t, `name: a
subcommand: fetch
input:
  - url: https://example.com/a
    method: post
    params:
      number: 1
      flag: true
    basic:
      username: u
      password: 123
    cert:
      certfile: c.pem
      keyfile: k.pem
output: out
`)
	if err != nil {
		t.Fatal(err)
	}
	r := s.requests[0]
	if r.method != "POST" || r.Params["number"] != "1" || r.Params["flag"] != "true" || r.Basic.Password != "123" || r.Cert.KeyFile != "k.pem" {
		t.Errorf("request = %+v", r)
	}
	if s.skip || s.timeout != 0 {
		t.Errorf("step = %+v", s)
	}
}

func TestLoadStepErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, "empty.yml", "\n")
	writeFile(t, "array.yml", "[]\n")
	writeFile(t, "unknown.yml", "- url: https://a/b\n  heads: x\n")
	writeFile(t, "text.yml", "https://a/b\n")
	const list = "output: out\ninput:\n  - url: "
	for name, c := range map[string]struct{ content, message string }{
		"output missing":   {"input: empty.yml\n", MessageOutputMissing},
		"input missing":    {"output: out\n", MessageInputMissing},
		"input mapping":    {"output: out\ninput:\n  url: a\n", MessageInputInvalid},
		"input empty":      {"output: out\ninput: empty.yml\n", MessageInputEmpty},
		"input not found":  {"output: out\ninput: none.yml\n", "none.yml"},
		"file array empty": {"output: out\ninput: array.yml\n", MessageInputEmpty},
		"file unknown key": {"output: out\ninput: unknown.yml\n", "heads"},
		"file not array":   {"output: out\ninput: text.yml\n", "text.yml"},
		"onerror":          {"output: out\nonerror: ignore\n", MessageInvalidOnError},
		"timeout no unit":  {"output: out\ntimeout: 60\n", MessageInvalidTimeout},
		"timeout zero":     {"output: out\ntimeout: 0s\n", MessageInvalidTimeout},
		"unknown step key": {"output: out\ntimout: 1s\n", "timout"},
		"unknown key":      {list + "https://a/b\n    heads: x\n", "heads"},
		"method":           {list + "https://a/b\n    method: put\n", MessageInvalidMethod},
		"scheme":           {list + "ftp://a/b\n", MessageInvalidURL},
		"host":             {list + "https:///b\n", MessageInvalidURL},
		"response":         {"output: out\nresponse: all\n", MessageInvalidResponse},
		"request response": {list + "https://a/b\n    response: Header\n", MessageInvalidResponse},
		"duplicate scheme": {list + "https://a/b\n  - url: http://a/b\n", MessageDuplicateFileName},
		"duplicate":        {list + "https://a/b?c\n  - url: https://a/b/c\n", MessageDuplicateFileName},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := loadContent(t, c.content)
			if err == nil || !strings.Contains(err.Error(), c.message) {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestLoadStepResponse(t *testing.T) {
	const requests = "output: out\ninput:\n  - url: https://a/a\n  - url: https://a/b\n    response: header\n  - url: https://a/c\n    response: body\n"
	for step, want := range map[string]string{"": responseBody, "response: header\n": responseHeader, "response: body\n": responseBody} {
		s, err := loadContent(t, requests+step)
		if err != nil {
			t.Fatal(err)
		}
		for i, want := range []string{want, responseHeader, responseBody} {
			if got := s.requests[i].response; got != want {
				t.Errorf("%q: requests[%d].response = %q, want %q", step, i, got, want)
			}
		}
	}
}
