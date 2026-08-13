# CLI Currency Converter

## Goal

Build a command-line tool that converts an amount from one currency to another using a hardcoded set of exchange rates. The point of this project is to get comfortable with Go's basic mechanics: argument parsing, data structures, and — most importantly — Go's error-as-value pattern instead of exceptions.

## Functional Requirements

1. Accept three inputs: an amount, a source currency code, and a target currency code.
   - Example usage: `100 USD EUR`
2. Look up the conversion rate from a hardcoded map of currency pairs (or a base-currency rate table — your design choice).
3. Print the converted amount, formatted to 2 decimal places.
4. Handle bad input gracefully:
   - Non-numeric amount
   - Unsupported currency code
   - Missing arguments
   - No panics. No raw Go stack traces shown to the user. Print a clear, user-facing error message instead.

## Things to Research and Decide Yourself

Don't look up a finished tutorial solution — figure these out from Go docs/first principles, since the research is the actual learning:

- [ ] How does a Go program receive command-line arguments? (There's a basic package, and a more ergonomic one for named flags like `--from USD`.)
- [ ] What Go data structure represents "currency code → rate"? What's the one key difference from a Python dict / JS object?
- [ ] How do you define and return a custom error in Go, instead of throwing/catching?
- [ ] What's the Go convention for structuring even a tiny CLI repo? (`go mod init`, `package main`.)
- [ ] What should your module name actually be when you run `go mod init`, and why does Go care about this more than `npm init` cares about a package name?

## Repo Structure

```
currency-converter/
├── go.mod
├── main.go
└── README.md
```

## Definition of Done

- [ ] `go run main.go 100 USD EUR` prints a correctly converted amount
- [ ] Invalid amount input produces a clean error message, not a crash
- [ ] Unsupported currency code produces a clean error message, not a crash
- [ ] Missing arguments produce a clean error message, not a crash
- [ ] Code compiles with `go build` with no warnings
- [ ] `README.md` documents how to run the tool

## Concepts This Project Should Teach You

- Basic Go syntax: variables, functions, control flow
- Structs (if you choose to model a `Rate` or `Conversion` type)
- Maps
- The error-as-value pattern (`(result, error)` returns) instead of try/catch
- Go module basics (`go.mod`, `package main`)