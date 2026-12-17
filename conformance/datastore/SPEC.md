# Cloud Datastore Conformance Test Specification

**Status:** Draft Specification (Targeting Cloud Datastore Client Library Specification v1.7)  
**Design Document:** [DESIGN.md](DESIGN.md)

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "NOT RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 ([RFC 2119](https://datatracker.ietf.org/doc/html/rfc2119), [RFC 8174](https://datatracker.ietf.org/doc/html/rfc8174)) when, and only when, they appear in all capitals, as shown here.

---

## 1. Scope & Terminology

This specification defines the architecture, CLI behavior, simulated backend protocol, protobuf harness contract, scenario catalog, and self-testing requirements for the Cloud Datastore data-plane (`google.datastore.v1`) conformance suite in Spotter (`googleapis/gapic-showcase`).

### 1.1 Definitions

- **Test driver (driver):** The Go library (`conformance/datastore`) and CLI (`cmd/datastore-conformance`) that orchestrates scenarios, configures expectations on the simulated server, invokes the language harness, and reports pass/fail/skip outcomes.
- **Simulated server:** The in-process dual-transport (`gRPC` + `HTTP/JSON`) fake `google.datastore.v1.Datastore` backend embedded in the test driver.
- **Harness:** A thin language-specific gRPC server implementing `google.cloud.conformance.datastore.v1.DatastoreHarness` that translates neutral harness RPCs into idiomatic calls on the client library under test.
- **Client library:** The handwritten Cloud Datastore data-plane client library under test.
- **Scenario:** A deterministic, self-contained conformance test case targeting one or more requirements of the Cloud Datastore Client Library Specification (v1.7).
- **Strict mode:** Execution mode (`--strict`) in which `ERROR_KIND_FEATURE_NOT_IMPLEMENTED` responses fail the scenario instead of skipping it.
- **Relative key:** A key consisting solely of a path (`PathElement` sequence) with no bound `PartitionId`, resolved against the request partition when sent.
- **Absolute key:** A key consisting of a concrete `PartitionId` (`project_id`, `database_id`, `namespace_id`) plus a path.

### 1.2 Out-of-Scope Features

Per Section 14 of the Cloud Datastore Client Library Specification (v1.7), this suite MUST NOT require or test:

1. App Engine URL-safe Base64 `Key` serialization (`Key.Encode`, `toUrlSafe`, or legacy v3 `Reference` codecs).
2. Client-side `Query.Count` pagination loops.
3. Web framework session store adapters.
4. Language-specific native struct/class ORM serialization or compile-time ergonomic constraints.
5. `google.datastore.admin.v1` control-plane GAPIC operations.
6. OpenTelemetry trace/metric/log emission internals.

---

## 2. Repository Layout, Build & Protobuf Generation

### 2.1 Directory Layout

All Cloud Datastore conformance artifacts MUST live in the following repository paths:

```text
cmd/datastore-conformance/
  main.go                                  # CLI entrypoint and flags
  main_test.go                             # CLI unit tests

conformance/datastore/
  DESIGN.md                                # Engineering design document
  SPEC.md                                  # This formal specification
  proto/
    google/cloud/conformance/datastore/v1/
      harness.proto                        # Self-contained DatastoreHarness contract
  v1/harnesspb/
    harness.pb.go                          # Generated Go protobuf types
    harness_grpc.pb.go                     # Generated Go gRPC service stubs
  runner.go                                # Suite runner, transport loop, reporting
  runner_cmd.go                            # Harness subprocess launcher & lifecycle
  proc_unix.go                             # Unix process-group isolation & shutdown
  proc_windows.go                          # Windows subprocess teardown
  server.go                                # Dual-transport gRPC simulated server
  server_rest.go                           # HTTP/JSON handler for simulated server
  convert.go                               # Wire <-> harness protobuf conversions
  assertions.go                            # Header, key, value, entity, error assertions
  scenarios_*.go                           # Registered conformance scenarios
  conformance_test.go                      # Synthetic & Go reference conformance tests
  ref_*_test.go                            # In-package synthetic reference harness
  goharness/
    harness.go                             # In-repo Go harness wrapping cloud.google.com/go/datastore
    cmd/main.go                            # Standalone Go harness binary entrypoint
```

### 2.2 Standalone Proto Schema Rules

1. `conformance/datastore/proto/google/cloud/conformance/datastore/v1/harness.proto` MUST import **only** standard `protoc` well-known types (`google/protobuf/duration.proto`, `google/protobuf/struct.proto`, `google/protobuf/timestamp.proto`).
2. `harness.proto` MUST NOT import `google/datastore/v1/*.proto`, `google/api/*.proto`, `google/rpc/*.proto`, or any file from the `schema/googleapis` submodule.
3. The protobuf package MUST be `google.cloud.conformance.datastore.v1`.
4. Language repositories MUST pin the `datastore-conformance` CLI binary and `harness.proto` to the same Spotter release tag or commit SHA—either syncing `harness.proto` from the pinned Spotter release asset or repository path and regenerating test bindings on updates, or generating test bindings directly from a pinned Spotter proto source (such as `librarian.yaml`) without checking in a copied `.proto` file.

### 2.3 Code Generation & Release Assets

1. Go bindings under `conformance/datastore/v1/harnesspb/` MUST be generated with `--proto_path=conformance/datastore/proto` using the pinned `protoc`, `protoc-gen-go`, and `protoc-gen-go-grpc` versions configured in `.github/workflows/ci.yaml`:
   ```sh
   protoc \
     --proto_path=conformance/datastore/proto \
     --go_out=. \
     --go_opt=module=github.com/googleapis/gapic-showcase \
     --go-grpc_out=. \
     --go-grpc_opt=module=github.com/googleapis/gapic-showcase,require_unimplemented_servers=false \
     conformance/datastore/proto/google/cloud/conformance/datastore/v1/harness.proto
   ```
   *(Implementers MAY alternatively generate into a temp directory and copy into `conformance/datastore/v1/harnesspb/` to match `go_package`, provided the committed files match `protoc` output byte-for-byte.)*
2. CI presubmit checks MUST verify that committed files under `conformance/datastore/v1/harnesspb/` match freshly regenerated output.
3. `cmd/datastore-conformance` MUST cross-compile using standard Go environment variables (`GOOS`, `GOARCH`, `CGO_ENABLED=0 go build`) without external cross-compilation wrappers.
4. Spotter's release workflow MUST publish `harness.proto` as a release asset alongside the cross-compiled `datastore-conformance` binary archives so language repositories can fetch matching runner binaries and schema from the same release tag.

---

## 3. CLI, Subprocess Lifecycle & Reporting Contract

### 3.1 CLI Command & Flags

The CLI binary `datastore-conformance` MUST provide the following flags:

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `--harness-addr` | `string` | `""` | Address (`host:port`) of a pre-started `DatastoreHarness` gRPC server. |
| `--harness-cmd` | `string` | `""` | Shell-style command to launch a `DatastoreHarness` subprocess. |
| `--transports` | `string` | `"grpc"` | Comma-separated transports to execute (`grpc`, `rest`; aliases `http`, `http_json`, `http-json` map to `rest`). |
| `--run` | `string` | `""` | Regular expression matching scenario names to include. |
| `--skip` | `string` | `""` | Regular expression matching scenario names to exclude (marked `SKIP`). |
| `--strict` | `bool` | `false` | Treat `ERROR_KIND_FEATURE_NOT_IMPLEMENTED` responses as `FAIL` instead of `SKIP`. |
| `--timeout` | `duration` | `30s` | Per-scenario execution timeout. |
| `--verbose` | `bool` | `false` | Emit per-scenario observed wire RPC traces (method, transport, headers, validation failures) and captured harness stderr on failure. |
| `--json` | `bool` | `false` | Emit structured JSON report instead of human-readable text. |

### 3.2 Input Validation Rules

Before launching any subprocess or starting scenarios, the driver MUST fail with a non-zero exit code if:

1. Both `--harness-addr` and `--harness-cmd` are empty, or both are non-empty.
2. `--transports` is empty or contains any token other than `grpc`, `rest`, `http`, `http_json`, or `http-json` (case-insensitive).
3. `--run` or `--skip` is non-empty and fails `regexp.Compile`.

### 3.3 Subprocess Launch & Teardown Protocol

When `--harness-cmd` is provided, the driver MUST:

1. Allocate an ephemeral free TCP port `N` on `127.0.0.1:0`.
2. Split `--harness-cmd` into executable and arguments respecting single quotes, double quotes, and backslash escapes.
3. If any argument contains `{port}`, replace all occurrences of `{port}` with `<N>`; otherwise append `--port` and `<N>` to the argument list.
4. Start the child process in an isolated process group on Unix (`Setpgid: true`) so teardown does not leave orphan descendants.
5. Drain stdout and capture stderr into a thread-safe buffer.
6. Poll `127.0.0.1:<N>` for gRPC `connectivity.Ready` using insecure credentials for up to 15 seconds. If readiness times out, terminate the child and include captured stderr in the returned error.
7. On suite completion or cancellation (`SIGINT` / `SIGTERM`), signal the child process group gracefully (`SIGINT`), wait up to 3 seconds, and forcibly kill (`SIGKILL`) if still running.

### 3.4 Execution Loop

