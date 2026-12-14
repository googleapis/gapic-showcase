# Cloud Datastore Conformance Test Design

**Status:** Draft  
**Specification:** [SPEC.md](SPEC.md)

## Problem Statement

We are building and maintaining handwritten Cloud Datastore client libraries across multiple languages, including Rust, Swift, C++, and our existing SDKs. Unlike generated API clients, Datastore libraries carry complex client-side logic for batch read loops, query cursor tracking, lazy transactions, and layered retries. Writing and updating separate mock wire suites for every language repository wastes effort and lets client behaviors drift apart. We need one shared conformance test suite that checks every Cloud Datastore client library against the same wire protocol expectations.

### Non-Goals

We leave these related problems out of scope for this suite:

- **Testing the Datastore Admin API:** Existing generator conformance suites already cover generated control-plane clients (`google.datastore.admin.v1`).
- **Validating language-specific API ergonomics:** Each language team reviews its own public method signatures, compile-time type guarantees, client mocking interfaces, and optional struct or class mapping helpers.
- **Testing telemetry internals:** OpenTelemetry span, metric, and log details remain covered by each language repository's own observability tests in this first version.
- **Replacing emulator or live integration tests:** This suite verifies wire protocol behavior against a local scripted backend rather than testing the Cloud Datastore Emulator or production service.
- **Performance or load benchmarking:** Measuring throughput or latency belongs in dedicated benchmark suites.
- **Covering legacy App Engine compatibility features:** Older App Engine URL-safe key codecs, client-side count loops, and framework session adapters are excluded from modern Datastore libraries and from this suite.

## Solution Overview

We are building a language-agnostic conformance test driver (`cmd/datastore-conformance` and `conformance/datastore`), a standalone protobuf harness contract (`harness.proto`), and an in-repo Go reference harness (`conformance/datastore/goharness`) inside Spotter (`googleapis/gapic-showcase`).

To run the suite, the test driver starts a local simulated Datastore server that accepts both gRPC and HTTP/JSON traffic. The driver then launches or connects to a thin language-specific harness over gRPC. For each test scenario, the driver scripts wire expectations on the simulated server, sends a plain request to the harness, waits for the client library to talk to the simulated server, and verifies both the wire traffic and the returned result. When the run finishes, the driver prints a summary report or emits JSON for continuous integration.

```mermaid
flowchart LR
    Driver["Test Driver (Go CLI)"] -->|"1. Script expectations"| Sim["Simulated Datastore Server (gRPC + REST)"]
    Driver -->|"2. Run scenario (gRPC)"| Harness["Language Harness"]
    Harness -->|"3. Call public API"| Client["Datastore Client Library"]
    Client -->|"4. Wire RPCs (gRPC / REST)"| Sim
```

## Background

Most Google Cloud services expose straightforward request-and-response APIs that generated clients handle well. Cloud Datastore (`google.datastore.v1`) is different. Its wire protocol is low-level, so handwritten client libraries wrap the generated stub to provide a usable developer experience.

A Datastore client library owns several stateful workflows that never appear in a single raw RPC:

- **Keys and partitions:** Resolving relative keys against a client or request partition while leaving absolute keys untouched, and expanding sequential ID reservations only when sending a request.
- **Point reads:** Deduplicating identical keys in a batch lookup, preserving input order across unordered server responses, and looping over `deferred` keys until none remain.
- **Mutations and values:** Translating unindexed array flags down to wire array elements, stripping read-only projection markers (`meaning = 18`) on write-back, and surfacing commit metadata.
- **Query iteration:** Adjusting `offset`, `limit`, and `start_cursor` across `NOT_FINISHED` batches, switching compiled GQL queries to structured queries on continuation, and tracking the cursor of the last yielded entity mid-batch.
- **Transactions and retries:** Starting read-write transactions lazily on the first read while serializing concurrent initial reads, retrying `ABORTED` transactions with `previous_transaction`, and overriding HTTP `POST` non-idempotency for read and reserve RPCs.

Many of these states are hard to trigger reliably against the Cloud Datastore Emulator or the live service. For example, a live server decides on its own when to defer lookup keys, split a query across batches, or inject transient `UNAVAILABLE` errors. A scripted local server makes those rare paths deterministic.

