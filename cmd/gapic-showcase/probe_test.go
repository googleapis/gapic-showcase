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
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	root "github.com/googleapis/gapic-showcase"
	"github.com/googleapis/gapic-showcase/client"
	pb "github.com/googleapis/gapic-showcase/server/genproto"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func directHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: &http.Transport{Proxy: nil},
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to allocate free port: %v", err)
	}
	port := lis.Addr().(*net.TCPAddr).Port
	if err := lis.Close(); err != nil {
		t.Fatalf("failed to close temporary listener: %v", err)
	}
	return port
}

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

func probeEchoREST(t *testing.T, httpClient *http.Client, addr, content string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	restClient, err := client.NewEchoRESTClient(ctx,
		option.WithHTTPClient(httpClient),
		option.WithEndpoint("http://"+addr),
	)
	if err != nil {
		t.Fatalf("failed to create echo REST client: %v", err)
	}
	defer restClient.Close()

	resp, err := restClient.Echo(ctx, &pb.EchoRequest{
		Response: &pb.EchoRequest_Content{Content: content},
	})
	if err != nil {
		t.Fatalf("REST Echo call failed: %v", err)
	}
	if resp.GetContent() != content {
		t.Errorf("REST Echo: got %q, want %q", resp.GetContent(), content)
	}
}

func probeHelloHTTP(t *testing.T, httpClient *http.Client, addr string) {
	t.Helper()
	httpResp, err := httpClient.Get("http://" + addr + "/hello")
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

// waitForServerReady polls the Showcase /hello endpoint because the newly
// started server process needs a brief window to bind its listeners before it
// can accept gRPC or HTTP/REST probe requests.
func waitForServerReady(t *testing.T, httpClient *http.Client, url string, done <-chan struct{}, waitErr *error, logs *syncBuffer, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		resp, err := httpClient.Get(url)
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}

		select {
		case <-done:
			t.Fatalf("gapic-showcase exited before becoming ready (%v):\n%s", *waitErr, logs.String())
		default:
		}

		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s to become ready (last err: %v):\n%s", url, err, logs.String())
		}
		time.Sleep(100 * time.Millisecond)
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
	httpClient := directHTTPClient(5 * time.Second)
	probeEchoGRPC(t, addr, "hello!")
	probeEchoREST(t, httpClient, addr, "hello REST!")
	probeHelloHTTP(t, httpClient, addr)
}

func TestBinaryProbe(t *testing.T) {
	bin := os.Getenv("SHOWCASE_PROBE_BINARY")
	var runArgs []string
	var addr string
	if bin != "" {
		runArgs = []string{"run"}
		addr = "localhost:7469"
	} else {
		bin = filepath.Join(t.TempDir(), "gapic-showcase")
		buildCmd := exec.Command("go", "build", "-o", bin, ".")
		if out, err := buildCmd.CombinedOutput(); err != nil {
			t.Fatalf("failed to build gapic-showcase binary: %v\n%s", err, out)
		}
		port := freePort(t)
		fallbackPort := freePort(t)
		runArgs = []string{"run", "--port", fmt.Sprintf(":%d", port), "--fallback-port", fmt.Sprintf(":%d", fallbackPort)}
		addr = fmt.Sprintf("localhost:%d", port)
	}

	versionOut, err := exec.Command(bin, "--version").CombinedOutput()
	if err != nil {
		t.Fatalf("%s --version failed: %v\n%s", bin, err, versionOut)
	}
	wantVersion := strings.TrimSpace(root.Version)
	if got := strings.TrimSpace(string(versionOut)); got != wantVersion {
		t.Errorf("--version = %q, want %q", got, wantVersion)
	}

	logs := &syncBuffer{}
	cmd := exec.Command(bin, runArgs...)
	cmd.Stdout = logs
	cmd.Stderr = logs
	if err := cmd.Start(); err != nil {
		t.Fatalf("failed to start %s %v: %v", bin, runArgs, err)
	}

	done := make(chan struct{})
	var waitErr error
	go func() {
		waitErr = cmd.Wait()
		close(done)
	}()

	t.Cleanup(func() {
		select {
		case <-done:
			return
		default:
		}
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		<-done
	})

	httpClient := directHTTPClient(2 * time.Second)
	waitForServerReady(t, httpClient, "http://"+addr+"/hello", done, &waitErr, logs, 15*time.Second)

	probeHelloHTTP(t, httpClient, addr)
	probeEchoREST(t, httpClient, addr, "hello!")
	probeEchoGRPC(t, addr, "hello!")
}
