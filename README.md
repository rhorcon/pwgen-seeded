# pwgen-seeded

Deterministic password generator for scripts and lab exercises. Passwords are
drawn from a charset with a seeded PRNG, so the same seed always prints the
same output.

## Quick start

```
go install github.com/rhorcon/pwgen-seeded@latest
pwgen --length 20 --seed 3
```

The same seed always prints the same password, which keeps test fixtures and
teaching examples stable across runs.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--length` | `20` | Characters per password, 1..256. |
| `--seed` | `1` | PRNG seed; identical seeds give identical output. |
| `--charset` | letters + digits | Characters the generator draws from. |
| `--count` | `1` | Passwords printed, 1..1000, seed incremented per line. |
| `--batch` | `false` | Read `length seed [charset]` requests from stdin. |

## Batch input

`--batch` scans stdin line by line. Blank lines and lines starting with `#` are
skipped, and every remaining line is one request:

```
20 3
12 7 abcdef
# comment lines are ignored
```

Piping the same request file twice yields the same passwords:

```
pwgen --batch < requests.txt
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Every request succeeded. |
| `1` | At least one batch line was rejected; valid lines still print. |
| `2` | Bad flags or an invalid default request; nothing is generated. |

## Tests

```
go test ./...
```

Tests cover determinism, charset validation, batch parsing, and exit codes.

## Limits

The generator is not cryptographically secure. It is meant for reproducible
fixtures and classroom demos; use a CSPRNG for real credentials.

Released under the MIT license.
