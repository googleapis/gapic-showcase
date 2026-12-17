# GAPIC Showcase

[![GoDoc][godocimg]][godoc]

GAPIC Showcase is an API that demonstrates Generated API Client (GAPIC) features
and common API patterns used by Google. It follows the [Cloud APIs design
guide](https://cloud.google.com/apis/design/). This directory contains the
`gapic-showcase` server binary used to run the Showcase API server locally over
both gRPC and HTTP/JSON.

## Installation

The GAPIC Showcase server can be installed using two different mechanisms:
downloading the compiled binary from our [releases](https://github.com/googleapis/gapic-showcase/releases)
page, or simply by installing from source using Go.


### Binary

Each release includes pre-compiled binaries. Downloading the binaries can
simplify the CI configuration and speed up your CI builds. The following
commands are a good starting point:

```sh
$ export GAPIC_SHOWCASE_VERSION=0.47.1  # use the current version here
$ export OS=linux
$ export ARCH=amd64
$ curl -L https://github.com/googleapis/gapic-showcase/releases/download/v${GAPIC_SHOWCASE_VERSION}/gapic-showcase-${GAPIC_SHOWCASE_VERSION}-${OS}-${ARCH}.tar.gz | sudo tar -zx --directory /usr/local/bin/
$ gapic-showcase --version
```

### Source

To install from source, use the usual Go commands:

```sh
$ export GAPIC_SHOWCASE_VERSION=0.47.1  # use the current version here
$ go install github.com/googleapis/gapic-showcase/cmd/gapic-showcase@v${GAPIC_SHOWCASE_VERSION}
$ PATH=$PATH:`go env GOPATH`/bin
$ gapic-showcase --version
```

## Schema
The schema of GAPIC Showcase API can be found in [schema/google/showcase/v1beta1](../../schema/google/showcase/v1beta1).
Its dependencies can be found in the [googleapis/googleapis](https://github.com/googleapis/googleapis)
submodule.

## Quick Start
This quick start guide will show you how to start the Showcase server and make a request to it.

```sh
$ gapic-showcase --help

> Root command of gapic-showcase
>
> Usage:
>   gapic-showcase [command]
>
> Available Commands:
>   help        Help about any command
>   run         Runs the showcase server
>
> Flags:
>   -h, --help      help for gapic-showcase
>   -v, --verbose   Print verbose output
>       --version   version for gapic-showcase
>
> Use "gapic-showcase [command] --help" for more information about a command.
```

### Step 1. Run the server
Run the showcase server to allow requests to be sent to it. By default, this opens port `:7469` to
send and receive requests.

```sh
$ gapic-showcase run --help

> Runs the showcase server
>
> Usage:
>   gapic-showcase run [flags]
>
> Flags:
>       --ca-cert-output-file string   Path to write the automatically generated CA certificate (PEM) to.
>   -f, --fallback-port string         The port that the fallback-proxy will be served on. (default ":1337")
>   -h, --help                         help for run
>       --mtls-ca-cert string          The Root CA certificate path for custom mutual TLS channel. (Deprecated: use tls-ca-cert)
>       --mtls-cert string             The server certificate path for custom mutual TLS channel. (Deprecated: use tls-cert)
>       --mtls-key string              The server private key path for custom mutual TLS channel. (Deprecated: use tls-key)
>   -p, --port string                  The port that showcase will be served on. (default ":7469")
>       --tls                          Automatically generate self-signed TLS certificates in-memory.
>       --tls-ca-cert string           The Root CA certificate path for custom TLS channel (enables mutual TLS if provided).
>       --tls-cert string              The server certificate path for TLS channel.
>       --tls-groups string            Comma-separated list of allowed TLS key exchange group IANA IDs (hex e.g. 0x11ec or decimal) in preference order.
>       --tls-key string               The server private key path for TLS channel.
>
> Global Flags:
>   -v, --verbose   Print verbose output


$ gapic-showcase run
> 2018/09/19 02:13:09 Showcase listening on port: :7469
```

You can also choose a custom port with `--port`:

```sh
$ gapic-showcase run --port 1234

> 2019/04/01 12:36:35 Showcase listening on port: :1234
```

### Step 2. Make a request
Open a new terminal window and send a REST request with `curl` or use a generated client library:

```sh
$ curl -sS -H "Content-Type: application/json" -H "x-goog-api-client: rest/0.0.0 gapic/0.0.0" -d '{"content":"hello!"}' http://localhost:7469/v1beta1/echo:echo
> {"content":"hello!"}
```
**_Note: You can make requests to this server from your own client, but an insecure channel
must be used unless `--tls` or custom TLS flags are configured, since the server does not implement auth. Client library generators with
Showcase-based integration tests need to provide an insecure channel (or trust the generated CA cert) to the client library
in the tests._**

#### Example for Node.js:

```js
const grpc = require('@grpc/grpc-js');
const showcase = require('showcase');
const client = new showcase.EchoClient({ grpc, sslCreds: grpc.credentials.createInsecure() });
```

#### Example for Go:

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/googleapis/gapic-showcase/client"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial("localhost:7469", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	opt := option.WithGRPCConn(conn)
	ctx := context.Background()
	_, err = client.NewEchoClient(ctx, opt)
	if err != nil {
		log.Fatal(err)
	}
}
```


#### Example for Java (gRPC):

```java
EchoSettings echoSettings = EchoSettings.newBuilder()
    .setCredentialsProvider(NoCredentialsProvider.create())
    .setTransportChannelProvider(
        InstantiatingGrpcChannelProvider.newBuilder()
            .setChannelConfigurator(
                new ApiFunction<ManagedChannelBuilder, ManagedChannelBuilder>() {
                  @Override
                  public ManagedChannelBuilder apply(ManagedChannelBuilder input) {
                    return input.usePlaintext();
                  }
                })
            .build())
    .build();
EchoClient echoClient = EchoClient.create(echoSettings);
```

#### Example for Java (httpJson):

```java
EchoSettings echoSettings = EchoSettings.newHttpJsonBuilder()
    .setTransportChannelProvider(EchoSettings.defaultHttpJsonTransportProviderBuilder()
        .setHttpTransport(new NetHttpTransport.Builder().doNotValidateCertificate().build())
        .setEndpoint("http://localhost:7469")
        .build())
    .build();
EchoClient echoClient = EchoClient.create(echoSettings);
```

#### Example for Python

```python
from google import showcase_v1beta1
from google.auth import credentials

import grpc

# ...

if do_grpc:
    transport_cls = showcase_v1beta1.EchoClient.get_transport_class("grpc")
    transport = transport_cls(
        credentials=credentials.AnonymousCredentials(),
        channel=grpc.insecure_channel("localhost:7469"),
        host="localhost:7469",
    )
else:
    transport_cls = showcase_v1beta1.EchoClient.get_transport_class("rest")
    transport = transport_cls(
        credentials=credentials.AnonymousCredentials(),
        host="localhost:7469",
        url_scheme="http",
    )

```

## TLS and Post-Quantum Cryptography

To configure and test TLS, Mutual TLS (mTLS), or Post-Quantum Cryptography (PQC) key exchange groups with the Showcase server, see [TLS_GUIDE.md](TLS_GUIDE.md).

## Development Environment
For basic Go prerequisites and repository setup, see the root [README.md](../../README.md). To regenerate Showcase protos and generated code locally, follow these steps:

1. Install `protoc` from the protobuf [release page](https://github.com/protocolbuffers/protobuf/releases)
or your OS package manager. To match the presubmit check without version-drift
diffs, install the pinned `protoc` version specified in
[.github/workflows/ci.yaml](../../.github/workflows/ci.yaml).

1. Initialize the `googleapis` submodule:
    ```sh
    git submodule update --init --recursive
    ```

1. Set up Go protobuf tools (using the pinned versions from [.github/workflows/ci.yaml](../../.github/workflows/ci.yaml)):
    ```sh
    go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2
    go install github.com/googleapis/gapic-generator-go/cmd/protoc-gen-go_gapic@v0.60.0
    ```

1. Export the Go binaries to your environment path:
    ```sh
    PATH=$PATH:`go env GOPATH`/bin
    ```

1. To compile the Showcase binary, as well as associated development utilities in this repository, run the following after you make changes:
    ```sh
    go install ./...
    ```

### Making changes to the protos

If there are any changes to the protobuf files (or to the REST server generator
in `util/`), the generated support code **must be regenerated and committed in
the same pull request**. This can be done by executing the following command
using the pinned tool versions from [.github/workflows/ci.yaml](../../.github/workflows/ci.yaml):

    go install ./util/cmd/protoc-gen-go_rest_server && go run ./util/cmd/compile_protos

If successful, you may see changes in the following directories:

* `server/genproto`
* `server/genrest`
* `client/`

The `regenerate` CI presubmit check runs `compile_protos` on every pull request
and fails if any generated files in those directories are out of date or
uncommitted.

Then, update the binaries:

    go install ./...

## Released Artifacts
GAPIC Showcase releases three main artifacts: the `gapic-showcase` server binary, the gapic-showcase
service protobuf files staged alongside its dependencies, and a protocol buffer
descriptor set compiled from the gapic-showcase service protos.

Check out our [releases](https://github.com/googleapis/gapic-showcase/releases) page to see our released artifacts.

## FAQ

### Is this Showcase API publicly served?

This API is not publicly served.

[godoc]: https://godoc.org/github.com/googleapis/gapic-showcase/server
[godocimg]: https://godoc.org/github.com/googleapis/gapic-showcase/server?status.svg
