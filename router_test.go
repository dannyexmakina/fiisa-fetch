package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dannyexmakina/fiisa-core"
)

func TestExecute(t *testing.T) {
	t.Chdir(t.TempDir())
	for name, c := range map[string]struct {
		args []string
		code int
		out  string
	}{
		"usage":           {nil, 0, "run"},
		"unknown command": {[]string{"x"}, fiisa.CodeUnknownCommand, "Usage:"},
		"unknown flag":    {[]string{"run", "--x"}, fiisa.CodeInvalidFlag, ""},
		"no config":       {[]string{"run", "-c", "none.yml"}, fiisa.CodeConfigFileNotFound, ""},
		"step":            {[]string{"--current", "a", "--prev", "b", "--cachedir", "/none"}, 1, ""},
	} {
		t.Run(name, func(t *testing.T) {
			var out, errorOutput bytes.Buffer
			if code := execute(c.args, fiisa.NewTerminal(&out, &errorOutput)); code != c.code || !strings.Contains(out.String(), c.out) {
				t.Errorf("code = %d, out = %s, err = %s", code, out.String(), errorOutput.String())
			}
		})
	}
}
