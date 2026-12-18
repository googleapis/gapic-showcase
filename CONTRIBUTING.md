# How to Contribute

We'd love to accept your patches and contributions to this project. There are
just a few small guidelines you need to follow.

## Contributor License Agreement

Before we can accept your pull requests, you will need to sign a Contributor
License Agreement (CLA). You (or your employer) retain the copyright to your
contribution; this simply gives us permission to use and redistribute your
contributions as part of the project.

- **If you are an individual writing original source code** and **you own the
  intellectual property**, sign an
  [individual CLA](https://developers.google.com/open-source/cla/individual).
- **If you work for a company that wants to allow you to contribute your work**,
  sign a [corporate CLA](https://developers.google.com/open-source/cla/corporate).

Head over to <https://cla.developers.google.com/> to see your current
agreements on file or to sign a new one. You generally only need to submit a
CLA once, even if you signed it for another Google project.

## Code Reviews

All submissions, including submissions by project members, require review via
GitHub pull requests. Merging to `main` requires at least one CODEOWNER
approval, an up-to-date branch, and passing required CI checks
(`.github/sync-repo-settings.yaml`).

## Community Guidelines

This project follows [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md) and
[Google's Open Source Community Guidelines](https://opensource.google/conduct/).

---

# How We Work

## Before Contributing Code

Before doing significant work, open or comment on a GitHub issue to align on
the design. All Go code and tests must follow
[`doc/howwewritego.md`](doc/howwewritego.md).

## Leaving a TODO

When adding a TODO to the codebase, always link a GitHub issue:

```go
// TODO(https://github.com/googleapis/gapic-showcase/issues/<number>): explain what needs to be done
```

## Sending a Pull Request

- Open pull requests from a personal fork (with **Allow edits from maintainers**
  enabled) or a team branch.
- Keep pull requests small and focused on a single logical change.
- Include tests for logic changes, Apache 2.0 copyright headers in new files, and
  PR-ready commit messages.
- **Addressing code review comments:** Once a PR is open for review, add separate,
  focused follow-up commits rather than amending or force-pushing so reviewers
  can inspect incremental changes. Never force push to `main`.
- **Merging:** Pull requests are always squash-and-merged. Ensure the PR title
  and description follow the [Commit Messages](#commit-messages) conventions
  before merging.
- **Reverting:** Prefer GitHub's **Revert** button on a merged pull request and
  update the resulting PR title and description to follow the commit message
  conventions.

## Commit Messages

Follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):
`<type>(<scope>): <description>`.

- Releases are managed by `release-please` (`.github/release-please.yml`):
  reserve `feat` for user-visible features and `fix` for user-visible bug fixes;
  use `impl`, `refactor`, `test`, `docs`, `ci`, or `chore` for internal changes
  so release notes stay focused.
- Keep the first line concise (ideally under 50 characters, with a lowercase
  verb after the colon and no trailing period), followed by a blank line and a
  body written in complete sentences explaining *what* changed and *why*.
- Reference issues with `Fixes #<number>` (auto-closes on merge) or
  `For #<number>` (partial progress).

## Running Checks Locally

Running `go test ./...` on a fresh clone should always pass with only Go
(>= 1.27, matching `go.mod`) installed. Before sending a pull request, run the
repository CI checks matching `.github/workflows/ci.yaml`:

```sh
gofmt -s -w . && gofmt -l .
go run honnef.co/go/tools/cmd/staticcheck@2026.2.2 ./...
go vet ./...
go mod tidy
go build ./...
go test ./...
go test -race ./...
```

To run the server probe test:

```sh
go install ./cmd/gapic-showcase
SHOWCASE_PROBE_BINARY=gapic-showcase go test -v ./cmd/gapic-showcase -run TestBinaryProbe
```

## Regenerating Generated Code

Never hand-edit generated files in `client/`, `server/genproto/`,
`server/genrest/`, or generated `*.pb.go` files under `conformance/`.

To regenerate Showcase protobuf and REST bindings, install the pinned tool
versions from `.github/workflows/ci.yaml` (`protoc` 34.1,
`protoc-gen-go@v1.36.11`, `protoc-gen-go-grpc@v1.6.2`,
`protoc-gen-go_gapic@v0.67.1`), initialize submodules
(`git submodule init && git submodule update`), and run:

```sh
go install ./util/cmd/protoc-gen-go_rest_server
go run ./util/cmd/compile_protos
```

Regenerate conformance protobuf bindings (for example,
`conformance/datastore/v1/harnesspb/`) with the same pinned `protoc`,
`protoc-gen-go`, and `protoc-gen-go-grpc` versions.

## Dependencies

Minimize external dependencies in `go.mod`. Only add or update dependencies for
security vulnerabilities, bug fixes, or clearly justified feature work, and run
`go mod tidy`.
