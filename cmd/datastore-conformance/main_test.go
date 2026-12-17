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
	"strings"
	"testing"
)

func TestCLIValidation(t *testing.T) {
	var out bytes.Buffer
	if err := runCLI(context.Background(), []string{}, &out); err == nil {
		t.Fatal("expected error when neither --harness-addr nor a positional command is passed")
	}
	if err := runCLI(context.Background(), []string{"--harness-addr", "127.0.0.1:1", "--", "echo"}, &out); err == nil {
		t.Fatal("expected error when both --harness-addr and a positional command are passed")
	}
	if err := runCLI(context.Background(), []string{"--harness-addr", "127.0.0.1:1", "--transports", "invalid"}, &out); err == nil {
		t.Fatal("expected error on invalid --transports")
	}
	if err := runCLI(context.Background(), []string{"--harness-addr", "127.0.0.1:1", "--run", "["}, &out); err == nil {
		t.Fatal("expected error on invalid --run regex")
	}
	if err := runCLI(context.Background(), []string{"--harness-addr", "127.0.0.1:1", "--skip", "["}, &out); err == nil {
		t.Fatal("expected error on invalid --skip regex")
	}

	out.Reset()
	if err := runCLI(context.Background(), []string{"--help"}, &out); err != nil {
		t.Fatalf("--help failed: %v", err)
	}
	for _, token := range []string{"[-- <command> [args...]]", "--harness-addr", "--transports", "--run", "--skip", "--strict", "--timeout", "--verbose", "--json"} {
		if !strings.Contains(out.String(), token) {
			t.Fatalf("--help missing expected token %s:\n%s", token, out.String())
		}
	}
}
