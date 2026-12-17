# Spotter: Google Cloud Client Library Test Tools

[![Release Level][releaselevelimg]][releaselevel]
[![Code Coverage][codecovimg]][codecov]

Spotter hosts tests and test tools shared across languages in the Google Cloud
Client Libraries ecosystem.

> We are in the process of renaming this repository from
> `googleapis/gapic-showcase` to Spotter as its scope grows beyond GAPIC
> Showcase.

## Scope

### What belongs here

We include tools and test suites that serve multiple client library languages:

- **Generator conformance tests:** Suites such as GAPIC Showcase that exercise
  Generated API Client (GAPIC) features.
- **Hand-crafted library conformance tests:** Language-agnostic suites that
  verify hand-crafted client libraries.
- **Record and replay tools:** Proxies and harnesses that capture and replay
  wire messages so client libraries can run hermetic integration tests without
  calling live services.

### What does not belong here

We keep the repository focused on shared testing infrastructure and leave other
work in dedicated homes:

- **Library generation tools:** Code generators and related tooling belong in
  the [Librarian](https://github.com/googleapis/librarian) repository.
- **Single-language tests:** Tests and helpers tied to one language belong in
  that language's repository.
- **Client library specifications:** Both language-agnostic and language-specific
  specifications live outside this repository.
- **Client library documentation:** Guides and reference docs belong with the
  libraries or on the documentation site.

### What we haven't decided yet

We have not yet decided whether Spotter will host:

- Performance tests and benchmarks.
- Probers and similar live-service checks.

## Tools

- **[GAPIC Showcase](cmd/gapic-showcase/README.md):** Local server and
  API schema for testing Generated API Client features over gRPC and HTTP/JSON.
- **[Datastore Conformance Runner](cmd/datastore-conformance/README.md):**
  Language-agnostic conformance test runner and dual-transport (`gRPC` +
  `HTTP/JSON`) simulated backend for Cloud Datastore client libraries.

## Development

Spotter uses the Go version declared in [go.mod](go.mod). To build and test
the repository locally, clone it and run:

```sh
go build ./...
go test ./...
```

If you are changing GAPIC Showcase protobuf files or generated code, follow the
additional setup and regeneration steps in the
[GAPIC Showcase guide](cmd/gapic-showcase/README.md).

See [CONTRIBUTING.md](CONTRIBUTING.md) for Contributor License Agreement
(CLA) and contribution details.

## Versioning and Releases

We follow semantic versioning. Artifacts released under a given version are
compatible with one another.

[release-please](https://github.com/googleapis/release-please) automates
releases from Conventional Commits and publishes release assets on our
[releases](https://github.com/googleapis/gapic-showcase/releases) page.

## Disclaimer

This is not an official Google product.

[codecovimg]: https://codecov.io/github/googleapis/gapic-showcase/coverage.svg?branch=main
[codecov]: https://codecov.io/github/googleapis/gapic-showcase?branch=main
[releaselevel]: https://cloud.google.com/terms/launch-stages
[releaselevelimg]: https://img.shields.io/badge/release%20level-beta-red.svg?style&#x3D;flat
