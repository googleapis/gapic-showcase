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
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
)

// Scenario defines one self-contained Datastore conformance test case.
type Scenario struct {
	Name     string
	Category string
	SpecRef  string
	Run      func(ctx context.Context, env *ScenarioEnv) error
}

// ScenarioEnv provides access to the simulated Datastore server and the harness client
// for the duration of a single scenario execution.
type ScenarioEnv struct {
	Harness   harnesspb.DatastoreHarnessClient
	Server    *SimServer
	Transport harnesspb.Transport
}

// NewClient creates a harness-managed Datastore client targeting env.Server with cleanup.
func (e *ScenarioEnv) NewClient(ctx context.Context, projectID, databaseID, namespaceID string) (string, func(), error) {
	return e.NewClientWithPolicy(ctx, projectID, databaseID, namespaceID, nil)
}

// NewClientWithPolicy creates a harness-managed Datastore client with an explicit ClientPolicySpec.
func (e *ScenarioEnv) NewClientWithPolicy(ctx context.Context, projectID, databaseID, namespaceID string, policy *harnesspb.ClientPolicySpec) (string, func(), error) {
	resp, err := e.Harness.CreateClient(ctx, &harnesspb.CreateClientRequest{
		ProjectId:   projectID,
		DatabaseId:  databaseID,
		NamespaceId: namespaceID,
		Endpoint:    e.Server.AddrFor(e.Transport),
		Transport:   e.Transport,
		Policy:      policy,
	})
	if err != nil {
		return "", nil, fmt.Errorf("CreateClient gRPC failed: %w", err)
	}
	if err := CheckNoError(resp.Error, "CreateClient"); err != nil {
		return "", nil, err
	}
	if resp.ClientId == "" {
		return "", nil, errors.New("CreateClient returned empty client_id")
	}
	clientID := resp.ClientId
	return clientID, func() {
		cctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = e.Harness.CloseClient(cctx, &harnesspb.CloseClientRequest{ClientId: clientID})
	}, nil
}

// SuiteConfig configures a conformance suite run.
type SuiteConfig struct {
	HarnessAddr string
	HarnessCmd  string
	HarnessArgs []string
	Transports  []harnesspb.Transport
	RunPattern  string
	SkipPattern string
	Strict      bool
	Verbose     bool
	Timeout     time.Duration
}

func validateSuiteConfig(cfg *SuiteConfig) (runRe, skipRe *regexp.Regexp, err error) {
	if len(cfg.Transports) == 0 {
		cfg.Transports = []harnesspb.Transport{harnesspb.Transport_TRANSPORT_GRPC}
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	if cfg.HarnessCmd == "" && len(cfg.HarnessArgs) > 0 {
		return nil, nil, errors.New("harness arguments require a harness command")
	}
	if (cfg.HarnessAddr == "") == (cfg.HarnessCmd == "") {
		return nil, nil, errors.New("specify exactly one of --harness-addr or a harness command after --")
	}
	for _, item := range []struct {
		name, pat string
		dst       **regexp.Regexp
	}{{"--run", cfg.RunPattern, &runRe}, {"--skip", cfg.SkipPattern, &skipRe}} {
		if item.pat != "" {
			if *item.dst, err = regexp.Compile(item.pat); err != nil {
				return nil, nil, fmt.Errorf("invalid %s regex %q: %w", item.name, item.pat, err)
			}
		}
	}
	return runRe, skipRe, nil
}
