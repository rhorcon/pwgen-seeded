package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pwgen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	length := fs.Int("length", 20, "password length")
	seed := fs.Int64("seed", 1, "deterministic seed")
	charset := fs.String("charset", DefaultCharset, "characters to draw from")
	count := fs.Int("count", 1, "passwords to print")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	opts := Options{Length: *length, Seed: *seed, Charset: *charset}
	passwords, err := GenerateMany(opts, *count)
	if err != nil {
		fmt.Fprintf(stderr, "pwgen: %v\n", err)
		return 2
	}
	for _, pw := range passwords {
		fmt.Fprintln(stdout, pw)
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
