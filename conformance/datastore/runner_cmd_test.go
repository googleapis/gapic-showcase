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
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestBuildHarnessArgs(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		port int
		want []string
	}{
		{
			name: "append_port",
			args: []string{"run", "./cmd"},
			port: 8123,
			want: []string{"run", "./cmd", "--port", "8123"},
		},
		{
			name: "replace_port_placeholder",
			args: []string{"--addr=127.0.0.1:{port}", "--flag", "a b"},
			port: 9001,
			want: []string{"--addr=127.0.0.1:9001", "--flag", "a b"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := buildHarnessArgs(test.args, test.port)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPickFreePort(t *testing.T) {
	port, err := pickFreePort()
	if err != nil {
		t.Fatalf("pickFreePort(): %v", err)
	}
	if port <= 0 {
		t.Errorf("pickFreePort() = %d, want > 0", port)
	}
}

func TestLaunchHarnessCmd_EmptyCommand(t *testing.T) {
	if _, _, _, err := launchHarnessCmd(t.Context(), "", nil); err == nil {
		t.Errorf("launchHarnessCmd(empty) = nil, want error")
	}
}

func TestLaunchHarnessCmd_ExitsImmediately(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	if _, _, _, err := launchHarnessCmd(ctx, "false", nil); err == nil {
		t.Errorf("launchHarnessCmd(false) = nil, want readiness error")
	}
}
