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

package datastore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os/exec"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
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

func (b *syncBuffer) Drain() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.buf.String()
	b.buf.Reset()
	return s
}

func buildHarnessArgs(args []string, port int) []string {
	finalArgs := make([]string, len(args))
	replacedPort := false
	portStr := fmt.Sprintf("%d", port)
	for i, a := range args {
		if strings.Contains(a, "{port}") {
			finalArgs[i] = strings.ReplaceAll(a, "{port}", portStr)
			replacedPort = true
		} else {
			finalArgs[i] = a
		}
	}
	if !replacedPort {
		finalArgs = append(finalArgs, "--port", portStr)
	}
	return finalArgs
}

func launchHarnessCmd(ctx context.Context, command string, args []string) (string, func(), func() string, error) {
	if command == "" {
		return "", nil, nil, errors.New("empty harness command")
	}
	port, err := pickFreePort()
	if err != nil {
		return "", nil, nil, fmt.Errorf("allocate harness port: %w", err)
	}

	cmd := exec.Command(command, buildHarnessArgs(args, port)...)
	configureHarnessProcess(cmd)

	var stderrBuf syncBuffer
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return "", nil, nil, fmt.Errorf("harness stdout pipe: %w", err)
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return "", nil, nil, fmt.Errorf("harness stderr pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return "", nil, nil, fmt.Errorf("start harness command %q: %w", command, err)
	}

	go func() { _, _ = io.Copy(io.Discard, stdoutPipe) }()
	go func() { _, _ = io.Copy(&stderrBuf, stderrPipe) }()

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	stop := func() {
		if cmd.Process != nil {
			interruptHarnessProcess(cmd)
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				killHarnessProcess(cmd)
				select {
				case <-done:
				case <-time.After(1 * time.Second):
				}
			}
		}
	}

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	if err := waitForGRPCReady(ctx, addr, 15*time.Second); err != nil {
		stop()
		return "", nil, nil, fmt.Errorf("harness command did not become ready at %s: %w (stderr: %s)", addr, err, stderrBuf.String())
	}
	return addr, stop, stderrBuf.Drain, nil
}

func waitForGRPCReady(ctx context.Context, addr string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	conn.Connect()

	for time.Now().Before(deadline) {
		if conn.GetState() == connectivity.Ready {
			return nil
		}
		waitCtx, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
		changed := conn.WaitForStateChange(waitCtx, conn.GetState())
		cancel()
		if conn.GetState() == connectivity.Ready {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !changed {
			conn.Connect()
		}
	}
	return fmt.Errorf("timed out after %s waiting for gRPC server readiness", timeout)
}

func pickFreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port, nil
}