Cross-language conformance suites solve this by inverting control. Rather than porting the same mock server tests into seven language repositories, one central test driver acts as both the orchestrator and the fake service backend. Each language repository maintains only a thin gRPC wrapper around its client library, which we call a **harness** to match Spotter terminology (older suites in the ecosystem sometimes called this wrapper a "test proxy").

This repository (`googleapis/gapic-showcase`, transitioning to Spotter per [README.md](../../README.md)) already hosts shared multi-language test tools such as GAPIC Showcase. Keeping the Datastore conformance driver here gives every language SDK a single versioned binary and protobuf contract, while the language-agnostic client library specification itself stays outside the repository.

## Detailed Design

This section explains how requests and data flow through the system. [SPEC.md](SPEC.md) holds the complete normative schemas, CLI flag tables, and scenario catalog.

### Repository Layout and Isolation

We keep all Datastore conformance artifacts under two paths: `cmd/datastore-conformance` for the CLI entrypoint and `conformance/datastore` for everything else. Placing the design doc, formal spec, protobuf schema, generated Go stubs, driver library, and Go self-test harness under `conformance/datastore` keeps each Spotter test suite self-contained.

This layout avoids coupling Datastore conformance into GAPIC Showcase's legacy `schema/google/showcase/` tree or its code-generation script. The CLI compiles with standard Go cross-compilation flags (`GOOS` and `GOARCH`) so Spotter's release workflow can publish prebuilt binaries for Linux, macOS, and Windows alongside `gapic-showcase`.

### Standalone Harness Protocol

Client libraries in languages such as Rust, Swift, or Dart often speak HTTP/JSON exclusively to avoid taking a protobuf runtime dependency. If our harness contract imported `google.datastore.v1` or `schema/googleapis`, every language repository would need the `googleapis` proto tree and full Datastore protobuf bindings just to run conformance tests.

Instead, `harness.proto` (`google.cloud.conformance.datastore.v1`, service `DatastoreHarness`) imports only three standard protobuf well-known types: `Duration`, `Struct`, and `Timestamp`. Any language can compile this single `.proto` file with a plain `protoc` installation or drop it straight into a test-only target. Meanwhile, the Go test driver imports `google.datastore.v1` internally so the simulated server speaks the real wire protocol.

Every RPC on `DatastoreHarness` is unary. Operations that involve callbacks or streaming iteration in idiomatic client code, such as `RunInTransaction` or `RunQuery`, are encoded declaratively in the request:

- **`RunInTransaction`** accepts an ordered list of steps (reads, queries, mutations, parallel reads, or callback failures) rather than opening a bidirectional stream for callback turns. The harness executes those steps inside a single native transaction callback and returns the attempt count, per-step outputs, and resolved mutation results.
- **`RunQuery`** accepts flags such as `stop_after_items`, `check_explain_before_done`, and `round_trip_upsert_results` so the driver can inspect mid-batch cursors, premature `ExplainMetrics` checks, and projection write-back behavior in one RPC.

To compare errors consistently across Rust `Result`, Swift `throws`, C++ `StatusOr`, and Go `error` values, every harness response carries an optional `ClientError` message. `ClientError` maps native failures into explicit categories: service errors (with RPC code, HTTP status, and optional `ErrorInfo`), local request validation errors, invalid client or iterator state errors, application callback errors, timeouts, decoding errors, outer-loop exhaustion errors, and `FEATURE_NOT_IMPLEMENTED`. Point-read misses normalize to a structured `found = false` result rather than an error.

When a harness returns `FEATURE_NOT_IMPLEMENTED` for an optional capability or unsupported transport, the driver skips that scenario by default. Passing `--strict` turns any `FEATURE_NOT_IMPLEMENTED` response into a failure so teams can enforce 100% compliance before shipping a new library.

### Dual-Transport Simulated Server

The simulated Datastore server runs inside the test driver on a single ephemeral localhost TCP port. A connection multiplexer routes HTTP/2 traffic to an in-process gRPC server and HTTP/1.1 traffic to an HTTP/JSON handler, both implementing all eight `google.datastore.v1.Datastore` data-plane RPCs.

On the HTTP/JSON path, the server decodes `POST /v1/projects/{project_id}:{verb}` requests, extracts the project ID from the URL path when omitted from the JSON body, and unmarshals payloads with `DiscardUnknown` disabled so misspelled or malformed fields fail fast. Responses use camelCase proto JSON formatting and surface canonical error statuses with `google.rpc.ErrorInfo` details.