1. Iterate in deterministic order over `cfg.Transports`, and for each transport over `AllScenarios()`.
2. Skip scenarios not matching `--run` (omitted from report) and scenarios matching `--skip` (recorded as `SKIP` with reason `"matched --skip filter"`).
3. For each active scenario:
   - Start a fresh `SimServer` instance on dedicated ephemeral localhost ports (closing any previous server so late background cleanup RPCs from a timed-out scenario hit a closed socket and cannot contaminate the next scenario's expectation queue).
   - Run the scenario with a per-scenario context bounded by `--timeout`, passing the active transport's listener address in `CreateClientRequest.endpoint`.
   - Always close the scenario's `SimServer` before moving to the next scenario.
4. If the scenario function returns `nil`, call `SimServer.VerifyAllExpectationsMet()`. Any unconsumed expectation, unexpected RPC, or validation error MUST fail the scenario.
5. Outcome classification:
   - `scErr == nil` -> `PASS`.
   - `errors.Is(scErr, ErrScenarioSkipped)` (including `ERROR_KIND_FEATURE_NOT_IMPLEMENTED` or gRPC `codes.Unimplemented` returned by any `DatastoreHarness` RPC) and `--strict` is `false` -> `SKIP`.
   - Otherwise -> `FAIL` (including `ErrScenarioSkipped` / `codes.Unimplemented` when `--strict` is `true`).

### 3.5 Exit Codes & Output Schema

1. The CLI MUST exit `0` when `report.Failed == 0` and no runner/configuration error occurred, and MUST exit non-zero otherwise.
2. In text mode (`--json=false`), the driver MUST write one line per outcome showing `[PASS|FAIL|SKIP]`, `[grpc|rest]`, scenario name, duration in milliseconds, and reason (when non-empty), followed by a summary line with passed, failed, skipped, and total counts. When `--verbose=true`, text mode MUST also print observed wire RPC traces (and captured harness stderr for failed scenarios).
3. In JSON mode (`--json=true`), the driver MUST emit one JSON object matching:
   ```json
   {
     "passed": 0,
     "failed": 0,
     "skipped": 0,
     "outcomes": [
       {
         "scenario": "HeaderDefaultDatabase",
         "category": "headers",
         "spec_ref": "Spec §3.1, §3.2",
         "transport": "grpc",
         "status": "PASS",
         "duration_ms": 4,
         "reason": "",
         "observed_rpcs": []
       }
     ]
   }
   ```
   `observed_rpcs` MAY be omitted when `--verbose` is `false`.

---

## 4. Dual-Transport Simulated Backend Contract

### 4.1 Listeners & Transport Dispatch

1. A per-scenario `SimServer` MUST bind two dedicated ephemeral localhost listeners on `127.0.0.1:0`:
   - A native gRPC (HTTP/2) listener for `TRANSPORT_GRPC`.
   - An HTTP/JSON listener accepting both HTTP/1.1 and unencrypted HTTP/2 (`h2c`) for `TRANSPORT_HTTP_JSON`.
2. Each scenario passes the active transport's listener address in `CreateClientRequest.endpoint`.
3. Both listeners MUST dispatch to the same per-scenario expectation queue and implement all eight `google.datastore.v1.Datastore` RPCs:
   - `Lookup`
   - `RunQuery`
   - `RunAggregationQuery`
   - `BeginTransaction`
   - `Commit`
   - `Rollback`
   - `AllocateIds`
   - `ReserveIds`

### 4.2 HTTP/JSON Transport Mapping

For HTTP/JSON requests, the simulated server MUST:

1. Accept only `POST` requests (return `UNIMPLEMENTED` for other HTTP methods).
2. Match path `/v1/projects/{project_id}:{verb}` (accepting both literal `:` and percent-encoded `%3A`), URL-unescape `{project_id}`, and map `{verb}` case-sensitively to the canonical RPC (`lookup`, `runQuery`, `runAggregationQuery`, `beginTransaction`, `commit`, `rollback`, `allocateIds`, `reserveIds`; return `UNIMPLEMENTED` otherwise).
3. Unmarshal non-empty request JSON bodies using `protojson.UnmarshalOptions{DiscardUnknown: false}` into the corresponding `datastorepb` request message, returning `INVALID_ARGUMENT` on unknown fields or invalid JSON.
4. Populate `req.ProjectId` from the URL path `{project_id}` if `req.ProjectId` is empty in the JSON body.
5. Copy all HTTP request headers into `metadata.MD` with lowercased keys so header assertions inspect identical structures on gRPC and REST.
6. Marshal successful responses using `protojson.MarshalOptions{UseProtoNames: false}` with `Content-Type: application/json; charset=utf-8`.
7. Map gRPC error statuses (and attached `google.rpc.ErrorInfo` details) into canonical Google API JSON error responses with the corresponding HTTP status code.

### 4.3 Expectation Queue & Alternative Valid Sequences

1. Expectations MUST be consumed in FIFO order.
2. An expectation specifies:
   - `Method` (or a set of allowed `Method`s / branch matcher when the specification allows multiple valid wire patterns).
   - Optional `Validate(req, md, transport) error`.
   - Optional `Handle(req, md, transport) (resp, error)`, or static `(Resp, Err)`.
3. If an RPC arrives when the queue is empty or its method does not match the head expectation, the simulated server MUST record an unexpected-RPC error and return `FAILED_PRECONDITION` to the client.
4. **Implicit Post-Abort Rollback Absorption:** If the preceding `Commit` returned `ABORTED`, implicit rollback absorption is enabled (default `true`), and the next queued expectation is not `Rollback`, an incoming `Rollback` RPC MUST be absorbed into `implicitRollbacks` (running any configured `implicitRollbackValidator`) and return an empty `RollbackResponse{}` without consuming the next expectation.
5. **Write-Only Transactions (Spec §8.2):** Scenarios testing write-only transactions MUST accept either:
   - `BeginTransaction` followed by `Commit(mode = TRANSACTIONAL, transaction = tx_id)`, OR
   - `Commit(mode = TRANSACTIONAL, single_use_transaction = TransactionOptions{...})`.

### 4.4 Routing & Telemetry Header Assertions (Spec §3.2)

Scenarios verifying routing and telemetry headers MUST check `metadata.MD` as follows:

1. **`x-goog-request-params`:**
   - When `database_id == ""`: MUST contain `project_id=<escaped>` (query-escaped or path-escaped) and MUST NOT contain `database_id=`.
   - When `database_id != ""`: MUST contain both `project_id=<escaped>` and `database_id=<escaped>`.
2. **`google-cloud-resource-prefix`:**
   - When `database_id == ""`: MUST match `projects/<project_id>` (raw or escaped).
   - When `database_id != ""`: MUST match either `projects/<project_id>` or `projects/<project_id>/databases/<database_id>` (raw or escaped).
3. **`x-goog-api-client`:**
   - MUST contain `gccl/<version>` with a non-empty version token (identifying the handwritten client library, not `gapic/` alone).
   - On gRPC transport, MUST contain `grpc/<version>`.
   - On HTTP/JSON transport, MUST contain `rest/<version>`.

---

## 5. Harness Protobuf Contract (`harness.proto`)

The file `conformance/datastore/proto/google/cloud/conformance/datastore/v1/harness.proto` MUST define the contract below.

### 5.1 Complete Normative Schema

```protobuf
// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

syntax = "proto3";

package google.cloud.conformance.datastore.v1;

import "google/protobuf/duration.proto";
import "google/protobuf/struct.proto";
import "google/protobuf/timestamp.proto";

option csharp_namespace = "Google.Cloud.Conformance.Datastore.V1";
option go_package = "github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb;harnesspb";
option java_multiple_files = true;
option java_package = "com.google.cloud.conformance.datastore.v1";
option ruby_package = "Google::Cloud::Conformance::Datastore::V1";

// DatastoreHarness defines the unary gRPC contract between the Spotter
// Datastore conformance driver and a thin language-specific test harness.
service DatastoreHarness {
  rpc CreateClient(CreateClientRequest) returns (CreateClientResponse);
  rpc CloseClient(CloseClientRequest) returns (CloseClientResponse);

  rpc AllocateIds(AllocateIdsHarnessRequest) returns (AllocateIdsHarnessResponse);
  rpc ReserveIds(ReserveIdsHarnessRequest) returns (ReserveIdsHarnessResponse);

  rpc Get(GetHarnessRequest) returns (GetHarnessResponse);
  rpc GetMulti(GetMultiHarnessRequest) returns (GetMultiHarnessResponse);

  rpc Put(PutHarnessRequest) returns (PutHarnessResponse);
  rpc Insert(InsertHarnessRequest) returns (InsertHarnessResponse);
  rpc Update(UpdateHarnessRequest) returns (UpdateHarnessResponse);
  rpc Delete(DeleteHarnessRequest) returns (DeleteHarnessResponse);
  rpc Mutate(MutateHarnessRequest) returns (MutateHarnessResponse);

  // Reads an entity, optionally modifies selected properties while leaving
  // others untouched, and writes it back to verify round-trip preservation
  // of legacy meaning, foreign key partitions, and unknown wire values.
  rpc RoundTripModify(RoundTripModifyHarnessRequest)
      returns (RoundTripModifyHarnessResponse);

  rpc RunQuery(RunQueryHarnessRequest) returns (RunQueryHarnessResponse);
  rpc RunAggregationQuery(RunAggregationQueryHarnessRequest)
      returns (RunAggregationQueryHarnessResponse);
  rpc RunInTransaction(RunInTransactionHarnessRequest)
      returns (RunInTransactionHarnessResponse);
}

enum Transport {
  TRANSPORT_UNSPECIFIED = 0;
  TRANSPORT_GRPC = 1;
  TRANSPORT_HTTP_JSON = 2;
}

enum ErrorKind {
  ERROR_KIND_UNSPECIFIED = 0;
  // Error originating from the simulated server or transport.
  ERROR_KIND_SERVICE = 1;
  // Request rejected locally before sending an RPC (unencodable request or invalid key shape).
  ERROR_KIND_CLIENT_VALIDATION = 2;
  // Invalid lifecycle, iterator, transaction, or response-consistency state.
  ERROR_KIND_CLIENT_STATE = 3;
  // Application callback error propagated out of RunInTransaction.
  ERROR_KIND_CALLBACK = 4;
  // Client-side deadline cancellation or timeout.
  ERROR_KIND_TIMEOUT = 5;
  // Feature, option, or transport not implemented by this client library or harness.
  ERROR_KIND_FEATURE_NOT_IMPLEMENTED = 6;
  // Outer continuation or retry loop exhausted its client budget without fabricating a service error.
  ERROR_KIND_CLIENT_EXHAUSTED = 7;
  // Explicit decoding error (e.g., when a client rejects an unknown wire Value variant).
  ERROR_KIND_CLIENT_DECODING = 8;
}

enum RpcCode {
  RPC_CODE_OK = 0;
  RPC_CODE_CANCELLED = 1;
  RPC_CODE_UNKNOWN = 2;
  RPC_CODE_INVALID_ARGUMENT = 3;
  RPC_CODE_DEADLINE_EXCEEDED = 4;
  RPC_CODE_NOT_FOUND = 5;
  RPC_CODE_ALREADY_EXISTS = 6;
  RPC_CODE_PERMISSION_DENIED = 7;
  RPC_CODE_RESOURCE_EXHAUSTED = 8;
  RPC_CODE_FAILED_PRECONDITION = 9;
  RPC_CODE_ABORTED = 10;
  RPC_CODE_OUT_OF_RANGE = 11;
  RPC_CODE_UNIMPLEMENTED = 12;
  RPC_CODE_INTERNAL = 13;
  RPC_CODE_UNAVAILABLE = 14;
  RPC_CODE_DATA_LOSS = 15;
  RPC_CODE_UNAUTHENTICATED = 16;
}

message ErrorInfoSpec {
  string reason = 1;
  string domain = 2;
  map<string, string> metadata = 3;
}

message ClientError {
  ErrorKind kind = 1;
  optional RpcCode rpc_code = 2;
  optional int32 http_status = 3;
  ErrorInfoSpec error_info = 4;
  // Diagnostic only; never asserted identically across languages.
  string message = 5;
}

message PartitionSpec {
  string project_id = 1;
  string database_id = 2;
  string namespace_id = 3;
}

message PathElementSpec {
  string kind = 1;
  oneof id_type {
    int64 id = 2;
    string name = 3;
  }
}

enum KeyKind {
  // Default: inferred from path/partition for backward compatibility, or explicit below.
  KEY_KIND_UNSPECIFIED = 0;
  // Relative key (path only; resolved against the request partition when sent).
  KEY_KIND_RELATIVE = 1;
  // Absolute key carrying an explicit PartitionSpec (sent unchanged).
  KEY_KIND_ABSOLUTE = 2;
  // Incomplete key (leaf PathElement omits id and name).
  KEY_KIND_INCOMPLETE = 3;
}

message KeySpec {
  KeyKind kind = 1;
  PartitionSpec partition_id = 2;
  repeated PathElementSpec path = 3;
}

message LatLngSpec {
  double latitude = 1;
  double longitude = 2;
}

message VectorSpec {
  repeated double elements = 1;
}

message ArraySpec {
  repeated ValueSpec values = 1;
}

// OpaqueWireValue represents an unrecognized wire Value variant preserved
// losslessly across a read-modify-write cycle.
message OpaqueWireValue {
  int32 field_number = 1;
  string raw_type_hint = 2;
}

message ValueSpec {
  bool exclude_from_indexes = 1;
  int32 meaning = 2;
  oneof value_type {
    bool is_null = 3;
    bool boolean_value = 4;
    int64 integer_value = 5;
    double double_value = 6;
    google.protobuf.Timestamp timestamp_value = 7;
    KeySpec key_value = 8;
    string string_value = 9;
    bytes blob_value = 10;
    LatLngSpec geo_point_value = 11;
    EntitySpec entity_value = 12;
    ArraySpec array_value = 13;
    VectorSpec vector_value = 14;
    OpaqueWireValue opaque_unknown = 15;
  }
}

message EntitySpec {
  KeySpec key = 1;
  map<string, ValueSpec> properties = 2;
}

message EntityMetadata {
  int64 version = 1;
  google.protobuf.Timestamp create_time = 2;
  google.protobuf.Timestamp update_time = 3;
  bytes cursor = 4;
}

message FoundEntity {
  // Point-read misses MUST normalize to found = false rather than an error.
  bool found = 1;
  EntitySpec entity = 2;
  EntityMetadata metadata = 3;
  // Populated on missing entries when returned by LookupResponse.missing.
  int64 missing_version = 4;
}

enum ReadConsistencySpec {
  READ_CONSISTENCY_UNSPECIFIED = 0;
  READ_CONSISTENCY_STRONG = 1;
  READ_CONSISTENCY_EVENTUAL = 2;
}

message ReadSpec {
  ReadConsistencySpec read_consistency = 1;
  google.protobuf.Timestamp read_time = 2;
}

message RequestOptionsSpec {
  repeated string request_tags = 1;
}

// PropertyMaskSpec uses message presence so an empty paths list (transform-only
// update) is distinct from an unset mask (full entity replacement).
message PropertyMaskSpec {
  repeated string paths = 1;
}

enum ServerValueSpec {
  SERVER_VALUE_UNSPECIFIED = 0;
  SERVER_VALUE_REQUEST_TIME = 1;
}

message PropertyTransformSpec {
  string property = 1;
  oneof transform_type {
    ServerValueSpec set_to_server_value = 2;
    ValueSpec increment = 3;
    ValueSpec maximum = 4;
    ValueSpec minimum = 5;
    ArraySpec append_missing_elements = 6;
    ArraySpec remove_all_from_array = 7;
  }
}

enum MutationOp {
  MUTATION_OP_UNSPECIFIED = 0;
  MUTATION_OP_INSERT = 1;
  MUTATION_OP_UPSERT = 2;
  MUTATION_OP_UPDATE = 3;
  MUTATION_OP_DELETE = 4;
}

enum ConflictResolutionStrategySpec {
  CONFLICT_RESOLUTION_STRATEGY_UNSPECIFIED = 0;
  CONFLICT_RESOLUTION_STRATEGY_SERVER_VALUE = 1;
  CONFLICT_RESOLUTION_STRATEGY_FAIL = 2;
}

message MutationSpec {
  MutationOp op = 1;
  EntitySpec entity = 2;
  KeySpec delete_key = 3;
  PropertyMaskSpec property_mask = 4;
  repeated PropertyTransformSpec transforms = 5;
  optional int64 base_version = 6;
  google.protobuf.Timestamp update_time = 7;
  ConflictResolutionStrategySpec conflict_resolution_strategy = 8;
}

message MutationResultSpec {
  KeySpec key = 1;
  int64 version = 2;
  google.protobuf.Timestamp create_time = 3;
  google.protobuf.Timestamp update_time = 4;
  bool conflict_detected = 5;
  repeated ValueSpec transform_results = 6;
}

message WriteResultSpec {
  KeySpec key = 1;
  MutationResultSpec mutation_result = 2;
  google.protobuf.Timestamp commit_time = 3;
  int32 index_updates = 4;
}

enum PropertyFilterOp {
  PROPERTY_FILTER_OP_UNSPECIFIED = 0;
  PROPERTY_FILTER_OP_LESS_THAN = 1;
  PROPERTY_FILTER_OP_LESS_THAN_OR_EQUAL = 2;
  PROPERTY_FILTER_OP_GREATER_THAN = 3;
  PROPERTY_FILTER_OP_GREATER_THAN_OR_EQUAL = 4;
  PROPERTY_FILTER_OP_EQUAL = 5;
  PROPERTY_FILTER_OP_IN = 6;
  PROPERTY_FILTER_OP_NOT_EQUAL = 7;
  PROPERTY_FILTER_OP_HAS_ANCESTOR = 8;
  PROPERTY_FILTER_OP_NOT_IN = 9;
}

enum CompositeFilterOp {
  COMPOSITE_FILTER_OP_UNSPECIFIED = 0;
  COMPOSITE_FILTER_OP_AND = 1;
  COMPOSITE_FILTER_OP_OR = 2;
}

message PropertyFilterSpec {
  string property = 1;
  PropertyFilterOp op = 2;
  ValueSpec value = 3;
}

message CompositeFilterSpec {
  CompositeFilterOp op = 1;
  repeated FilterSpec filters = 2;
}

message FilterSpec {
  oneof filter_type {
    PropertyFilterSpec property_filter = 1;
    CompositeFilterSpec composite_filter = 2;
  }
}

enum OrderDirection {
  ORDER_DIRECTION_UNSPECIFIED = 0;
  ORDER_DIRECTION_ASCENDING = 1;
  ORDER_DIRECTION_DESCENDING = 2;
}

message OrderSpec {
  string property = 1;
  OrderDirection direction = 2;
}

enum DistanceMeasureSpec {
  DISTANCE_MEASURE_UNSPECIFIED = 0;
  DISTANCE_MEASURE_EUCLIDEAN = 1;
  DISTANCE_MEASURE_COSINE = 2;
  DISTANCE_MEASURE_DOT_PRODUCT = 3;
}

message FindNearestSpec {
  string vector_property = 1;
  VectorSpec query_vector = 2;
  DistanceMeasureSpec distance_measure = 3;
  optional int32 limit = 4;
  string distance_result_property = 5;
  optional double distance_threshold = 6;
}

message StructuredQuerySpec {
  // Single-kind convenience field; ignored when kinds is non-empty.
  string kind = 1;
  // Multi-kind list mirroring google.datastore.v1.Query.kind.
  repeated string kinds = 14;
  KeySpec ancestor_key = 2;
  FilterSpec filter = 3;
  repeated string projections = 4;
  bool keys_only = 5;
  bool distinct = 6;
  repeated string distinct_on = 7;
  repeated OrderSpec orders = 8;
  optional int32 limit = 9;
  optional int32 offset = 10;
  bytes start_cursor = 11;
  bytes end_cursor = 12;
  FindNearestSpec find_nearest = 13;
}

message GqlBindingSpec {
  oneof binding_type {
    ValueSpec value = 1;
    bytes cursor = 2;
  }
}

message GqlQuerySpec {
  string query_string = 1;
  bool allow_literals = 2;
  map<string, GqlBindingSpec> named_bindings = 3;
  repeated GqlBindingSpec positional_bindings = 4;
}

enum AggregationOp {
  AGGREGATION_OP_UNSPECIFIED = 0;
  AGGREGATION_OP_COUNT = 1;
  AGGREGATION_OP_SUM = 2;
  AGGREGATION_OP_AVG = 3;
}

message AggregationSpec {
  AggregationOp op = 1;
  string alias = 2;
  string property = 3;
  optional int64 up_to = 4;
}

enum MoreResultsTypeSpec {
  MORE_RESULTS_TYPE_UNSPECIFIED = 0;
  MORE_RESULTS_TYPE_NOT_FINISHED = 1;
  MORE_RESULTS_TYPE_MORE_RESULTS_AFTER_LIMIT = 2;
  MORE_RESULTS_TYPE_MORE_RESULTS_AFTER_CURSOR = 3;
  MORE_RESULTS_TYPE_NO_MORE_RESULTS = 4;
}

message ExplainOptionsSpec {
  bool analyze = 1;
}

message PlanSummaryView {
  repeated google.protobuf.Struct indexes_used = 1;
}

message ExecutionStatsView {
  int64 results_returned = 1;
  google.protobuf.Duration execution_duration = 2;
  int64 read_operations = 3;
  google.protobuf.Struct debug_stats = 4;
}

message ExplainMetricsView {
  PlanSummaryView plan_summary = 1;
  ExecutionStatsView execution_stats = 2;
}

message ClientPolicySpec {
  // Caps per-RPC transport retries when > 0 (1 = no per-RPC retries).
  optional int32 max_rpc_attempts = 1;
  // Caps deferred Lookup continuation rounds when > 0.
  optional int32 max_deferred_rounds = 2;
  // Optional fast initial backoff for deterministic retry tests.
  google.protobuf.Duration initial_backoff = 3;
}

message CreateClientRequest {
  string project_id = 1;
  string database_id = 2;
  string namespace_id = 3;
  // Endpoint of the simulated server in host:port form.
  string endpoint = 4;
  Transport transport = 5;
  ClientPolicySpec policy = 6;
}

message CreateClientResponse {
  string client_id = 1;
  ClientError error = 2;
}

message CloseClientRequest {
  string client_id = 1;
}

message CloseClientResponse {}

message AllocateIdsHarnessRequest {
  string client_id = 1;
  string namespace_id = 2;
  repeated KeySpec incomplete_keys = 3;
  RequestOptionsSpec request_options = 4;
}

message AllocateIdsHarnessResponse {
  repeated KeySpec allocated_keys = 1;
  ClientError error = 2;
}

message ReserveIdsHarnessRequest {
  string client_id = 1;
  string namespace_id = 2;
  repeated KeySpec keys = 3;
  // When sequential_count > 0, invoke the client library's sequential ID reservation helper.
  KeySpec sequential_start_key = 4;
  int64 sequential_count = 5;
  RequestOptionsSpec request_options = 6;
}

message ReserveIdsHarnessResponse {
  ClientError error = 1;
}

message GetHarnessRequest {
  string client_id = 1;
  string namespace_id = 2;
  KeySpec key = 3;
  ReadSpec read_spec = 4;
  PropertyMaskSpec property_mask = 5;
  RequestOptionsSpec request_options = 6;
  // When true, call the full-fidelity single-key read API rather than a lossy convenience wrapper.
  bool full_fidelity = 7;
}

message GetHarnessResponse {
  FoundEntity result = 1;
  google.protobuf.Timestamp read_time = 2;
  ClientError error = 3;
}

message GetMultiHarnessRequest {
  string client_id = 1;
  string namespace_id = 2;
  repeated KeySpec keys = 3;
  ReadSpec read_spec = 4;
  PropertyMaskSpec property_mask = 5;
  RequestOptionsSpec request_options = 6;
}

message GetMultiHarnessResponse {
  repeated FoundEntity results = 1;
  google.protobuf.Timestamp read_time = 2;
  ClientError error = 3;
}

message PutHarnessRequest {
  string client_id = 1;
  string namespace_id = 2;
  EntitySpec entity = 3;
  repeated PropertyTransformSpec transforms = 4;
  RequestOptionsSpec request_options = 5;
}

message PutHarnessResponse {
  KeySpec key = 1;
  WriteResultSpec write_result = 2;
  ClientError error = 3;
}

message InsertHarnessRequest {
  string client_id = 1;
  string namespace_id = 2;
  EntitySpec entity = 3;
  RequestOptionsSpec request_options = 4;
}

message InsertHarnessResponse {
  KeySpec key = 1;
  WriteResultSpec write_result = 2;
  ClientError error = 3;
}

message UpdateHarnessRequest {
  string client_id = 1;
  string namespace_id = 2;
  EntitySpec entity = 3;
  RequestOptionsSpec request_options = 4;
}

message UpdateHarnessResponse {
  WriteResultSpec write_result = 1;
  ClientError error = 2;
}

message DeleteHarnessRequest {
  string client_id = 1;
  string namespace_id = 2;
  repeated KeySpec keys = 3;
  // When true (or when len(keys) > 1), invoke batch DeleteMulti if distinct from Delete.
  bool batch = 4;
  RequestOptionsSpec request_options = 5;
}

message DeleteHarnessResponse {
  repeated WriteResultSpec write_results = 1;
  ClientError error = 2;
}

message MutateHarnessRequest {
  string client_id = 1;
  string namespace_id = 2;
  repeated MutationSpec mutations = 3;
  RequestOptionsSpec request_options = 4;
}

message MutateHarnessResponse {
  repeated MutationResultSpec results = 1;
  google.protobuf.Timestamp commit_time = 2;
  int32 index_updates = 3;
  ClientError error = 4;
}

message RoundTripModifyHarnessRequest {
  string client_id = 1;
  KeySpec key = 2;
  // Properties to replace with new values before writing back via Upsert.
  map<string, ValueSpec> replace_properties = 3;
  // Properties to touch mutably (if language supports mutable access) without replacing their value.
  repeated string touch_properties = 4;
}

message RoundTripModifyHarnessResponse {
  EntitySpec read_entity = 1;
  ClientError error = 2;
}

message RunQueryHarnessRequest {
  string client_id = 1;
  string namespace_id = 2;
  oneof query_spec {
    StructuredQuerySpec structured_query = 3;
    GqlQuerySpec gql_query = 4;
  }
  ReadSpec read_spec = 5;
  PropertyMaskSpec property_mask = 6;
  ExplainOptionsSpec explain_options = 7;
  RequestOptionsSpec request_options = 8;
  // If > 0, stop iterating after N entities and capture the iterator's cursor.
  int32 stop_after_items = 9;
  // If true, inspect explain_metrics before iterator exhaustion and return any error.
  bool check_explain_before_done = 10;
  // If true, pass decoded result entities back through Put on the same client.
  bool round_trip_upsert_results = 11;
  // If true, call Next() once more after observing a terminal iterator error to verify
  // the iterator does not report normal completion afterwards.
  bool check_after_terminal_error = 12;
}

message RunQueryHarnessResponse {
  repeated KeySpec keys = 1;
  repeated EntitySpec entities = 2;
  repeated EntityMetadata entity_metadata = 3;
  bytes cursor = 4;
  MoreResultsTypeSpec more_results = 5;
  google.protobuf.Timestamp read_time = 6;
  ExplainMetricsView explain_metrics = 7;
  ClientError error = 8;
  // Result of the extra Next() call when check_after_terminal_error is true.
  ClientError after_terminal_error = 9;
}

message RunAggregationQueryHarnessRequest {
  string client_id = 1;
  string namespace_id = 2;
  oneof base_query {
    StructuredQuerySpec structured_query = 3;
    GqlQuerySpec gql_query = 4;
  }
  repeated AggregationSpec aggregations = 5;
  ReadSpec read_spec = 6;
  ExplainOptionsSpec explain_options = 7;
  RequestOptionsSpec request_options = 8;
}

message AggregationResultRow {
  map<string, ValueSpec> properties = 1;
}

message RunAggregationQueryHarnessResponse {
  // Convenience single-row map (populated when rows has 1 entry).
  map<string, ValueSpec> results = 1;
  // Full ordered rows from AggregationResultBatch.aggregation_results.
  repeated AggregationResultRow rows = 2;
  google.protobuf.Timestamp read_time = 3;
  ExplainMetricsView explain_metrics = 4;
  ClientError error = 5;
}

message TxGetStep {
  KeySpec key = 1;
  PropertyMaskSpec property_mask = 2;
  string namespace_id = 3;
}

message TxGetMultiStep {
  repeated KeySpec keys = 1;
  PropertyMaskSpec property_mask = 2;
  string namespace_id = 3;
}

message TxRunQueryStep {
  oneof query_spec {
    StructuredQuerySpec structured_query = 1;
    GqlQuerySpec gql_query = 2;
  }
  string namespace_id = 3;
  PropertyMaskSpec property_mask = 4;
  ExplainOptionsSpec explain_options = 5;
  int32 stop_after_items = 6;
}

message TxRunAggregationQueryStep {
  oneof base_query {
    StructuredQuerySpec structured_query = 1;
    GqlQuerySpec gql_query = 2;
  }
  string namespace_id = 3;
  repeated AggregationSpec aggregations = 4;
  ExplainOptionsSpec explain_options = 5;
}

message TxMutateStep {
  repeated MutationSpec mutations = 1;
  // Optional IDs paired index-for-index with mutations to expose resolved
  // MutationResultSpec and keys after Commit.
  repeated string pending_token_ids = 2;
  // When true, use transaction Put/Insert/Update/Delete helpers instead of Mutate where applicable.
  bool use_convenience_methods = 3;
  // When true, capture the pending token on attempt 1 and try resolving it against
  // the winning CommitResult if the transaction retries.
  bool capture_stale_attempt_token = 4;
}

message TxParallelReadsStep {
  repeated KeySpec keys = 1;
}

message TxFailStep {
  string message = 1;
  // When true, return a retryable Datastore error (e.g., from a prior failed read
  // or constructed Aborted error) instead of an application error.
  bool retryable_datastore_error = 2;
}

message TransactionStep {
  oneof step {
    TxGetStep get = 1;
    TxGetMultiStep get_multi = 2;
    TxRunQueryStep run_query = 3;
    TxRunAggregationQueryStep run_aggregation_query = 4;
    TxMutateStep mutate = 5;
    TxParallelReadsStep parallel_reads = 6;
    TxFailStep fail_callback = 7;
  }
}

message TxParallelReadsResult {
  repeated FoundEntity results = 1;
}

message TransactionStepResult {
  oneof result {
    FoundEntity get_result = 1;
    GetMultiHarnessResponse get_multi_result = 2;
    RunQueryHarnessResponse run_query_result = 3;
    RunAggregationQueryHarnessResponse run_aggregation_query_result = 4;
    TxParallelReadsResult parallel_reads_result = 5;
  }
}

message RunInTransactionHarnessRequest {
  string client_id = 1;
  bool read_only = 2;
  google.protobuf.Timestamp read_time = 3;
  int32 max_attempts = 4;
  bool begin_later = 5;
  repeated TransactionStep steps = 6;
  // Optional client-level policy overrides for retry-layering tests.
  ClientPolicySpec policy = 7;
}

message RunInTransactionHarnessResponse {
  int32 callback_attempts = 1;
  repeated TransactionStepResult step_results = 2;
  google.protobuf.Timestamp commit_time = 3;
  int32 index_updates = 4;
  map<string, KeySpec> resolved_pending_keys = 5;
  map<string, MutationResultSpec> resolved_mutation_results = 6;
  ClientError stale_token_error = 7;
  ClientError error = 8;
}
```

### 5.2 KeyKind & Partition Semantics

1. On harness **inputs**:
   - `KEY_KIND_RELATIVE` (or `KEY_KIND_UNSPECIFIED` with empty `partition_id`): the harness MUST construct a relative key (or single-key-type key with no bound project/database; if `partition_id.namespace_id` is non-empty on a relative key and the library supports namespace-scoped relative keys, apply it; otherwise use request `namespace_id`).
   - `KEY_KIND_ABSOLUTE`: the harness MUST construct an `AbsoluteKey` using `partition_id` (`project_id`, `database_id`, `namespace_id`). Single-key-type libraries that cannot represent foreign `project_id` or `database_id` values on keys MUST return `ERROR_KIND_FEATURE_NOT_IMPLEMENTED` when `partition_id.project_id` or `partition_id.database_id` differs from the client.
   - `KEY_KIND_INCOMPLETE`: the harness MUST construct an incomplete key (leaf `PathElement` has `kind` only).
2. On harness **outputs**:
   - Every key returned by the harness (on `FoundEntity.entity.key`, `WriteResultSpec.key`, `MutationResultSpec.key`, `AllocateIdsHarnessResponse.allocated_keys`, `RunQueryHarnessResponse.keys`/`entities`, `resolved_pending_keys`, and decoded `key_value` properties) MUST populate `KeySpec.kind = KEY_KIND_ABSOLUTE` and `KeySpec.partition_id` with the decoded `project_id`, `database_id`, and `namespace_id` (from the `AbsoluteKey` or the single-key-type response's `partition_id`).
   - Embedded-entity incomplete keys decoded from the server MUST populate `KeySpec.kind = KEY_KIND_INCOMPLETE` and retain their decoded `partition_id`.

### 5.3 JSON Transport IEEE 754 Caveat

Because RFC 8259 JSON does not distinguish `-0.0` from `0.0`, scenarios comparing `double_value` over `TRANSPORT_HTTP_JSON` MUST treat `-0.0` and `0.0` as equivalent, while scenarios running over `TRANSPORT_GRPC` MUST assert exact IEEE 754 bit equality (including `-0.0`, `NaN`, `+Inf`, and `-Inf`).

### 5.4 Schema Evolution & Compatibility

1. Changes to `harness.proto` MUST be backwards-compatible and strictly additive (new fields, enum values, and RPCs MUST NOT renumber or reuse tags or alter existing field semantics).
2. Drivers MUST classify gRPC `codes.Unimplemented` returned by any `DatastoreHarness` RPC identically to `ERROR_KIND_FEATURE_NOT_IMPLEMENTED` so newer driver binaries degrade cleanly against older language harnesses.

---

## 6. Normative Scenario Catalog

The driver MUST register all 93 scenarios below in deterministic category order. Each scenario runs against every enabled transport (`grpc`, `rest`). Unless noted otherwise, each scenario creates a fresh client via `CreateClient` and cleans it up via `CloseClient`.

### 6.1 `headers` (6 Scenarios)

| Scenario | Spec Ref | Wire Expectations & Client Assertions |
| :--- | :--- | :--- |
| `HeaderDefaultDatabase` | §3.1, §3.2 | Client created with `database_id=""`. `Get` triggers `Lookup` with `project_id="test-project"`, `database_id=""`, valid `x-goog-request-params`, `google-cloud-resource-prefix`, and `x-goog-api-client` (`gccl/` + active transport token). Missing entity normalizes to `found=false` with nil error. |
| `HeaderNamedDatabaseRoutingAndEscaping` | §3.1, §3.2 | Client created with `project_id="proj-1"`, `database_id="test-db#1"`. Exercises `Put` (`Commit`), `Get` (`Lookup`), `RunQuery`, and `AllocateIds`. Every RPC MUST carry URL-escaped `x-goog-request-params`, valid `google-cloud-resource-prefix`, `x-goog-api-client`, and matching `project_id`/`database_id` wire fields. |
| `HeaderClientDefaultNamespace` | §3.1 | Client created with `namespace_id="tenant-a"`. `Get` stamps `keys[0].partition_id.namespace_id="tenant-a"`; `RunQuery` stamps `partition_id.namespace_id="tenant-a"`. |
| `HeaderPerRequestNamespaceOverrides` | §3.1, §4.1, §9.1 | Client has default `namespace_id="default-ns"`. Overrides `namespace_id` at the request level on `Get`, `Put`, `AllocateIds`, `RunQuery`, and `RunAggregationQuery`. Relative keys and query partitions MUST resolve to the request override, while an absolute key in a foreign namespace MUST be sent unchanged (the client MUST NOT reject or rewrite it). |
| `HeaderRequestTagsPassThrough` | §3.2, §2.5 | Sends `RequestOptionsSpec.request_tags` (including >50 tags or >510-char tag) on `Get`, `Put`, `RunQuery`, and `RunAggregationQuery`. Client MUST forward `request_options.request_tags` unchanged without local truncation or validation. |
| `HeaderKeyClientIndependenceAndEquality` | §4.1, §4.3 | Reads an entity via `Get` using a relative key; server returns full `AbsoluteKey` with `project_id` and `database_id`. Returned key carries full `PartitionSpec` and matches expected path and partition. |

### 6.2 `keys` (12 Scenarios)

| Scenario | Spec Ref | Wire Expectations & Client Assertions |
| :--- | :--- | :--- |
| `KeyCompleteIDAndNameRoundTrip` | §4.1, §4.3 | `GetMulti` with one integer-ID relative key and one string-name relative key round-trips both keys through `Lookup` accurately. |
| `KeyMultiLevelAncestorPath` | §4.1, §4.3 | `Put` with 3-element path (`Org/acme -> Project/100 -> Task/build`) preserves full ancestor path on wire `Commit` and returned key. |
| `KeyAllocateIds` | §4.5 | `AllocateIds` with root and child incomplete keys on a named database validates wire request and returns allocated complete keys with server partition. |
| `KeyReserveIds` | §4.5 | `ReserveIds` sends complete keys and routing headers in `ReserveIdsRequest` and succeeds. |
| `KeyReserveIdsSequential` | §4.5 | `ReserveIds` with `sequential_start_key` (`id=100`) and `sequential_count=3` expands to keys `[100, 101, 102]` when sent. |
| `KeyRejectIncompleteOnLookupUpdateDelete` | §4.2, §7.1 | Passing an incomplete key to `Get`, `Update`, or `Delete` MUST fail locally with `ERROR_KIND_CLIENT_VALIDATION` and send zero RPCs. |
| `KeyRejectIncompleteAncestor` | §4.2 | Passing a key whose non-leaf ancestor `PathElement` is incomplete to `Put` MUST fail locally with `ERROR_KIND_CLIENT_VALIDATION` and send zero RPCs. |
| `KeyRelativeVsAbsoluteResolution` | §4.1, §12.1 | Single `Mutate` / `GetMulti` mixing a relative key (resolved to client/request partition) and an absolute key in another namespace/database (sent unchanged). |
| `KeyLookupMixedNamespacesNoPathDedup` | §4.1, §6.1, §12.1 | `GetMulti` given two keys with the same path `(Task, "k1")` in different namespaces (`"ns-a"` and `"ns-b"`). Wire `LookupRequest.keys` MUST contain 2 distinct keys (never deduplicated by path alone), and positional results MUST match their respective namespaces. |
| `KeyDecodedOutputsCarryFullPartition` | §4.1, §12.1 | Verifies decoded keys in `Get`, `RunQuery`, `Put` (`MutationResult.key`), and `AllocateIds` all carry full server `PartitionId` (`project_id`, `database_id`, `namespace_id`). |
| `KeyForeignNamespaceValueRoundTripAndLookup` | §4.1, §5.2, §12.1 | `RoundTripModify` reads an entity containing a `key_value` property referencing foreign namespace `"other-ns"` (same project/db), updates another property, and writes it back; wire `Commit` MUST preserve `"other-ns"` on `key_value`. Subsequent `Get` using the decoded key value MUST request `"other-ns"`. |
| `KeyEmbeddedIncompleteKeyPreservesPartition` | §4.1, §5.1 | Reads an entity containing an embedded entity with an incomplete key and a foreign namespace partition, modifies an unrelated property via `RoundTripModify`, and verifies the embedded key's incomplete path and partition survive write-back unchanged. |

### 6.3 `values` (8 Scenarios)

| Scenario | Spec Ref | Wire Expectations & Client Assertions |
| :--- | :--- | :--- |
| `ValueAllCoreTypesRoundTrip` | §5.1, §5.2 | Round-trips all 11 wire `Value` types (`null`, `bool`, `int64`, `double` including `NaN`, `+Inf`, `-Inf`, and `-0.0` per §5.3, microsecond `Timestamp`, `string`, `bytes`, `Key`, `GeoPoint`, embedded `Entity` with complete/incomplete/keyless keys, and `Array`) through `Put` + `Get`. |
| `ValueVectorEmbeddingRoundTrip` | §5.2 | `Put` + `Get` with `VectorValue` verifies wire encoding as `EntityValue{"__type__": "__vector__", "value": ArrayValue([double...])}` and lossless round-trip. |
| `ValueExcludeFromIndexesScalarAndLargeUnindexed` | §5.2, §5.3 | Round-trips >1,500 B string and blob with `exclude_from_indexes=true` alongside an indexed string (`exclude_from_indexes=false`) without client-side size rejection. |
| `ValueExcludeFromIndexesArrayPropagation` | §5.3 | Unindexed `ArrayValue` MUST serialize with `exclude_from_indexes=false` on the outer `Value` and `exclude_from_indexes=true` on every inner element `Value`, round-tripping back as an unindexed array. |
| `ValueDirectlyNestedArrayPassThrough` | §2.5, §5.2 | `Put` with directly nested `ArrayValue` MUST NOT reject locally; client MUST send nested `ArrayValue` to `Commit` and surface server `INVALID_ARGUMENT` as `ERROR_KIND_SERVICE`. |
| `ValueOutOfRangeGeoPointPassThrough` | §2.5, §5.2 | `Put` with out-of-range latitude/longitude (`95.0, 200.0`) or `NaN` MUST be forwarded on the wire and surface server `INVALID_ARGUMENT` (and decode cleanly if returned by server). |
| `ValueLegacyMeaningPreservedAndClearedOnReplace` | §5.3, §12.1 | Server returns entity with `prop_keep` (`meaning = 9`) and `prop_replace` (`meaning = 9`). `RoundTripModify` optionally touches `prop_keep` without replacing it and replaces `prop_replace`'s value. Wire `Commit` MUST retain `meaning = 9` on `prop_keep` (if library retains legacy meanings) and MUST clear `meaning` on `prop_replace`. |
| `ValueUnknownWireTypePreservedOrExplicitError` | §2.5, §5.2, §12.1 | Simulated server returns an entity containing a `Value` with an unset `value_type` / unknown field alongside normal property `x`. Client MUST NOT coerce the unknown value to `Null`; it MUST either preserve it losslessly on `RoundTripModify` write-back or return `ERROR_KIND_CLIENT_DECODING`. |

### 6.4 `lookup` (10 Scenarios)

| Scenario | Spec Ref | Wire Expectations & Client Assertions |
| :--- | :--- | :--- |
| `LookupSingleFoundAndMissing` | §6.1 | `Get` returns `found=true` with entity when in `LookupResponse.found`, and `found=false` with nil error when in `LookupResponse.missing`. |
| `LookupExposesEntityMetadata` | §6.1 | `Get` (`full_fidelity=true`) exposes `EntityMetadata.version`, `create_time`, and `update_time`. |
| `LookupFullFidelityReadTimeAndMissingVersion` | §6.1, §2.8 | `Get` and `GetMulti` expose `LookupResponse.read_time` and `FoundEntity.missing_version` for missing entries. |
| `LookupBatchDedupOrderAndMissing` | §6.1 | `GetMulti([k1, k2, k1, k3])` sends 3 deduplicated keys on wire, handles out-of-order `found`/`missing` lists, and returns 4 aligned results `[found(e1), missing(k2), found(e1), found(e3)]`. |
| `LookupBatchDeferredMultiRoundLoop` | §6.1, §12.1 | Round 1 returns `found=[e1], deferred=[k2, k3]`; Round 2 requests `[k2, k3]` and returns `found=[e3], missing=[k2]`. Positional output aligns all 3 results. |
| `LookupEmptyPartitionIdCanonicalization` | §6.1, §4.1 | `LookupResponse` omits `partition_id` (or returns empty `PartitionId{}`) on `found`, `missing`, and `deferred` keys on a named database. Client aligns results and issues round 2 with resolved project/database. |
| `LookupUnmentionedKeyError` | §6.1 | Server omits one requested key from `found`, `missing`, and `deferred`. Client MUST fail with `ERROR_KIND_CLIENT_STATE` instead of silently treating it as missing. |
| `LookupEventualConsistency` | §6.2 | `Get` with `READ_CONSISTENCY_EVENTUAL` sets `read_options.read_consistency = EVENTUAL` on wire. |
| `LookupReadTime` | §6.2 | `Get` with `read_time` sets `read_options.read_time` on wire. |
| `LookupWithPropertyMask` | §6.3 | `Get` with `PropertyMask(["title", "metadata.author"])` forwards `LookupRequest.property_mask`. |

### 6.5 `mutations` (13 Scenarios)

| Scenario | Spec Ref | Wire Expectations & Client Assertions |
| :--- | :--- | :--- |
| `MutationPutUpsertAndIncompleteInsert` | §7.1, §7.2 | `Put` with complete key emits `Upsert` and normalizes omitted `MutationResult.key` back to complete `AbsoluteKey`; `Put` with incomplete key emits `Insert` and returns server-allocated `Key`. |
| `MutationInsertAlreadyExistsWithErrorInfo` | §3.5, §7.1 | `Insert` succeeds once, then surfaces `ALREADY_EXISTS` plus `google.rpc.ErrorInfo` (`reason`, `domain`, `metadata`) in `ClientError`. |
| `MutationUpdateNotFound` | §7.1 | `Update` emits `Mutation.update` and surfaces `NOT_FOUND` as `ERROR_KIND_SERVICE`. |
| `MutationDeletePreservesBatch` | §7.1, §7.6 | `Delete` (`k1`) emits 1 `Delete`; batch `Delete([k1, k2, k1])` preserves all 3 `Delete` mutations in order without client-side deduplication. |
| `MutationAtomicBatchMutate` | §7.1, §7.2 | `Mutate` sends `[Insert(incomplete), Upsert, Update, Delete]` in a single `NON_TRANSACTIONAL` `CommitRequest` and aligns all 4 `MutationResultSpec` entries. |
| `MutationUpsertIncompleteKeyEmitsInsert` | §7.1, §7.2, §8.3 | Both non-transactional `Put(incomplete)` and transactional `Upsert(incomplete)` emit `Mutation.insert` on the wire and resolve the allocated key. |
| `MutationPartialUpdatePropertyMask` | §7.5 | `Mutate` `Update` with `PropertyMask(["status", "count"])` sets `Mutation.property_mask.paths`. |
| `MutationPropertyTransformsAndEmptyMask` | §7.4, §7.5 | `Mutate` `Update` with empty `PropertyMask{paths: []}` and all 6 `PropertyTransform` types (`REQUEST_TIME`, `Increment`, `Maximum`, `Minimum`, `AppendMissingElements`, `RemoveAllFromArray`) preserves the empty `PropertyMask` and all 6 transforms on the wire. |
| `MutationExposesMutationResultMetadata` | §7.2, §7.4 | `Mutate` returns `MutationResult.version`, `update_time`, `create_time`, and `transform_results` in request order. |
| `MutationWriteResultAndCommitMetadata` | §2.8, §7.1, §7.2 | Convenience writes (`Put`, `Insert`, `Update`, `Delete`) and `Mutate` expose `commit_time` and `index_updates` from `CommitResponse`. |
| `MutationConflictPreconditions` | §7.3 | `Mutate` forwards `base_version` and `update_time` conflict preconditions and surfaces `ABORTED` as `ERROR_KIND_SERVICE`. |
| `MutationConflictResolutionServerValueAndFail` | §2.5, §7.3 | Sends `conflict_resolution_strategy = SERVER_VALUE` (verifying `conflict_detected = true` on `MutationResultSpec`) and `conflict_resolution_strategy = FAIL` (forwarding `FAILED_PRECONDITION` / `ABORTED` service error), plus `conflict_resolution_strategy` without precondition forwarded to service. |
| `MutationNonFiniteIncrementAndServiceLimitsPassThrough` | §2.5, §7.4, §7.7 | Sends `Increment(NaN)` and oversized (>1,500 B) kind/key name without client-side rejection; verifies wire forwarding and service error propagation. |

### 6.6 `queries` (25 Scenarios)

| Scenario | Spec Ref | Wire Expectations & Client Assertions |
| :--- | :--- | :--- |
| `QueryPropertyFiltersAllOps` | §9.1 | Verifies all 8 property comparison operators (`<`, `<=`, `>`, `>=`, `=`, `!=`, `IN`, `NOT_IN`). |
| `QueryNestedCompositeAndOrFilters` | §9.1 | Verifies nested `AND(prop, OR(prop1, prop2))` filter tree on wire. |
| `QueryAncestorAndKindless` | §9.1 | Verifies `HasAncestor` adds `__key__ HAS_ANCESTOR` filter and kindless query sends empty `Query.kind`. |
| `QueryMultiKindListPassThrough` | §2.5, §9.1 | Sends `StructuredQuerySpec.kinds = ["KindA", "KindB"]`; client MUST forward both kinds and surface server `INVALID_ARGUMENT` rather than rejecting locally. |
| `QueryProjectionAndDistinctOn` | §9.1 | Verifies `Query.projection` and `Query.distinct_on` on wire and projected result decoding. |
| `QueryProjectionKeylessEntity` | §5.1, §9.1 | Decodes `PROJECTION` `EntityResult` with `key = nil` without deserialization failure. |
| `QueryProjectionMeaning18RoundTripStripsMeaning` | §5.3, §9.1, §12.1 | Reads projected entity with `meaning = 18` values and writes it back via `Put`; wire `Commit` MUST have zero `meaning == 18` values anywhere in the entity. |
| `QueryKeysOnlyOrderLimitOffset` | §9.1 | Verifies `__key__` projection (`KeysOnly`), multi-property `Order`, `limit`, and `offset`. |
| `QueryNegativeOffsetPassThrough` | §2.5, §9.1 | Sends `offset = -1`; client MUST forward `-1` on wire and surface server `INVALID_ARGUMENT`. |
| `QueryMultiBatchPaginationAndSkippedResults` | §9.3, §12.1 | 3-batch `NOT_FINISHED` pagination: batch 1 skips 2 (`skipped_cursor="sc1"`), batch 2 skips 1 (`offset` decremented `3->1->0`) and returns 1 entity (`end_cursor="ec2"`), batch 3 updates `limit` (`3->2`) and completes. |
| `QueryMidBatchStopCursor` | §9.3, §12.1 | Batch returns 3 entities (`c1, c2, c3`, `end_cursor="batch_end"`). Stopping after 2 items MUST yield `cursor == "c2"`, NOT `"batch_end"`. |
| `QueryReadPropertyMask` | §9.1 | Forwards `RunQueryRequest.property_mask`. |
| `QueryResultEntityMetadataAndMoreResults` | §9.3, §2.8 | Exposes per-entity `EntityMetadata` (`version`, `create_time`, `update_time`, `cursor`), batch `read_time`, and terminal `MoreResultsTypeSpec` (`MORE_RESULTS_AFTER_LIMIT` / `NO_MORE_RESULTS`). |
| `QueryUnknownOrUnspecifiedMoreResultsError` | §2.8, §9.3 | Server returns `MORE_RESULTS_TYPE_UNSPECIFIED` (or unrecognized enum value) on `QueryResultBatch`. Iterator MUST fail with `ERROR_KIND_CLIENT_STATE` and MUST NOT fold into `NO_MORE_RESULTS`. |
| `QueryFindNearestVectorSearch` | §9.1 | Verifies `FindNearest` (`vector_property`, `__vector__` query vector, `distance_measure`, `limit`, `distance_result_property`, `distance_threshold`). |
| `QueryGqlWithBindingsAndContinuation` | §9.2, §9.3 | Sends `GqlQuery` with `allow_literals=false`, named value binding, and positional cursor binding; continues `NOT_FINISHED` batch using compiled `RunQueryResponse.query` and `start_cursor`. |
| `QueryGqlContinuationSwitchToStructured` | §9.2, §9.3 | Sends `GqlQuery` with `allow_literals=true`, `LIMIT 2 OFFSET 2`. Batch 1 skips 2 and returns compiled `Query`; batch 2 MUST clear `gql_query` and send compiled `Query` with `offset=0`, `limit=2`, and `start_cursor=skipped_cursor`. |
| `QueryAggregationsCountSumAvg` | §10.1, §10.2 | Verifies `COUNT`, `SUM`, `AVG` with explicit aliases, `EVENTUAL` read consistency, and `read_time` snapshot. |
| `QueryAggregationCountUpTo` | §10.1 | Verifies `Count(up_to=500)` on wire and result decoding. |
| `QueryAggregationMultiRowAndReadTime` | §10.2 | Server returns 2 `AggregationResult` rows in `AggregationResultBatch.aggregation_results` with `read_time`. Harness response MUST preserve both rows in order plus `read_time`. |
| `QueryExplainPlanOnlyAndAnalyze` | §11.1, §11.2 | Verifies plan-only (`analyze=false`, 0 entities, `PlanSummary` only), 2-batch `analyze=true` entity query (`PlanSummary` + `ExecutionStats`), and `analyze=true` aggregation query. |
| `QueryExplainBeforeDoneClientStateError` | §11.2, §12.1 | Multi-batch `NOT_FINISHED` query where `explain_metrics` is inspected before iteration completes; MUST return `ERROR_KIND_CLIENT_STATE`. |
| `QueryExplainMetricsPreExhaustion` | §11.2 | Single-batch `NO_MORE_RESULTS` query with unconsumed items where `explain_metrics` is inspected before exhausting the iterator; MUST return `ERROR_KIND_CLIENT_STATE`. |
| `QueryMultiBatchTransientRecovery` | §2.7, §9.3, §12.1 | Batch 1 succeeds (`NOT_FINISHED`); batch 2 fails transiently (`UNAVAILABLE`) once then recovers and completes cleanly. |
| `QueryTerminalErrorStickyNext` | §2.8, §9.3, §12.1 | Batch 1 succeeds (`NOT_FINISHED`); batch 2 fails terminally (`PERMISSION_DENIED`) and `check_after_terminal_error=true` verifies subsequent `Next()` still returns an error rather than normal completion. *(Languages whose idiomatic streams or iterators terminate normally after yielding a terminal error MAY explicitly skip this scenario without losing transient-recovery coverage.)* |

### 6.7 `retries` (6 Scenarios)

| Scenario | Spec Ref | Wire Expectations & Client Assertions |
| :--- | :--- | :--- |
| `RetryIdempotentUnavailableLookupQueryAggregationReserveIds` | §3.4 | Injects `UNAVAILABLE` once before success on `Lookup`, `RunQuery`, `RunAggregationQuery`, and `ReserveIds` (over both gRPC and HTTP `POST`). All 4 MUST retry automatically and succeed. |
| `RetryNoRetryCommitAndAllocateIdsDeadlineExceeded` | §3.4 | Injects `DEADLINE_EXCEEDED` on `Put` (`Commit`) and `AllocateIds`. Client MUST issue exactly 1 RPC each and surface `DEADLINE_EXCEEDED`. |
| `RetryNoRetryBeginTransactionDeadlineExceeded` | §3.4 | Injects `DEADLINE_EXCEEDED` on `BeginTransaction` (`begin_later=false`, `max_attempts=1`). Client MUST issue exactly 1 RPC and surface `DEADLINE_EXCEEDED`. |
| `LookupDeferredTransientRecoveryAndExhaustion` | §2.7, §6.1, §12.1 | Part 1: Round 1 defers `k2`, round 2 returns `UNAVAILABLE` once then succeeds. Part 2: `max_deferred_rounds=2`, server keeps returning `deferred=[k2]`; client MUST fail with `ERROR_KIND_CLIENT_EXHAUSTED` (never `ERROR_KIND_SERVICE`). |
| `RetryNewTransactionTransientRetriedByTxRunnerOnly` | §2.7, §3.4, §8.1 | `RunInTransaction(begin_later=true, max_attempts=2)` where `Lookup(new_transaction)` returns `UNAVAILABLE`. Per-RPC transport MUST NOT retry `new_transaction`; the transaction runner MUST catch it and start attempt 2 (`callback_attempts == 2`). |
| `RetryNoBudgetMultiplicationOnPostBeginTxRead` | §2.7, §12.1 | Client configured with `max_rpc_attempts=2`, `RunInTransaction(max_attempts=3)`. After transaction begins, `Lookup(transaction=tx1)` fails twice with `UNAVAILABLE` (exhausting per-RPC budget). Transaction runner MUST NOT re-run the callback (`callback_attempts == 1`). |

### 6.8 `transactions` (13 Scenarios)

| Scenario | Spec Ref | Wire Expectations & Client Assertions |
| :--- | :--- | :--- |
| `TxLazyBeginOnFirstReadAndCommit` | §8.1, §8.2 | `begin_later=true`: first read sends `new_transaction`, subsequent `Lookup`/`RunQuery`/`RunAggregationQuery` send `transaction=tx_id`, final `Commit` sends buffered mutations with `tx_id`. |
| `TxBeginLaterParallelReadsSerialized` | §8.2, §12.1 | `begin_later=true` with `TxParallelReadsStep([k1, k2])`: first read sends `new_transaction` (server sleeps 60ms before returning `tx_id`); second concurrent read MUST wait and send `transaction=tx_id`, never a second `new_transaction`. |
| `TxPendingKeyResolution` | §8.3 | Transactional `Insert` with incomplete key returns `PendingKey` token; after `Commit`, `resolved_pending_keys` contains the allocated `AbsoluteKey`. |
| `TxPendingMutationTokensForAllWritesAndStaleAttempt` | §2.8, §8.3 | Buffers `Insert`, `Upsert`, `Update`, and `Delete` in a transaction, verifies `resolved_mutation_results` returns `MutationResultSpec` for all 4 writes, and verifies a token captured on aborted attempt 1 fails (`stale_token_error`) against attempt 2's `CommitResult`. |
| `TxWriteOnlyAndZeroRPCEarlyAbort` | §8.2 | Part 1: write-only lazy tx succeeds via either `BeginTransaction`+`Commit` or `single_use_transaction` `Commit`. Part 2: `begin_later=true` + callback fails before any read sends zero RPCs. |
| `TxCallbackErrorTriggersRollback` | §8.1 | After lazy read acquires `tx_id`, callback fails with application error; client sends `Rollback(tx_id)` and returns `ERROR_KIND_CALLBACK` with `callback_attempts == 1`. |
| `TxCallbackRetryableErrorVsAppError` | §8.1 | Callback returns a retryable Datastore error (`ABORTED`); transaction runner retries (`callback_attempts == 2`) with `previous_transaction` and succeeds. |
| `TxAbortedCommitRetriesWithPreviousTransaction` | §8.1, §12.1 | Part 1: `Commit` returns `ABORTED`; attempt 2 passes `ReadWrite.previous_transaction = tx1` and succeeds (`callback_attempts == 2`). Part 2: exhausting `max_attempts=2` returns terminal `ABORTED`. |
| `TxAbortedOnSecondQueryBatchResetsAndRetries` | §8.1, §12.1 | Inside a transaction, `RunQuery` batch 2 returns `ABORTED`; runner clears buffered mutations, retries callback from start with `previous_transaction`, and commits cleanly. |
| `TxReadOnlyWithReadTime` | §8.1 | `read_only=true` with `read_time` sends `TransactionOptions.ReadOnly{read_time}`. |
| `TxReadOnlyRejectsWrite` | §8.1 | Attempting a mutation inside a `read_only=true` transaction MUST fail immediately with `ERROR_KIND_CLIENT_STATE` (or compile-time rejection mapped by harness) and never commit writes. |
| `TxReadOnlyLazyZeroReadsNoRpc` | §8.1, §8.2 | `read_only=true, begin_later=true` with zero reads and zero writes executes zero RPCs. |
| `TxReadOnlyLazySingleReadCommit` | §8.1, §8.2 | `read_only=true, begin_later=true` with one read sends `Lookup(new_transaction.read_only)` and zero `BeginTransaction` RPCs. |

### 6.9 Traceability to Cloud Datastore Client Library Specification v1.7

| Spec v1.7 Section | Topic | Covered By |
| :--- | :--- | :--- |
| §2.5, §5.2, §7.7, §9.1 | Validation pass-through & lenient decoding | `HeaderRequestTagsPassThrough`, `ValueDirectlyNestedArrayPassThrough`, `ValueOutOfRangeGeoPointPassThrough`, `ValueUnknownWireTypePreservedOrExplicitError`, `MutationNonFiniteIncrementAndServiceLimitsPassThrough`, `QueryMultiKindListPassThrough`, `QueryNegativeOffsetPassThrough` |
| §2.6, §4.1, §4.3 | Key kinds, partition resolution, equality | `HeaderKeyClientIndependenceAndEquality`, `keys` (12 scenarios) |
| §2.7, §3.4 | Three-layer retry separation & HTTP `POST` overrides | `retries` (6 scenarios), `QueryMultiBatchTransientRecovery` |
| §2.8 | Named results, buffered write tokens, terminal iterators | `LookupFullFidelityReadTimeAndMissingVersion`, `MutationWriteResultAndCommitMetadata`, `QueryResultEntityMetadataAndMoreResults`, `QueryUnknownOrUnspecifiedMoreResultsError`, `QueryTerminalErrorStickyNext`, `TxPendingMutationTokensForAllWritesAndStaleAttempt` |
| §3.1, §3.2 | Partition binding, namespaces, routing & telemetry headers | `headers` (6 scenarios) |
| §4.2, §4.5 | Incomplete keys, ancestor rules, `AllocateIds` / `ReserveIds` | `keys` (`KeyAllocateIds`..`KeyRejectIncompleteAncestor`) |
| §5.1, §5.2, §5.3 | Dynamic values, vectors, array indexing, `meaning` rules | `values` (8 scenarios), `QueryProjectionKeylessEntity`, `QueryProjectionMeaning18RoundTripStripsMeaning` |
| §6.1, §6.2, §6.3 | Point reads, `deferred` loops, `ReadOptions`, `PropertyMask` | `lookup` (10 scenarios) |
| §7.1–§7.6 | Mutations, `WriteResult`, preconditions, transforms, batch preservation | `mutations` (13 scenarios) |
| §8.1–§8.3 | `RunInTransaction`, lazy start, concurrency serialization, `PendingKey` | `transactions` (13 scenarios) |
| §9.1–§9.3 | Structured & GQL queries, pagination, mid-batch cursors | `queries` (§6.6 items 1–17, 24–25) |
| §10.1–§10.2 | Aggregations (`COUNT`, `SUM`, `AVG`, `up_to`, multi-row) | `queries` (§6.6 items 18–20) |
| §11.1–§11.2 | `ExplainOptions` & `ExplainMetrics` iterator contract | `queries` (§6.6 items 21–23) |
| §12.1 | Required local fake-server tests (items 1–7, 9–12) | All categories above (item 8 public-API mocking is language-native unit tested) |
| §14 | Out-of-scope legacy features | Explicitly excluded (§1.2) |

---

## 7. Language Harness Authoring Requirements

1. **Thinness Invariant:** A language harness MUST act solely as a mechanical translator between `DatastoreHarness` messages and the public API of the Datastore client library under test. A harness MUST NOT implement key deduplication, `deferred` retry loops, `meaning = 18` stripping, array `exclude_from_indexes` propagation, pagination state tracking, lazy transaction locking, or RPC retries inside harness code.
2. **Unsupported Features & Transports:** If the client library lacks an optional feature or transport (for example, `TRANSPORT_HTTP_JSON` on a gRPC-only SDK), the harness MUST return `ERROR_KIND_FEATURE_NOT_IMPLEMENTED` rather than faking support or substituting another transport.
3. **Error Mapping:**
   - Service/transport errors MUST populate `ERROR_KIND_SERVICE` with `rpc_code` and/or `http_status`, plus `error_info` when `google.rpc.ErrorInfo` details are present.
   - Local pre-RPC request/key validation errors MUST map to `ERROR_KIND_CLIENT_VALIDATION`.
   - Invalid lifecycle/iterator/token/read-only-write errors MUST map to `ERROR_KIND_CLIENT_STATE`.
   - Application callback failures MUST map to `ERROR_KIND_CALLBACK`.
   - Outer-loop exhaustion errors (such as exceeding `max_deferred_rounds`) MUST map to `ERROR_KIND_CLIENT_EXHAUSTED` and MUST NOT be mapped to `ERROR_KIND_SERVICE`.
   - Explicit unknown-value decoding failures MUST map to `ERROR_KIND_CLIENT_DECODING`.
4. **Client Isolation:** Each `CreateClient` call MUST instantiate a fresh client configured with insecure credentials / anonymous auth targeting `endpoint` and the requested `Transport`, isolated from other active `client_id` handles. `CloseClient` MUST release all client resources.
5. **Single-Key-Type Libraries:** Libraries using the single-key-type alternative in Spec §4.1 MUST extract `partition_id` from response result objects when populating `KeySpec.partition_id` in harness responses, and MUST return `ERROR_KIND_FEATURE_NOT_IMPLEMENTED` on cross-project/database `KEY_KIND_ABSOLUTE` inputs if they cannot construct foreign-project/database keys.

---

## 8. Self-Testing & Acceptance Criteria

The Go implementation in `conformance/datastore` and `cmd/datastore-conformance` MUST satisfy all checks below before merging:

1. **Synthetic Reference Harness Test (`TestReferenceConformanceAllScenarios`):**
   - Runs `RunSuite` against an in-package synthetic reference harness across both `TRANSPORT_GRPC` and `TRANSPORT_HTTP_JSON` with `Strict: true`.
   - MUST report `Failed == 0`, `Skipped == 0`, and `Passed == 2 * len(AllScenarios())`.
2. **Live Go Client Harness Tests (`conformance/datastore/goharness`):**
   - `TestGoDatastoreHarnessConformance` runs `RunSuite` against `goharness` skipping an explicit `knownGoDivergences` list and MUST report `Failed == 0`.
   - `TestGoKnownDivergencesDetected` runs `RunSuite` targeting only `knownGoDivergences` without skipping and MUST verify every entry fails (`Passed == 0`, `Skipped == 0`, `Failed == len(knownGoDivergences)`).
   - Because `cloud.google.com/go/datastore` is gRPC-only, the simulated server's HTTP/JSON path is initially validated only by the synthetic reference harness (and unit tests) until a real REST client library runs against it.
3. **Repository Presubmit Checks:**
   - `go build ./...` succeeds with zero warnings or errors.
   - `go test ./...` passes cleanly.
   - `gofmt`, `go vet`, `staticcheck`, and proto regeneration checks pass in CI.
