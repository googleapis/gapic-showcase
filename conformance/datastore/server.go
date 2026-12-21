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

type simServer struct {
	pb.UnimplementedDatastoreServer
	*expectQueue

	grpcLis    net.Listener
	httpLis    net.Listener
	grpcServer *grpc.Server
	httpServer *http.Server
	wg         sync.WaitGroup
}

func newSimServer() (*simServer, error) {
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

	s := &simServer{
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

	s.wg.Go(func() {
		_ = s.grpcServer.Serve(grpcLis)
	})
	s.wg.Go(func() {
		_ = s.httpServer.Serve(httpLis)
	})
	return s, nil
}

func (s *simServer) grpcAddr() string {
	return s.grpcLis.Addr().String()
}

func (s *simServer) httpAddr() string {
	return s.httpLis.Addr().String()
}

func (s *simServer) addr() string {
	return s.grpcAddr()
}

func (s *simServer) addrFor(tr harnesspb.Transport) string {
	if tr == harnesspb.Transport_TRANSPORT_HTTP_JSON {
		return s.httpAddr()
	}
	return s.grpcAddr()
}

func (s *simServer) close() error {
	s.grpcServer.Stop()
	errHTTP := s.httpServer.Close()
	errGLis := s.grpcLis.Close()
	errHLis := s.httpLis.Close()
	s.wg.Wait()
	return errors.Join(errHTTP, errGLis, errHLis)
}

// Lookup implements pb.DatastoreServer.
func (s *simServer) Lookup(ctx context.Context, req *pb.LookupRequest) (*pb.LookupResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("Lookup", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.LookupResponse), nil
}

// RunQuery implements pb.DatastoreServer.
func (s *simServer) RunQuery(ctx context.Context, req *pb.RunQueryRequest) (*pb.RunQueryResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("RunQuery", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.RunQueryResponse), nil
}

// RunAggregationQuery implements pb.DatastoreServer.
func (s *simServer) RunAggregationQuery(ctx context.Context, req *pb.RunAggregationQueryRequest) (*pb.RunAggregationQueryResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("RunAggregationQuery", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.RunAggregationQueryResponse), nil
}

// BeginTransaction implements pb.DatastoreServer.
func (s *simServer) BeginTransaction(ctx context.Context, req *pb.BeginTransactionRequest) (*pb.BeginTransactionResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("BeginTransaction", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.BeginTransactionResponse), nil
}

// Commit implements pb.DatastoreServer.
func (s *simServer) Commit(ctx context.Context, req *pb.CommitRequest) (*pb.CommitResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("Commit", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.CommitResponse), nil
}

// Rollback implements pb.DatastoreServer.
func (s *simServer) Rollback(ctx context.Context, req *pb.RollbackRequest) (*pb.RollbackResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("Rollback", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.RollbackResponse), nil
}

// AllocateIds implements pb.DatastoreServer.
func (s *simServer) AllocateIds(ctx context.Context, req *pb.AllocateIdsRequest) (*pb.AllocateIdsResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("AllocateIds", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.AllocateIdsResponse), nil
}

// ReserveIds implements pb.DatastoreServer.
func (s *simServer) ReserveIds(ctx context.Context, req *pb.ReserveIdsRequest) (*pb.ReserveIdsResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	resp, err := s.dispatch("ReserveIds", harnesspb.Transport_TRANSPORT_GRPC, md, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.ReserveIdsResponse), nil
}
