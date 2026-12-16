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

package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/googleapis/gapic-showcase/client"
	pb "github.com/googleapis/gapic-showcase/server/genproto"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func probeEchoGRPC(t *testing.T, addr, content string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("failed to create gRPC client for %s: %v", addr, err)
	}
	defer conn.Close()

	c, err := client.NewEchoClient(ctx, option.WithGRPCConn(conn))
	if err != nil {
		t.Fatalf("failed to create echo client: %v", err)
	}
	defer c.Close()

	resp, err := c.Echo(ctx, &pb.EchoRequest{
		Response: &pb.EchoRequest_Content{Content: content},
	})
	if err != nil {
		t.Fatalf("gRPC Echo call failed: %v", err)
	}
	if resp.GetContent() != content {
		t.Errorf("gRPC Echo: got %q, want %q", resp.GetContent(), content)
	}
}

func TestEchoPlaintext(t *testing.T) {
	t.Parallel()
	serverEndpoint := CreateAllEndpoints(RuntimeConfig{
		port:         ":0",
		fallbackPort: ":0",
	})
	go func() {
		if err := serverEndpoint.Serve(); err != nil && !strings.Contains(err.Error(), "closed") {
			t.Logf("server exited with: %v", err)
		}
	}()
	defer serverEndpoint.Shutdown()

	addr := fmt.Sprintf("localhost:%d", serverEndpoint.GetAddr().(*net.TCPAddr).Port)
	probeEchoGRPC(t, addr, "hello!")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	restClient, err := client.NewEchoRESTClient(ctx,
		option.WithHTTPClient(http.DefaultClient),
		option.WithEndpoint("http://"+addr),
	)
	if err != nil {
		t.Fatalf("failed to create echo REST client: %v", err)
	}
	defer restClient.Close()

	resp, err := restClient.Echo(ctx, &pb.EchoRequest{
		Response: &pb.EchoRequest_Content{Content: "hello REST!"},
	})
	if err != nil {
		t.Fatalf("REST Echo call failed: %v", err)
	}
	if resp.GetContent() != "hello REST!" {
		t.Errorf("REST Echo: got %q, want %q", resp.GetContent(), "hello REST!")
	}

	httpResp, err := http.Get("http://" + addr + "/hello")
	if err != nil {
		t.Fatalf("GET /hello failed: %v", err)
	}
	defer httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusOK {
		t.Errorf("GET /hello status = %d, want %d", httpResp.StatusCode, http.StatusOK)
	}
	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		t.Fatalf("failed to read /hello response body: %v", err)
	}
	if !strings.Contains(string(body), "GAPIC Showcase") {
		t.Errorf("GET /hello body = %q, want it to contain %q", string(body), "GAPIC Showcase")
	}
}

func TestEchoProbe(t *testing.T) {
	addr := os.Getenv("SHOWCASE_PROBE_ADDR")
	if addr == "" {
		t.Skip("SHOWCASE_PROBE_ADDR not set")
	}
	probeEchoGRPC(t, addr, "hello!")
}
