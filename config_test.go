package main

import (
	"slices"
	"testing"

	"github.com/dannyexmakina/fiisa-core"
)

func TestFetchStepNames(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, "a.yml", "version: 1\nrequirement:\n  tools: [sh]\nsteps:\n  - name: a\n    subcommand: fetch\n  - name: b\n    run: [sh]\n  - name: c\n    subcommand: fetch\n")
	writeFile(t, "b.yml", "version: 1\nrequirement:\n  tools: [sh]\nsteps:\n  - name: b\n    run: [sh]\n")
	for name, c := range map[string]struct {
		file        string
		names, want []string
		code        int
	}{
		"all":       {"a.yml", nil, []string{"a", "c"}, 0},
		"selected":  {"a.yml", []string{"c"}, []string{"c"}, 0},
		"not fetch": {"a.yml", []string{"a", "b"}, nil, CodeNotFetchStep},
		"not found": {"a.yml", []string{"x"}, nil, fiisa.CodeStepNotFound},
		"none":      {"b.yml", nil, nil, CodeNoFetchStep},
	} {
		t.Run(name, func(t *testing.T) {
			d, e := fiisa.LoadConfig(c.file)
			if e != nil {
				t.Fatal(e)
			}
			got, e := fetchStepNames(d, c.names)
			code := 0
			if e != nil {
				code = e.Code
			}
			if !slices.Equal(got, c.want) || code != c.code {
				t.Errorf("names = %v, e = %v", got, e)
			}
		})
	}
}
