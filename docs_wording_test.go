package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// bannedDocTerms enforces the AGENTS.md documentation rules:
// "Do not include transport, protobuf, wire format, serialization, decoding,
// internal client, or state-management details." and "Do not instruct users to
// call jsondecode or jsonencode". Schema descriptions are covered through the
// generated docs/ files.
var bannedDocTerms = []struct {
	pattern *regexp.Regexp
	reason  string
}{
	{regexp.MustCompile(`(?i)\btransport\b`), "transport detail"},
	{regexp.MustCompile(`(?i)\bproto(buf|json)\b`), "protobuf detail"},
	{regexp.MustCompile(`(?i)\bwire format\b`), "wire format detail"},
	{regexp.MustCompile(`(?i)\bseriali[sz](e|ed|es|ing|ation)\b`), "serialization detail"},
	{regexp.MustCompile(`(?i)\bdecod(e|ed|es|ing)\b`), "decoding detail"},
	{regexp.MustCompile(`(?i)\binternal client\b`), "internal client detail"},
	{regexp.MustCompile(`(?i)\bstate[- ]management\b`), "state-management detail"},
	// Case-sensitive so the ordinary word "rest" is not flagged.
	{regexp.MustCompile(`\b(REST|gRPC|RPC)\b|\bConnect (protocol|RPC)\b`), "API transport detail"},
	// Lines inside code blocks are skipped, so examples may still call these.
	{regexp.MustCompile(`\bjson(en|de)code\b`), "instruction to call jsonencode/jsondecode"},
}

func TestDocsWordingFollowsAgentsRules(t *testing.T) {
	files := []string{"README.md"}
	for _, pattern := range []string{"docs/*.md", "docs/*/*.md", "templates/*.tmpl", "templates/*/*.tmpl"} {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, matches...)
	}
	if len(files) < 3 {
		t.Fatalf("expected README, docs, and templates; found %v", files)
	}

	for _, file := range files {
		f, err := os.Open(file) //nolint:gosec // paths come from fixed repository globs
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(f)
		inCode := false
		for line := 1; scanner.Scan(); line++ {
			text := scanner.Text()
			if strings.HasPrefix(strings.TrimSpace(text), "```") {
				inCode = !inCode
				continue
			}
			if inCode {
				continue
			}
			for _, term := range bannedDocTerms {
				if match := term.pattern.FindString(text); match != "" {
					t.Errorf("%s:%d: %q is %s, which AGENTS.md excludes from user-facing docs", file, line, match, term.reason)
				}
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
	}
}
