package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pwgen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	length := fs.Int("length", 20, "password length")
	seed := fs.Int64("seed", 1, "deterministic seed")
	charset := fs.String("charset", DefaultCharset, "characters to draw from")
	count := fs.Int("count", 1, "passwords to print")
	batch := fs.Bool("batch", false, "read requests from stdin")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	base := Options{Length: *length, Seed: *seed, Charset: *charset}
	if err := base.Validate(); err != nil {
		fmt.Fprintf(stderr, "pwgen: %v\n", err)
		return 2
	}

	if *batch {
		return runBatch(base, stdin, stdout, stderr)
	}

	passwords, err := GenerateMany(base, *count)
	if err != nil {
		fmt.Fprintf(stderr, "pwgen: %v\n", err)
		return 2
	}
	for _, pw := range passwords {
		fmt.Fprintln(stdout, pw)
	}
	return 0
}

// runBatch scans stdin line by line so large request files never sit in
// memory. Bad lines are reported and skipped; valid lines still print.
func runBatch(base Options, stdin io.Reader, stdout, stderr io.Writer) int {
	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	line := 0
	status := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		req, err := ParseRequest(text, base)
		if err != nil {
			fmt.Fprintf(stderr, "pwgen: line %d: %v\n", line, err)
			status = 1
			continue
		}
		pw, err := Generate(req)
		if err != nil {
			fmt.Fprintf(stderr, "pwgen: line %d: %v\n", line, err)
			status = 1
			continue
		}
		fmt.Fprintln(stdout, pw)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(stderr, "pwgen: read stdin: %v\n", err)
		return 1
	}
	return status
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
