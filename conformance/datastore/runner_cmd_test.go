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
	"context"
	"slices"
	"testing"
	"time"
)

func TestBuildHarnessArgs(t *testing.T) {
	if got, want := buildHarnessArgs([]string{"run", "./cmd"}, 8123), []string{"run", "./cmd", "--port", "8123"}; !slices.Equal(got, want) {
		t.Fatalf("append port mismatch: got %q, want %q", got, want)
	}
	if got, want := buildHarnessArgs([]string{"--addr=127.0.0.1:{port}", "--flag", "a b"}, 9001), []string{"--addr=127.0.0.1:9001", "--flag", "a b"}; !slices.Equal(got, want) {
		t.Fatalf("replace port mismatch: got %q, want %q", got, want)
	}
}

func TestLaunchHarnessCmdValidationAndFailure(t *testing.T) {
	port, err := pickFreePort()
	if err != nil || port <= 0 {
		t.Fatalf("pickFreePort failed: port=%d err=%v", port, err)
	}
	if _, _, _, err := launchHarnessCmd(context.Background(), "", nil); err == nil {
		t.Fatal("expected error for empty harness command")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if _, _, _, err := launchHarnessCmd(ctx, "false", nil); err == nil {
		t.Fatal("expected readiness failure when command exits immediately")
	}
}
