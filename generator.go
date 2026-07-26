package main

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
)

// Charset presets keep the generator dependency free while still covering
// the usual letter and digit mixes.
const (
	LowerCharset   = "abcdefghijklmnopqrstuvwxyz"
	UpperCharset   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	DigitCharset   = "0123456789"
	SymbolCharset  = "!@#$%^&*()-_=+"
	DefaultCharset = LowerCharset + UpperCharset + DigitCharset
)

// Bounds protect callers from runaway allocations in batch mode.
const (
	MinLength = 1
	MaxLength = 256
)

var (
	ErrEmptyCharset = errors.New("charset must not be empty")
	ErrBadLength    = fmt.Errorf("length must be between %d and %d", MinLength, MaxLength)
	ErrBadCount     = errors.New("count must be between 1 and 1000")
)

// Options describes one generation request.
type Options struct {
	Length  int
	Seed    int64
	Charset string
}

// DefaultOptions returns the settings used when a flag is omitted.
func DefaultOptions() Options {
	return Options{Length: 20, Seed: 1, Charset: DefaultCharset}
}

// Validate rejects requests that would produce useless output.
func (o Options) Validate() error {
	if o.Length < MinLength || o.Length > MaxLength {
		return ErrBadLength
	}
	if strings.TrimSpace(o.Charset) == "" {
		return ErrEmptyCharset
	}
	return nil
}

// Generate returns a password derived only from the seed and the charset.
func Generate(o Options) (string, error) {
	if err := o.Validate(); err != nil {
		return "", err
	}
	runes := []rune(o.Charset)
	source := rand.New(rand.NewSource(o.Seed))
	var b strings.Builder
	b.Grow(o.Length)
	for i := 0; i < o.Length; i++ {
		b.WriteRune(runes[source.Intn(len(runes))])
	}
	return b.String(), nil
}

// GenerateMany repeats the request with an incremented seed per password so
// a batch stays reproducible without repeating the first result.
func GenerateMany(o Options, count int) ([]string, error) {
	if count < 1 || count > 1000 {
		return nil, ErrBadCount
	}
	out := make([]string, 0, count)
	for i := 0; i < count; i++ {
		next := o
		next.Seed = o.Seed + int64(i)
		pw, err := Generate(next)
		if err != nil {
			return nil, err
		}
		out = append(out, pw)
	}
	return out, nil
}

// ParseRequest reads "length seed [charset]" from a batch line and fills the
// remaining fields from base. Callers skip blank and comment lines.
func ParseRequest(line string, base Options) (Options, error) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return base, errors.New("empty request line")
	}
	out := base
	if _, err := fmt.Sscanf(fields[0], "%d", &out.Length); err != nil {
		return base, fmt.Errorf("length %q: %w", fields[0], err)
	}
	if len(fields) > 1 {
		if _, err := fmt.Sscanf(fields[1], "%d", &out.Seed); err != nil {
			return base, fmt.Errorf("seed %q: %w", fields[1], err)
		}
	}
	if len(fields) > 2 {
		out.Charset = fields[2]
	}
	return out, out.Validate()
}
