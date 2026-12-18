# How We Write Go

There are plenty of resources on the internet for how to write Go code. This
guide applies those rules to Spotter (`googleapis/gapic-showcase`).

It covers the most important tools, patterns, and conventions to help you write
readable, idiomatic, and testable Go code in every pull request.

## Writing Effective Go

One of the core philosophies of Go is that
[clear is better than clever](https://www.youtube.com/watch?v=PAAkCSZUG1c&t=875s&ab_channel=TheGoProgrammingLanguage),
a principle captured in
[Go Proverbs](https://go-proverbs.github.io/).

While
[simplicity is complicated](https://go.dev/talks/2015/simplicity-is-complicated.slide#1),
simple, readable Go is achievable by following established community
conventions:

- [Effective Go](https://go.dev/doc/effective_go): The canonical guide to
  writing idiomatic Go code.
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments): Common
  feedback and best practices used in Go code reviews.
- [Google's Go Style Guide](https://google.github.io/styleguide/go/decisions):
  Google's guidance on Go style and design decisions.
- [Idiomatic Go](https://dmitri.shuralyov.com/idiomatic-go): Common rules and
  conventions for writing idiomatic Go.

## API Surface & Naming

### Minimize exported symbols

Keep types, functions, constants, and variables unexported unless they are
intentionally part of a package's public contract or required by another
package (for example, `cmd/` entrypoints). Unexported symbols reduce cognitive
load for reviewers, make refactoring safe, and let `staticcheck` catch dead code.

### Capitalization and underscores

For brands or words with more than 1 capital letter, lowercase all letters when
unexported:
- **Good**: `oauthToken`, `githubClient`, `grpcAddr`
- **Bad**: `oAuthToken`, `gitHubClient`

Do not use underscores in Go helper, function, variable, or package names.
Only top-level test functions such as `TestSendMessage_Error` may use an
underscore to separate the function under test from the scenario suffix. Inline
trivial one-line helpers instead of wrapping single standard-library calls.

### Comments

Comments for humans always have a single space after the slashes:
- **Good**: `// This is a comment.`
- **Bad**: `//This is a comment.`

### Explain "why", not just "what"

Comments should explain the rationale behind non-obvious decisions, workarounds,
or edge cases:
- If implementing a workaround for a dependency or toolchain bug, include a
  link to the issue tracker.
- Use comments to explain nuanced generic helpers or subtle concurrency
  invariants.

```go
// We use a pointer generic here so we can reset the variable in-place
// to release memory early. See https://github.com/example/repo/issues/123.
func reset[T any](ptr *T) { ... }
```

### Keep implementation details out of doc comments

Doc comments (comments preceding exported or unexported package declarations)
should explain *what* the symbol does and its contract. Technical implementation
details or historical context belong inside the function body, not in the doc
comment.

```go
// formatProto formats a protobuf payload using the canonical JSON encoder.
func formatProto(msg proto.Message) ([]byte, error) {
	// Wait to set Multiline until after validation so single-line diagnostics remain compact.
	...
}
```

### Collection Names

Use singular form for collection package and folder names:
- **Good**: `example/`, `image/`, `server/`
- **Bad**: `examples/`, `images/`, `servers/`

### Consistent Spelling

Use consistent spelling following [Go Wiki: Spelling](https://go.dev/wiki/Spelling):
- **Good**: `unmarshaling`, `marshaling`, `canceled`
- **Bad**: `unmarshalling`, `marshalling`, `cancelled`

### Package Names

Follow these two principles when naming packages:

1. **Avoid redundancy.** Go uses package names to provide context, so avoid
   repeating the package name within exported types or functions.
   - **Good**: `git.ShowFile`, `client.New`
   - **Bad**: `git.GitShowFile`, `client.NewClient`
2. **Describe the purpose.** Good package names are short and descriptive. Avoid
   generic names like `common`, `helper`, or `util` for new packages.

## Go Doc Comments

Doc comments appear immediately before top-level `package`, `const`, `func`,
`type`, and `var` declarations with no intervening newlines. Every exported
(capitalized) identifier should have a doc comment.

See [Go Doc Comments](https://go.dev/doc/comment) for formatting details.

## Writing Go

### Handling Errors

Go doesn't use exceptions.
[Errors are returned as values](https://go.dev/blog/errors-are-values) and must
be explicitly checked. See the [Go Wiki on Errors](https://go.dev/wiki/Errors).

- Prefer `errors.Is(err, fs.ErrNotExist)` over `os.IsNotExist(err)`, and prefer
  `fs.ErrNotExist` over `os.ErrNotExist`.
- Do not combine `err == nil` with other conditions; check `err != nil`
  explicitly and handle errors cleanly.
- Do not add redundant nil checks before `errors.Is` or `errors.AsType`.
- When writing files, check errors returned by `Close()` inside a `defer` using
  named returns, or prefer `os.WriteFile` for complete files.

### Export sentinel errors

If a package exposes public functions that return sentinel errors callers may
match, export and document those errors so callers can inspect them with
`errors.Is`. Package-internal sentinel errors may remain unexported.

### Wrapping errors

Follow the
[Google Go Style Guide on error wrapping](https://google.github.io/styleguide/go/best-practices#placement-of-w-in-errors):

- When wrapping with `fmt.Errorf`, place `: %w` at the end of the format
  string:
  ```go
  f, err := os.Open("special.cfg")
  if err != nil {
  	return fmt.Errorf("opening special config: %w", err)
  }
  ```
- When wrapping a sentinel error along with context, place the sentinel `%w` at
  the front so the error chain reads cleanly.
- Only wrap errors when adding useful operational context; avoid redundant
  "failed to ..." prefixes when the called helper already describes the failure.

### Avoid unnecessary `else`

Return early or `continue` early to keep control flow linear and minimize
indentation:

```go
// Good
if err != nil {
	return err
}
// process success case

// Bad
if err == nil {
	// process success case
} else {
	return err
}
```

### Make mutations explicit

When a function mutates a pointer argument, prefer returning the modified value
(or documenting the mutation clearly when mutating a receiver or config struct
in place) so callers see state changes clearly.

### Avoid magic numbers and hardcoded paths

Do not embed unexplained numeric literals or hardcoded filesystem/API paths in
logic. Define named constants with a comment explaining why that value was
chosen, or pass them via configuration.

### Group declarations

Group related package-level constants or variables into a single `const (...)`
or `var (...)` block instead of consecutive standalone declarations.

### Deterministic map iteration

Map iteration order in Go is randomized. When iterating over a map to produce
deterministic output, wire requests, or aggregated errors, sort keys first
(e.g., `slices.Sorted(maps.Keys(m))`).

### Raw string literals and escape sequences

Raw string literals enclosed in backticks (`` ` ``) do not interpret escape
sequences (`\n`, `\t`). Use double-quoted strings when escape processing is
needed, or literal newlines inside raw strings.

### File length and organization

When a file grows large or covers multiple distinct sub-concerns, split it into
cohesive sub-files within the same package to keep files focused and easy to
review.

### Prefer standard library `slices` and `maps`

Avoid manual loops to search, filter, clone, or compare slices and maps; use
the standard library `slices` and `maps` packages.

```go
// Good
hasMatch := slices.ContainsFunc(items, func(it item) bool {
	return it.active
})

// Bad
hasMatch := false
for _, it := range items {
	if it.active {
		hasMatch = true
		break
	}
}
```

### Avoid variable shadowing

Be careful with `:=` in nested blocks (`if`, `for`, `switch`). If you intend to
assign to an outer variable, declare `err` separately or assign with `=`.

### Clean function signatures

- Remove unused parameters and update all call sites.
- Avoid over-parameterizing internal helpers when an option is identical across
  all call sites.

### Follow current concurrency and literal conventions

- Use `runtime.GOMAXPROCS(0)` instead of `runtime.NumCPU()` when sizing worker
  pools so CPU quotas are respected.
- Use `0o` octal literals (e.g., `0o644`) instead of legacy `0644`.

## Writing Tests

Follow [Google's Go Style Guide: Testing](https://google.github.io/styleguide/go/decisions#tests)
and the conventions below.

### Keep Going: prefer `t.Error`/`t.Errorf` over `t.Fatal`/`t.Fatalf`

Unless an invariant is required for subsequent lines in the same test/subtest to
execute safely (such as setup failing or checking a pointer/slice before
dereferencing/indexing it), report failures with `t.Error` or `t.Errorf` instead
of `t.Fatal` or `t.Fatalf` so all independent checks run and report in one
pass. See
[Keep Going](https://google.github.io/styleguide/go/decisions#keep-going).

### Use `t.Context()` and `t.TempDir()`

- Always prefer `t.Context()` over `context.Background()` in tests.
- Always prefer `t.TempDir()` over manually creating and deleting temporary
  directories.

### Use concise failure messages (`t.Fatal`, `t.Error`)

Avoid redundant `"failed: %v"` messages when `err` already has full context:
- **Good**: `t.Fatal(err)` or `t.Fatalf("writing config %s: %v", path, err)`
- **Bad**: `t.Fatalf("failed: %v", err)`

### Use `cmp.Diff` for comparisons

Use [`go-cmp`](https://pkg.go.dev/github.com/google/go-cmp/cmp) instead of
`reflect.DeepEqual`, comparing in `(want, got)` order with the standard format:

```go
if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
	t.Errorf("mismatch (-want +got):\n%s", diff)
}
```

### Subtests and table-driven tests

Organize multi-part tests with `t.Run` subtests (either named subtests or
table-driven loops) so test output clearly shows each case and individual cases
can be targeted with `-run`.

When writing table-driven tests:
- Iterate directly over `for _, test := range []struct { ... }{ ... }` without
  a named slice variable unless reused.
- Name the loop variable `test` (not `tt` or `tc`), use `got`/`want` for values,
  and use `gotErr` for errors compared against `wantErr`.
- Initialize mutable state inside `t.Run` so subtests stay isolated; use
  `t.Chdir` and `t.Cleanup` when needed.
- Include boundary and empty non-nil struct edge cases alongside `nil` cases
  when nil-normalization or empty-field handling is part of the contract.
- Avoid table boilerplate when there is only one test case.

### Verify errors with `errors.Is` and `errors.AsType`

Avoid fragile `err.Error() == ...` or `strings.Contains(err.Error(), ...)`
checks when structured matching is possible. Use `errors.Is(gotErr, wantErr)`
and `errors.AsType[E](gotErr)`.

### Separate error tests

Splitting success and failure scenarios into dedicated tests (`TestXxx` and
`TestXxx_Error`) or distinct subtests keeps test logic straightforward.

### Running tests in parallel

Mark I/O-bound or large table subtests with `t.Parallel()` when they do not
share mutable global state or mutate process state (e.g., `t.Chdir`,
`t.Setenv`). Skip `t.Parallel()` on trivial sub-millisecond unit tests.

### Readability, hardcoding, and hermeticity

- Use raw string literals (`` ` ``) for multi-line string expectations.
- Hardcode expected `want` values rather than computing them with production
  helpers.
- Keep tests hermetic inside the package and its `testdata/` directory.
- Place top-level `TestXxx` functions first and unexported test helpers at the
  bottom of test files.