Before running a scenario, the driver queues an ordered list of expectations on the simulated server. Each expectation names the expected RPC method, an optional validation callback (inspecting headers and decoded wire protos), and either a canned response, an error, or a dynamic handler. If the client sends an unexpected RPC, calls methods out of order, or leaves queued expectations unconsumed when the scenario ends, the scenario fails.

Real client libraries sometimes differ in harmless ways on the wire. We handle two valid variations explicitly in the simulated server:

- **Implicit rollback after abort:** Some libraries send a best-effort `Rollback` RPC after `Commit` fails with `ABORTED` before starting the next transaction attempt. When the next scripted expectation is not `Rollback`, the simulated server absorbs that cleanup call without consuming the retry expectation.
- **Alternative valid sequences:** For write-only transactions, a library may either call `BeginTransaction` followed by `Commit` or use a single `Commit` with `single_use_transaction`. Similarly, `google-cloud-resource-prefix` may carry either `projects/{project_id}` or `projects/{project_id}/databases/{database_id}` for named databases. Expectation matchers accept any sequence permitted by the client library specification.

### Modeling Modern Datastore Semantics

To catch real bugs in handwritten client libraries, the harness contract and scenarios model the subtle invariants of modern Datastore clients:

- **Relative and absolute keys:** `KeySpec` marks whether a key is relative (path only), absolute (carrying a full `PartitionId`), or incomplete. Scenarios verify that relative keys inherit the client or request partition, absolute keys keep their own partition even in mixed-namespace batches, and every decoded key returned by the client carries its full server partition.
- **Full result fidelity:** Response messages capture `read_time` and missing-entity versions on point reads, `commit_time`, `index_updates`, and per-mutation metadata (`version`, `create_time`, `update_time`, `conflict_detected`, and `transform_results`) on writes, pending-mutation tokens for every buffered transactional write (including rejecting stale tokens from aborted attempts), multi-row aggregation batches, and terminal `MoreResultsType` values on queries.
- **Validation pass-through and lenient decoding:** Scenarios confirm that clients forward service-enforced inputs to the wire instead of rejecting them locally, including negative query offsets, directly nested arrays, out-of-range geo points, non-finite increments, multi-kind lists, `FindNearest` limits, and `request_tags`. Round-trip scenarios also verify that untouched legacy `meaning` values and unrecognized wire value types survive read-modify-write without silent `null` coercion, while replacing a property clears its cached `meaning` and writes strip `meaning = 18`.
- **Three-layer retry separation:** Scenarios separate per-RPC transport retries (including HTTP `POST` idempotency overrides for `Lookup`, `RunQuery`, `RunAggregationQuery`, and `ReserveIds`, and the non-idempotent exception for `ReadOptions.new_transaction`) from outer `deferred` lookup loops, multi-batch query continuations, and `RunInTransaction` contention retries. When an outer continuation loop hits its attempt limit, the client reports a library exhaustion error rather than fabricating a service status like `UNAVAILABLE`.

### CLI Workflow, Subprocess Lifecycle, and Reporting

The `datastore-conformance` CLI runs every selected scenario across every requested transport (`grpc`, `rest`, or both). Users can point the driver at a pre-started harness with `--harness-addr` or let the driver manage the harness process with `--harness-cmd`.

When launching a subprocess, the driver allocates a free localhost port, appends `--port <N>` (or substitutes `{port}` in the command string), isolates the child process group, and polls until the gRPC server is ready. After the run completes, or when interrupted, the driver sends a graceful interrupt and falls back to a forced kill if the child does not exit within three seconds.

Scenarios support `--run` and `--skip` regular-expression filters, `--timeout` per scenario, `--strict` enforcement, and `--json` output for CI dashboards. Full flag definitions and report schemas appear in [SPEC.md](SPEC.md).

### Two-Tier Self-Testing Strategy

Because the conformance driver itself lives in a Go repository without Rust, Swift, or C++ toolchains installed in CI, we test the driver at two levels:

