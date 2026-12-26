package main

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode/utf8"
)

const maxFileNameBytes = 255

const hashLength = 16

const schemeSeparator = "://"

const tempPrefix = ".fiisa-fetch-"

var fileNameReplacer = strings.NewReplacer("/", "-", "<", "-", ">", "-", ":", "-", `"`, "-", `\`, "-", "|", "-", "?", "-", "*", "-")

func fileName(rawURL string) string {
	_, rest, _ := strings.Cut(rawURL, schemeSeparator)
	name := fileNameReplacer.Replace(rest)
	if len(name) > maxFileNameBytes {
		end := maxFileNameBytes - hashLength - 1
		for !utf8.RuneStart(name[end]) {
			end--
		}
		return name[:end] + "-" + shortHash(rawURL)
	}
	if strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		name = name[:len(name)-1] + "-"
	}
	return name
}

func tempFileName(name string) string {
	return tempPrefix + shortHash(name)
}

func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:hashLength]
}
