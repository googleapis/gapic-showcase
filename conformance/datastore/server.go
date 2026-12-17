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
	"net"
	"net/http"
	"sync"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// SimServer is a dual-transport (gRPC + HTTP/JSON) simulated google.datastore.v1.Datastore
// backend used by conformance scenarios to validate requests and simulate responses.
type SimServer struct {
	pb.UnimplementedDatastoreServer
	*expectQueue

	grpcLis    net.Listener
	httpLis    net.Listener
	grpcServer *grpc.Server
	httpServer *http.Server
	wg         sync.WaitGroup
}

// NewSimServer creates and starts a simulated Datastore server listening on dedicated
// localhost gRPC and HTTP/JSON (HTTP/1.1 + h2c) ephemeral ports.
func NewSimServer() (*SimServer, error) {
	grpcLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen gRPC: %w", err)
	}
	httpLis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_ = grpcLis.Close()
		return nil, fmt.Errorf("listen HTTP: %w", err)
	}

	var protocols http.Protocols
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)

	s := &SimServer{
		expectQueue: newExpectQueue(),
		grpcLis:     grpcLis,
		httpLis:     httpLis,
		grpcServer:  grpc.NewServer(),
	}
	pb.RegisterDatastoreServer(s.grpcServer, s)
	s.httpServer = &http.Server{
		Handler:   http.HandlerFunc(s.serveHTTP),
		Protocols: &protocols,
	}

	s.wg.Add(2)
	go func() {
		defer s.wg.Done()
		_ = s.grpcServer.Serve(grpcLis)
	}()
	go func() {
		defer s.wg.Done()
		_ = s.httpServer.Serve(httpLis)
	}()

	return s, nil
}

// GRPCAddr returns the gRPC listener address in host:port form.
func (s *SimServer) GRPCAddr() string {
	return s.grpcLis.Addr().String()
}

// HTTPAddr returns the HTTP/JSON listener address in host:port form.
func (s *SimServer) HTTPAddr() string {
	return s.httpLis.Addr().String()
}

// Addr returns the default gRPC listener address in host:port form.
func (s *SimServer) Addr() string {
	return s.GRPCAddr()
}

// AddrFor returns the listener address in host:port form for the requested transport.
func (s *SimServer) AddrFor(tr harnesspb.Transport) string {
	if tr == harnesspb.Transport_TRANSPORT_HTTP_JSON {
		return s.HTTPAddr()
	}
	return s.GRPCAddr()
}

// Close shuts down the simulated server and waits for serving goroutines to exit.
func (s *SimServer) Close() error {
	s.grpcServer.Stop()
	errHTTP := s.httpServer.Close()
	errGLis := s.grpcLis.Close()
	errHLis := s.httpLis.Close()
	s.wg.Wait()
	return errors.Join(errHTTP, errGLis, errHLis)
}

func (s *SimServer) Lookup(ctx context.Context, req *pb.LookupRequest) (*pb.LookupResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("Lookup", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.LookupResponse), nil
}

func (s *SimServer) RunQuery(ctx context.Context, req *pb.RunQueryRequest) (*pb.RunQueryResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("RunQuery", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.RunQueryResponse), nil
}

func (s *SimServer) RunAggregationQuery(ctx context.Context, req *pb.RunAggregationQueryRequest) (*pb.RunAggregationQueryResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("RunAggregationQuery", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.RunAggregationQueryResponse), nil
}

func (s *SimServer) BeginTransaction(ctx context.Context, req *pb.BeginTransactionRequest) (*pb.BeginTransactionResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("BeginTransaction", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.BeginTransactionResponse), nil
}

func (s *SimServer) Commit(ctx context.Context, req *pb.CommitRequest) (*pb.CommitResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("Commit", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.CommitResponse), nil
}

func (s *SimServer) Rollback(ctx context.Context, req *pb.RollbackRequest) (*pb.RollbackResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("Rollback", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.RollbackResponse), nil
}

func (s *SimServer) AllocateIds(ctx context.Context, req *pb.AllocateIdsRequest) (*pb.AllocateIdsResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("AllocateIds", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.AllocateIdsResponse), nil
}

func (s *SimServer) ReserveIds(ctx context.Context, req *pb.ReserveIdsRequest) (*pb.ReserveIdsResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("ReserveIds", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.ReserveIdsResponse), nil
}