1. **Synthetic reference test:** An in-package reference harness implements the full `DatastoreHarness` contract and passes 100% of registered scenarios across both gRPC and HTTP/JSON under `--strict`. This guarantees every scenario, simulated server path, and protobuf field works end to end.
2. **Live Go library self-test:** A thin harness under `conformance/datastore/goharness` wraps `cloud.google.com/go/datastore` and runs inside `go test`. One test runs all scenarios while skipping a small, explicit list of known Go library divergences (such as missing `EntityMetadata` or buffered write validation in read-only transactions). A second regression test runs only those known divergences and asserts that each one fails, proving the suite detects real specification violations.

## Worked Examples

### Multi-Round Deferred Lookup

This trace shows how `LookupBatchDeferredMultiRoundLoop` verifies positional alignment and partition handling across two server round-trips:

1. **Driver to Harness (`GetMulti`):** Sends three relative keys `[k1, k2, k3]`.
2. **Client to Simulated Server (Round 1 `Lookup`):** Sends `[k1, k2, k3]` stamped with the client's project and database. The simulated server returns `found: [e1]`, `deferred: [k2, k3]`, and `read_time: T1`.
3. **Client to Simulated Server (Round 2 `Lookup`):** The client automatically loops and requests `[k2, k3]`. The simulated server verifies no already-resolved key is re-sent and returns `found: [e3]` and `missing: [k2]`.
4. **Harness to Driver (`GetMultiHarnessResponse`):** Returns positional results `[found(e1), missing(k2), found(e3)]` in the caller's original order, each carrying a full `PartitionId`.

### Declarative Transaction and Report Output

Instead of interactive callback RPCs, the driver describes a lazy-start read-modify-write transaction with one unary `RunInTransaction` request:

```text
client_id: "1"
begin_later: true
max_attempts: 3
steps: [
  { get: { key: { kind: KEY_KIND_RELATIVE, path: [{ kind: "Acct", name: "hot" }] } } },
  { mutate: {
      pending_token_ids: ["pk1"],
      mutations: [{ op: MUTATION_OP_UPSERT, entity: ... }]
  } }
]
```

The driver scripts `Lookup(new_transaction)` -> `Commit(ABORTED)` -> `Lookup(previous_transaction = tx1)` -> `Commit(OK)` on the simulated server, then checks that `callback_attempts == 2` and `resolved_mutation_results["pk1"]` matches the committed version. Running the CLI prints one line per scenario and transport:

```text
[PASS] [grpc] HeaderDefaultDatabase                        (4ms)
[PASS] [grpc] LookupBatchDeferredMultiRoundLoop            (6ms)
[SKIP] [grpc] LookupEventualConsistency                    (2ms) feature not implemented
[FAIL] [grpc] QueryNegativeOffsetPassThrough               (3ms) expected client to forward negative offset

Summary: 2 passed, 1 failed, 1 skipped (total 4)
```

## Alternatives Considered

- **Static JSON test files (like `googleapis/conformance-tests`):** Writing static request/response JSON files works well for single-RPC serialization checks, such as validating query filters or storage URL signing. It cannot drive multi-round state machines like `deferred` key retries, mid-batch query cursor resumption, concurrent lazy-transaction initialization, or per-RPC vs. whole-transaction retry separation without inventing a mini scripting language inside JSON. A live Go driver with an expectation queue keeps scenarios readable, strongly typed, and easy to extend.
- **Testing against the Cloud Datastore Emulator:** The official emulator checks integration with real storage semantics, but it cannot deterministically return `deferred` keys, split a 3-entity query across two `NOT_FINISHED` batches, or inject `ABORTED` on batch 2 of a streaming query. We still expect language repositories to run emulator tests separately; this conformance suite covers the deterministic protocol layer.
- **Importing `google.datastore.v1` in the harness proto:** Reusing existing Datastore proto messages inside `harness.proto` would avoid writing mirror types, but it would force HTTP/JSON-only client libraries to compile and link `google.datastore.v1` and `googleapis` dependencies into their test targets. Keeping `harness.proto` self-contained with only well-known types keeps adoption cheap in every language.
- **Bidirectional streaming for transaction callbacks:** Streaming callback steps back and forth between the driver and harness would mirror user code closely, but implementing async bidirectional gRPC state machines in every language harness is fragile and verbose. Declarative `TransactionStep` lists keep every language harness simple and unary while still testing parallel reads, callback failures, and retry resets.
