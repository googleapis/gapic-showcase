# Endpoint Computation Conformance Tests (`v1`)

This directory contains the protobuf schema (`tests.proto`), canonical JSON test fixtures, and schema validator for **Layer 1: Pure Endpoint Computation** across Google Cloud authentication (`Auth`) and client transport (`GAX` / REST / gRPC) libraries.

## Contents

- `proto/google/cloud/conformance/endpoints/v1/tests.proto`: Canonical protobuf schema for all fixture files.
- `tests.pb.go`: Generated Go protobuf types used by `validator_test.go`.
- `validator_test.go`: Schema and semantic invariant validator executed by `go test ./...`.
- `auth_universe_domain_tests.json`: Flat Auth credential universe domain resolution (`UD-01`, `UD-02`, `UD-07`).
- `client_universe_domain_tests.json`: Client universe domain option/environment precedence and validation (`UD-01`, `UD-03`..`UD-07`).
- `impersonated_adc_universe_tests.json`: ADC JSON `impersonated_service_account` chains (`UD-01`, `UD-02`, `UD-07`, `UD-08`, `AUTH-02`).
- `impersonated_config_universe_tests.json`: Programmatic templated impersonation credentials (`UD-08`).
- `auth_endpoint_tests.json`: Auth service template and fixed HTTPS URL resolution (`AUTH-01`..`AUTH-06`).
- `legacy_default_host_tests.json`: Bridging `google.api.default_host` / `rootUrl` strings into typed defaults (`LEG-01`..`LEG-03`).
- `client_endpoint_tests.json`: Fixed endpoint parsing, IPv6, DNS classification, authority derivation, and GDU VIP guards (`PARSE-01`..`PARSE-09`, `HOST-01`..`HOST-07`, `RES-01`..`RES-08`).
- `request_path_join_tests.json`: REST base-path prefix joining (`PATH-01`..`PATH-04`).
- `session_uri_tests.json`: Resumable-upload / redirect session URI validation (`URI-01`..`URI-07`).

## Running Schema Validation

```sh
go test -v ./conformance/endpoints/v1/...
```

## Regenerating `tests.pb.go`

```sh
protoc \
  --proto_path=conformance/endpoints/v1/proto \
  --go_out=. \
  --go_opt=module=github.com/googleapis/gapic-showcase \
  google/cloud/conformance/endpoints/v1/tests.proto
```

## Implementing an SDK Runner

1. Load each `*.json` file using either ProtoJSON deserialization against `tests.proto` or standard JSON decoding.
2. Declare your SDK's constant profile:
   - `PrecedencePolicy`: `OPTIONS_FIRST` or `ENV_FIRST`
   - Supported `TransportProfile` values (`HTTP`, `GRPC`)
   - `SharedGatewayPolicy`: `REWRITE_AUTHORITY` (`SHOULD`) or `VERBATIM_PASSTHROUGH`
   - Dual-case option aliases: only run `ClientUniverseDomainTest` cases with `alias_universe_domain` set if your SDK's client options accept both `universe_domain` and `universeDomain` spellings simultaneously (statically typed SDKs with a single option name skip them).
3. Execute every test case whose policy fields are unset (`UNSPECIFIED`) or match your SDK's profile.
4. Inject `environment` maps directly into pure resolution functions rather than mutating process-global environment variables so tests run safely in parallel.
5. Map native language error types to `ErrorCode` categories rather than matching localized error message strings.

## Rule ID Index

| Prefix | Scope |
|---|---|
| `UD-01`..`UD-08` | Default universe domain, Auth isolation from `GOOGLE_CLOUD_UNIVERSE_DOMAIN`, client precedence, empty/whitespace handling, dual-case alias conflict, verbatim casing, and chained/delegated Auth credentials. |
| `AUTH-01`..`AUTH-06` | Auth service template substitution vs. fixed HTTPS URL validation (no universe substitution, host inference, or `Host` rewriting). |
| `LEG-01`..`LEG-03` | Bridging legacy default host strings into `ServiceTemplate` vs. `FixedDefault`. |
| `PARSE-01`..`PARSE-09` | Fixed endpoint parsing, `HTTP` vs. `GRPC` scheme & base-path rules, userinfo/fragment rejection, host lowercasing, RFC 4291 IPv6 validation, port/authority formatting, query stripping, and base-path segment safety. |
| `HOST-01`..`HOST-07` | RFC 1123 DNS label validation and single-pass active-universe host classification (`GLOBAL`, `SHARED_GATEWAY`, `LOCATIONAL`, `REGIONAL`, `UNRECOGNIZED`). |
| `RES-01`..`RES-08` | Client endpoint resolution, non-GDU rejection of GDU PGA VIPs, authority/routing-mode derivation, and gRPC base-path rejection. |
| `PATH-01`..`PATH-04` | REST base-path prefix joining for raw and pre-encoded paths. |
| `URI-01`..`URI-07` | Session URI / redirect scheme downgrade, origin, base-path traversal, and `RoutingMode` validation. |
