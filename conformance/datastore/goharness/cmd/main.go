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

// Command goharness runs a standalone DatastoreHarness gRPC server wrapping cloud.google.com/go/datastore.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/googleapis/gapic-showcase/conformance/datastore/goharness"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc"
)

func main() {
	port := flag.Int("port", 0, "TCP port to listen on (0 allocates an ephemeral port)")
	flag.Parse()

	if err := run(*port); err != nil {
		log.Fatal(err)
	}
}

func run(port int) error {
	lis, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	harness := goharness.NewServer()
	defer harness.Close()

	srv := grpc.NewServer()
	harnesspb.RegisterDatastoreHarnessServer(srv, harness)

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-sigCtx.Done()
		srv.GracefulStop()
	}()

	log.Printf("Datastore Go conformance harness listening on %s", lis.Addr().String())
	if err := srv.Serve(lis); err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}
