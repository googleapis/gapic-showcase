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

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func TestRunSingleScenarioIsolationAndVerbose(t *testing.T) {
	srv := &stubRunnerHarness{}
	sc := Scenario{
		Name: "S1", Category: "headers", SpecRef: "§3.1",
		Run: func(ctx context.Context, env *ScenarioEnv) error {
			env.Server.Expect(Expectation{Method: "ReserveIds", Resp: &pb.ReserveIdsResponse{}})
			_, cleanup, err := env.NewClient(ctx, "p1", "", "")
			if err != nil {
				return err
			}
			cleanup()
			return nil
		},
	}

	cfg := SuiteConfig{Timeout: 5 * time.Second, Verbose: true}
	o1 := runSingleScenario(t.Context(), cfg, srv, nil, harnesspb.Transport_TRANSPORT_GRPC, sc)
	if o1.Status != "PASS" || len(o1.ObservedRPCs) != 1 || o1.ObservedRPCs[0].Method != "ReserveIds" {
		t.Errorf("first run: got %+v, want PASS with 1 ReserveIds ObservedRPC", o1)
	}
	// Second run gets a fresh SimServer with a distinct endpoint and triggers codes.Unimplemented.
	o2 := runSingleScenario(t.Context(), cfg, srv, nil, harnesspb.Transport_TRANSPORT_GRPC, sc)
	if o2.Status != "SKIP" {
		t.Errorf("second run (non-strict): got status %q (%+v), want SKIP", o2.Status, o2)
	}
	if len(srv.endpoints) != 2 || srv.endpoints[0] == srv.endpoints[1] {
		t.Errorf("endpoints = %v, want 2 distinct per-scenario endpoints", srv.endpoints)
	}

	cfg.Strict = true
	o3 := runSingleScenario(t.Context(), cfg, srv, func() string { return "panic trace" }, harnesspb.Transport_TRANSPORT_GRPC, sc)
	if o3.Status != "FAIL" || o3.HarnessStderr != "panic trace" {
		t.Errorf("third run (strict): got %+v, want FAIL with stderr %q", o3, "panic trace")
	}
}

func TestRunSuiteValidation(t *testing.T) {
	for _, test := range []struct {
		name string
		cfg  SuiteConfig
	}{
		{name: "no_target", cfg: SuiteConfig{}},
		{name: "both_addr_and_cmd", cfg: SuiteConfig{HarnessAddr: "127.0.0.1:1", HarnessCmd: "echo"}},
		{name: "args_without_cmd", cfg: SuiteConfig{HarnessAddr: "127.0.0.1:1", HarnessArgs: []string{"--flag"}}},
		{name: "invalid_run_regex", cfg: SuiteConfig{HarnessAddr: "127.0.0.1:1", RunPattern: "["}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := RunSuite(t.Context(), test.cfg); err == nil {
				t.Errorf("RunSuite(%+v) = nil, want error", test.cfg)
			}
		})
	}
}

type stubRunnerHarness struct {
	harnesspb.DatastoreHarnessClient
	endpoints []string
}

func (s *stubRunnerHarness) CreateClient(ctx context.Context, req *harnesspb.CreateClientRequest, _ ...grpc.CallOption) (*harnesspb.CreateClientResponse, error) {
	s.endpoints = append(s.endpoints, req.Endpoint)
	if len(s.endpoints) > 1 {
		return nil, status.Error(codes.Unimplemented, "rpc not implemented on older harness")
	}
	conn, err := grpc.NewClient(req.Endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()
	_, _ = pb.NewDatastoreClient(conn).ReserveIds(ctx, &pb.ReserveIdsRequest{ProjectId: req.ProjectId})
	return &harnesspb.CreateClientResponse{ClientId: "c1"}, nil
}

func (s *stubRunnerHarness) CloseClient(context.Context, *harnesspb.CloseClientRequest, ...grpc.CallOption) (*harnesspb.CloseClientResponse, error) {
	return &harnesspb.CloseClientResponse{}, nil
}
