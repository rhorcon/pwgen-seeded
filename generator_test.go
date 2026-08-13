package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestGenerateDeterministic(t *testing.T) {
	opts := Options{Length: 20, Seed: 3, Charset: DefaultCharset}
	first, err := Generate(opts)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	second, err := Generate(opts)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if first != second {
		t.Fatalf("expected repeatable output, got %q and %q", first, second)
	}
	if len([]rune(first)) != 20 {
		t.Fatalf("expected 20 runes, got %d", len([]rune(first)))
	}
	if strings.ContainsAny(first, " \t") {
		t.Fatalf("unexpected whitespace in %q", first)
	}
}

func TestGenerateUsesCharset(t *testing.T) {
	pw, err := Generate(Options{Length: 12, Seed: 5, Charset: "abc"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for _, r := range pw {
		if r != 'a' && r != 'b' && r != 'c' {
			t.Fatalf("rune %q outside charset in %q", r, pw)
		}
	}
}

func TestGenerateRejects(t *testing.T) {
	cases := []Options{
		{Length: 0, Seed: 1, Charset: DefaultCharset},
		{Length: 257, Seed: 1, Charset: DefaultCharset},
		{Length: 10, Seed: 1, Charset: "   "},
	}
	for _, tc := range cases {
		if _, err := Generate(tc); err == nil {
			t.Fatalf("expected error for %+v", tc)
		}
	}
}

func TestGenerateManyIncrementsSeed(t *testing.T) {
	base := Options{Length: 16, Seed: 10, Charset: DefaultCharset}
	got, err := GenerateMany(base, 3)
	if err != nil {
		t.Fatalf("GenerateMany: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 passwords, got %d", len(got))
	}
	if got[0] == got[1] {
		t.Fatalf("incremented seeds produced identical passwords")
	}
	if _, err := GenerateMany(base, 0); err == nil {
		t.Fatalf("expected count error")
	}
}

func TestParseRequest(t *testing.T) {
	base := DefaultOptions()
	req, err := ParseRequest("12 42", base)
	if err != nil {
		t.Fatalf("ParseRequest: %v", err)
	}
	if req.Length != 12 || req.Seed != 42 || req.Charset != base.Charset {
		t.Fatalf("unexpected request %+v", req)
	}
	req, err = ParseRequest("8 9 xyz", base)
	if err != nil {
		t.Fatalf("ParseRequest: %v", err)
	}
	if req.Charset != "xyz" || req.Length != 8 || req.Seed != 9 {
		t.Fatalf("unexpected request %+v", req)
	}
	if _, err := ParseRequest("nope 1", base); err == nil {
		t.Fatalf("expected parse error for bad length")
	}
}

func TestRunBatch(t *testing.T) {
	var out, errOut bytes.Buffer
	input := strings.NewReader("20 3\n\n# skip\n8 9 xyz\n")
	code := run([]string{"--batch"}, input, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 passwords, got %q", out.String())
	}
	if len([]rune(lines[0])) != 20 || len([]rune(lines[1])) != 8 {
		t.Fatalf("unexpected lengths in %q", out.String())
	}
}

func TestRunBatchReportsBadLine(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--batch"}, strings.NewReader("bad\n10 2\n"), &out, &errOut)
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if !strings.Contains(errOut.String(), "line 1") {
		t.Fatalf("expected line number in stderr, got %q", errOut.String())
	}
	if len(strings.TrimSpace(out.String())) != 10 {
		t.Fatalf("expected the valid request to print, got %q", out.String())
	}
}

func TestRunRejectsBadFlags(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--length", "0"}, strings.NewReader(""), &out, &errOut); code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}
