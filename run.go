package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func runStep(currentDir string) int {
	s, err := loadStep(filepath.Join(currentDir, stepFileName))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := os.MkdirAll(s.output, 0o777); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	result := 0
	for _, r := range s.requests {
		if err := fetch(r, s.output, s.timeout); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", r.url.Redacted(), err)
			result = 1
			if !s.skip {
				return result
			}
			continue
		}
		fmt.Println(filepath.Join(s.output, r.fileName))
	}
	return result
}
