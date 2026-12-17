# `datastore-conformance`

`datastore-conformance` is a language-agnostic conformance test runner for handwritten Google Cloud Datastore client libraries built inside [`gapic-showcase`](https://github.com/googleapis/gapic-showcase).

Unlike auto-generated GAPIC clients tested against standard Showcase ECHO and Compliance RPCs, handwritten Cloud Datastore client libraries implement rich client-side state machines—partition header routing, key validation, entity/value normalization, multi-round batch reads, multi-batch query cursor tracking, optimistic transactions, and layered retry rules—whose wire compliance is cumbersome to re-implement identically in every language repository.

`datastore-conformance` reverses control: the **Go runner runs once**, starts a fresh scripted **dual-transport backend (`gRPC` and `HTTP/JSON` over `HTTP/1.1` + `h2c` on dedicated localhost listeners)** for each active scenario, and drives any language's thin **harness process** over a simple unary gRPC contract (`DatastoreHarness`). See [DESIGN.md](../../conformance/datastore/DESIGN.md) and [SPEC.md](../../conformance/datastore/SPEC.md) for the full design and normative specification.

## Architecture

```
+-----------------------------------------------------------------------+
| Go Runner (cmd/datastore-conformance)                                 |
|                                                                       |
|  1. Scripts expectations & assertions per scenario (93 scenarios)     |
|  2. Calls DatastoreHarness unary RPCs -----------------------------\  |
|  3. Simulates gRPC & HTTP/JSON google.datastore.v1.Datastore <-----|--|--+
+--------------------------------------------------------------------+--+  |
                                                                     v     |
+-----------------------------------------------------------------------+  |
| Language Harness (e.g., Go / Rust / C++ / Swift / Dart)               |  |
|                                                                       |  |
|  - Implements google.cloud.conformance.datastore.v1.DatastoreHarness  |  |
|  - Translates Harness requests -> Datastore client library calls      |  |
|  - Translates client responses & errors -> ClientError / DTOs --------|--+
+-----------------------------------------------------------------------+
```

## Self-Contained Harness Schema (`harness.proto`)

All contracts in [`harness.proto`](../../conformance/datastore/proto/google/cloud/conformance/datastore/v1/harness.proto) import **only standard `protoc` well-known types** (`google/protobuf/duration.proto`, `google/protobuf/struct.proto`, `google/protobuf/timestamp.proto`) and do **not** depend on the `schema/googleapis` git submodule or `google.datastore.v1` protos.

Language repositories—including REST-only HTTP/JSON client libraries in Rust, Swift, or Dart that avoid taking a `google.datastore.v1` protobuf dependency—can compile `harness.proto` directly with standard `protoc`. To prevent schema drift across versions, `gapic-showcase` releases publish `harness.proto` (`datastore-conformance-<version>-harness.proto`) alongside the cross-compiled `datastore-conformance` binary archives; language repositories should pin both the CLI binary and `harness.proto` to the same `gapic-showcase` release tag or commit SHA (or generate test bindings directly from a pinned `gapic-showcase` proto source).

Meanwhile, the Go simulated backend inside `gapic-showcase` imports `cloud.google.com/go/datastore/apiv1/datastorepb` via `go.mod` to speak real Cloud Datastore v1 wire protocol over both `gRPC` and `HTTP/JSON`.

## CLI Usage

Run against an external harness subprocess by passing the command and arguments after `--` (the runner allocates a free port and appends `--port <N>`, or substitutes `{port}` in any argument):

```sh
go run ./cmd/datastore-conformance --transports=grpc -- \
  go run ./conformance/datastore/goharness/cmd
```

Or run against an already-started `DatastoreHarness` server:

```sh
datastore-conformance \
  --harness-addr 127.0.0.1:9999 \
  --transports=grpc,rest \
  --strict
```

### Flags

Passing positional arguments (`-- <command> [args...]`) instead of `--harness-addr` launches the harness subprocess directly without shell splitting (`--port <N>` is appended automatically unless an argument contains `{port}`).

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--harness-addr` | `""` | Address (`host:port`) of an already-running `DatastoreHarness` gRPC server. |
| `--transports` | `"grpc"` | Comma-separated transports to run (`grpc`, `rest`). |
| `--run` | `""` | Regular expression matching scenario names to run. |
| `--skip` | `""` | Regular expression matching scenario names to skip. |
| `--strict` | `false` | Fail instead of skip when a harness returns `ERROR_KIND_FEATURE_NOT_IMPLEMENTED` or gRPC `UNIMPLEMENTED`. |
| `--timeout` | `30s` | Per-scenario timeout. |
| `--verbose` | `false` | Emit per-scenario observed wire RPC traces and captured harness stderr on failure. |
| `--json` | `false` | Emit structured JSON report (`passed`, `failed`, `skipped`, `outcomes`). |

## Normalized Error Model (`ClientError`)

Idiomatic error types differ across languages (Go `error` / `MultiError` vs. Rust `Result<T, Error>` vs. Swift `throws` vs. C++ `StatusOr<T>`). Every harness RPC returns a `ClientError` alongside normal outputs:

- `ERROR_KIND_SERVICE`: Error originating from the simulated backend (`rpc_code` and/or `http_status`, plus optional `error_info` decoded from `google.rpc.ErrorInfo`).
- `ERROR_KIND_CLIENT_VALIDATION`: Precondition or input validation rejected locally before sending an RPC (for example, incomplete key passed to `Get`/`Update`/`Delete`, or incomplete ancestor).
- `ERROR_KIND_CLIENT_STATE`: Invalid lifecycle, iterator, or transaction state call (for example, reading `ExplainMetrics` before exhausting an `analyze=true` query iterator, resolving a stale pending token, or writing inside a `ReadOnly` transaction).
- `ERROR_KIND_CALLBACK`: Application callback failure propagated out of `RunInTransaction`.
- `ERROR_KIND_TIMEOUT`: Client-side deadline/timeout cancellation.
- `ERROR_KIND_CLIENT_EXHAUSTED`: Outer-loop retry/continuation limit exhausted locally (for example, exceeding `max_deferred_rounds` during deferred `Lookup`).
- `ERROR_KIND_CLIENT_DECODING`: Explicit client-side decoding failure on unrecognized wire values.
- `ERROR_KIND_FEATURE_NOT_IMPLEMENTED`: Capability, option, or transport not implemented by the client library under test (gRPC `codes.Unimplemented` from any `DatastoreHarness` RPC is treated identically for forward compatibility). Maps to `SKIP` by default or `FAIL` under `--strict`.

Point-read misses (`LookupResponse.missing`) MUST normalize to `FoundEntity{found: false}` with no `error`.

## Datastore Scenario Coverage (93 Scenarios)

`conformance/datastore` verifies client library behavior against the Cloud Datastore Client Library Specification:

1. **Headers & Partitions (`headers`, 6 scenarios)**: Default vs. URL-encoded named `database_id` routing (`x-goog-request-params`, `google-cloud-resource-prefix`, `x-goog-api-client` with `gccl/` + `grpc/` or `rest/`), client default namespace, per-request namespace override, request-tags pass-through, and client-independent key equality.
2. **Keys & IDs (`keys`, 12 scenarios)**: Complete ID/name keys, multi-level ancestor paths, `AllocateIds`, `ReserveIds`, sequential ID reservation, client-side rejection of incomplete keys on `Lookup`/`Update`/`Delete` and incomplete ancestors, relative vs. absolute key resolution, mixed-namespace batch lookup without dedup collisions, full partition population on decoded keys, foreign-namespace key values, and incomplete embedded entity keys.
3. **Values & Indexes (`values`, 8 scenarios)**: All core Datastore `Value` types (`null`, `bool`, `int64`, `double` including `NaN`/`±Inf`, microsecond `Timestamp`, `string`, `bytes`, `Key`, `GeoPoint`, embedded `Entity` with complete/incomplete/nil keys, `Array`), `Vector` (`__vector__`), scalar `exclude_from_indexes` (>1,500 B), wire array `exclude_from_indexes` element propagation, wire pass-through of directly nested arrays and out-of-range geo points, legacy `meaning` preservation/clearing on replace, and unknown wire type handling.
4. **Point Reads (`lookup`, 10 scenarios)**: Single `Get` found & missing normalization, `EntityResult` metadata (`version`, `create_time`, `update_time`), full-fidelity `read_time` and `missing_version`, `GetMulti` key deduplication & out-of-order response alignment, multi-round `deferred` key continuation loops, empty/missing response `PartitionId` canonicalization, unmentioned key client-state error, `EVENTUAL` & snapshot `read_time`, and read-side `PropertyMask`.
5. **Mutations & Transforms (`mutations`, 13 scenarios)**: `Put` upsert & incomplete insert key normalization, `Insert` `ALREADY_EXISTS` with `ErrorInfo`, `Update` `NOT_FOUND`, `Delete` / batch `Delete` preserving caller items without client deduplication, atomic heterogeneous `Mutate`, client and transactional `Upsert` emitting `Insert` for incomplete keys, partial update `PropertyMask`, empty `PropertyMask` with all 6 `PropertyTransform`s, `MutationResult` and `WriteResult` / `Commit` metadata, `base_version` / `update_time` preconditions, conflict resolution strategies (`SERVER_VALUE` / `FAIL`), and non-finite `Increment`/`service limits` pass-through.
6. **Queries, Aggregations & Profiling (`queries`, 25 scenarios)**: All 8 property filter operators, nested `AND`/`OR` trees, `HasAncestor` & kindless queries, multi-kind list pass-through, `Projection`/`DistinctOn`, keyless projection entities, `meaning = 18` write-back stripping, `KeysOnly`/`Order`/`Limit`/`Offset`, wire pass-through of negative offsets, `NOT_FINISHED` multi-batch pagination (`skipped_results`, `skipped_cursor`, `end_cursor`, `limit`), mid-batch cursor tracking, query `PropertyMask`, `EntityMetadata` & `MoreResults` handling (plus unrecognized `more_results` errors), split multi-batch transient recovery (`QueryMultiBatchTransientRecovery`) and post-terminal error stability (`QueryTerminalErrorStickyNext`), `FindNearest` vector search, `GqlQuery` bindings & compiled continuation (including switching to `StructuredQuery`), `COUNT`/`SUM`/`AVG` aggregations (`up_to`, multi-row, `read_time`), and `ExplainOptions` (`analyze=false/true`) & premature/pre-exhaustion `ExplainMetrics` state errors.
7. **Retries (`retries`, 6 scenarios)**: Automatic `UNAVAILABLE` retries on idempotent RPCs (`Lookup`, `RunQuery`, `RunAggregationQuery`, `ReserveIds`), no single-RPC retries on `DEADLINE_EXCEEDED` for stateful/non-idempotent RPCs (`Commit`, `AllocateIds`, `BeginTransaction`), layered deferred lookup retry + round exhaustion, `new_transaction` transient retry via transaction runner only, and no budget multiplication on post-begin transaction reads.
8. **Transactions (`transactions`, 13 scenarios)**: Lazy initiation (`new_transaction` on first read), serialized concurrent initial reads in lazy transactions, `PendingKey` resolution, pending mutation tokens for all writes + stale-attempt detection, write-only transactions & zero-RPC early abort, callback failure `Rollback`, retryable vs. application callback errors, `ABORTED` retry loop with `previous_transaction` (both on `Commit` and mid-query on batch 2+), `ReadOnly` with `read_time`, `ReadOnly` write rejection, and lazy `ReadOnly` zero-read / single-read lifecycle.

### Explicitly Excluded Legacy Features

Per Section 14 of the Cloud Datastore Client Library Specification, scenarios intentionally **exclude**:
- Legacy App Engine URL-safe Base64 `Key` serialization (`Key.Encode` / `toUrlSafe` / v3 `Reference`).
- Client-side `Query.Count` pagination fallback.
