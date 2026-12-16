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

package goharness

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	ds "cloud.google.com/go/datastore"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type clientEntry struct {
	client     *ds.Client
	projectID  string
	databaseID string
	endpoint   string
}

// Server implements harnesspb.DatastoreHarnessServer backed by cloud.google.com/go/datastore.
type Server struct {
	harnesspb.UnimplementedDatastoreHarnessServer

	mu      sync.Mutex
	clients map[string]*clientEntry
	nextID  atomic.Uint64
}

// NewServer constructs a new Go Datastore reference harness server.
func NewServer() *Server {
	return &Server{clients: make(map[string]*clientEntry)}
}

// Close closes all remaining managed Datastore clients.
func (s *Server) Close() {
	s.mu.Lock()
	entries := make([]*clientEntry, 0, len(s.clients))
	for _, e := range s.clients {
		entries = append(entries, e)
	}
	s.clients = make(map[string]*clientEntry)
	s.mu.Unlock()

	for _, e := range entries {
		_ = e.client.Close()
	}
}

func dialDatastoreClient(ctx context.Context, projectID, databaseID, endpoint string) (*ds.Client, error) {
	target := endpoint
	if target != "" && !strings.Contains(target, "://") {
		target = "passthrough:///" + target
	}
	opts := []option.ClientOption{
		option.WithEndpoint(target),
		option.WithoutAuthentication(),
		option.WithGRPCDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())),
	}
	return ds.NewClientWithDatabase(ctx, projectID, databaseID, opts...)
}

func (s *Server) getClient(id string) (*clientEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.clients[id]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "unknown client_id %q", id)
	}
	return e, nil
}

func clientForReadSpec(ctx context.Context, entry *clientEntry, rs *harnesspb.ReadSpec, isPointRead bool) (*ds.Client, func(), error) {
	if rs == nil {
		return entry.client, func() {}, nil
	}
	if isPointRead && rs.ReadConsistency == harnesspb.ReadConsistencySpec_READ_CONSISTENCY_EVENTUAL {
		return nil, nil, fmt.Errorf("%w: cloud.google.com/go/datastore does not support EventualConsistency on point lookups", errFeatureNotImplemented)
	}
	if rs.ReadTime != nil {
		c, err := dialDatastoreClient(ctx, entry.projectID, entry.databaseID, entry.endpoint)
		if err != nil {
			return nil, nil, err
		}
		c = c.WithReadOptions(ds.ReadTime(rs.ReadTime.AsTime()))
		return c, func() { _ = c.Close() }, nil
	}
	return entry.client, func() {}, nil
}

// CreateClient creates a cloud.google.com/go/datastore client pointing at the simulated server.
func (s *Server) CreateClient(ctx context.Context, req *harnesspb.CreateClientRequest) (*harnesspb.CreateClientResponse, error) {
	if req.Transport == harnesspb.Transport_TRANSPORT_HTTP_JSON {
		return &harnesspb.CreateClientResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore only supports gRPC transport"),
		}, nil
	}
	if req.NamespaceId != "" {
		return &harnesspb.CreateClientResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore does not support a client-level default namespace"),
		}, nil
	}
	if req.Policy != nil {
		return &harnesspb.CreateClientResponse{
			Error: featureNotImplemented("cloud.google.com/go/datastore harness does not configure custom ClientPolicySpec"),
		}, nil
	}
	c, err := dialDatastoreClient(ctx, req.ProjectId, req.DatabaseId, req.Endpoint)
	if err != nil {
		return &harnesspb.CreateClientResponse{Error: toClientError(err)}, nil
	}

	id := strconv.FormatUint(s.nextID.Add(1), 10)
	s.mu.Lock()
	s.clients[id] = &clientEntry{
		client:     c,
		projectID:  req.ProjectId,
		databaseID: req.DatabaseId,
		endpoint:   req.Endpoint,
	}
	s.mu.Unlock()
	return &harnesspb.CreateClientResponse{ClientId: id}, nil
}

// CloseClient closes and removes a managed client.
func (s *Server) CloseClient(ctx context.Context, req *harnesspb.CloseClientRequest) (*harnesspb.CloseClientResponse, error) {
	s.mu.Lock()
	e, ok := s.clients[req.ClientId]
	if ok {
		delete(s.clients, req.ClientId)
	}
	s.mu.Unlock()
	if ok {
		_ = e.client.Close()
	}
	return &harnesspb.CloseClientResponse{}, nil
}
