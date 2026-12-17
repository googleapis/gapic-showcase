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
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	"github.com/googleapis/gapic-showcase/util/genrest/resttools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type restRoute struct {
	method string
	newReq func() proto.Message
}

var restRoutes = map[string]restRoute{
	"lookup":              {method: "Lookup", newReq: func() proto.Message { return &pb.LookupRequest{} }},
	"runQuery":            {method: "RunQuery", newReq: func() proto.Message { return &pb.RunQueryRequest{} }},
	"runAggregationQuery": {method: "RunAggregationQuery", newReq: func() proto.Message { return &pb.RunAggregationQueryRequest{} }},
	"beginTransaction":    {method: "BeginTransaction", newReq: func() proto.Message { return &pb.BeginTransactionRequest{} }},
	"commit":              {method: "Commit", newReq: func() proto.Message { return &pb.CommitRequest{} }},
	"rollback":            {method: "Rollback", newReq: func() proto.Message { return &pb.RollbackRequest{} }},
	"allocateIds":         {method: "AllocateIds", newReq: func() proto.Message { return &pb.AllocateIdsRequest{} }},
	"reserveIds":          {method: "ReserveIds", newReq: func() proto.Message { return &pb.ReserveIdsRequest{} }},
}

func (s *SimServer) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeRESTError(w, status.Error(codes.Unimplemented, fmt.Sprintf("unsupported HTTP method %s", r.Method)))
		return
	}
	projectID, verb, err := parseDatastoreRESTPath(r.URL.EscapedPath())
	if err != nil {
		writeRESTError(w, status.Error(codes.InvalidArgument, err.Error()))
		return
	}
	route, ok := restRoutes[verb]
	if !ok {
		writeRESTError(w, status.Error(codes.Unimplemented, fmt.Sprintf("unknown Datastore HTTP verb %q", verb)))
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeRESTError(w, status.Error(codes.InvalidArgument, fmt.Sprintf("read body: %v", err)))
		return
	}
	req := route.newReq()
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := (protojson.UnmarshalOptions{DiscardUnknown: false}).Unmarshal(body, req); err != nil {
			writeRESTError(w, status.Error(codes.InvalidArgument, fmt.Sprintf("unmarshal %s JSON: %v", route.method, err)))
			return
		}
	}
	setProjectIDIfEmpty(req, projectID)

	md := make(metadata.MD, len(r.Header))
	for k, vals := range r.Header {
		lk := strings.ToLower(k)
		md[lk] = append(md[lk], vals...)
	}

	resp, rpcErr := s.dispatch(route.method, harnesspb.Transport_TRANSPORT_HTTP_JSON, md, req)
	if rpcErr != nil {
		writeRESTError(w, rpcErr)
		return
	}
	data, err := (protojson.MarshalOptions{UseProtoNames: false}).Marshal(resp)
	if err != nil {
		writeRESTError(w, status.Error(codes.Internal, fmt.Sprintf("marshal %s response JSON: %v", route.method, err)))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func parseDatastoreRESTPath(escPath string) (projectID, verb string, err error) {
	const prefix = "/v1/projects/"
	if !strings.HasPrefix(escPath, prefix) {
		return "", "", fmt.Errorf("unexpected HTTP path %q", escPath)
	}
	rest := strings.TrimPrefix(escPath, prefix)
	colonIdx, sepLen := strings.LastIndex(rest, ":"), 1
	if colonIdx < 0 {
		colonIdx, sepLen = strings.LastIndex(strings.ToUpper(rest), "%3A"), 3
	}
	if colonIdx < 0 {
		return "", "", fmt.Errorf("missing custom verb in HTTP path %q", escPath)
	}
	projectID, err = url.PathUnescape(rest[:colonIdx])
	if err != nil {
		return "", "", fmt.Errorf("invalid project_id escape %q: %v", rest[:colonIdx], err)
	}
	return projectID, rest[colonIdx+sepLen:], nil
}

func setProjectIDIfEmpty(req proto.Message, projectID string) {
	msg := req.ProtoReflect()
	fd := msg.Descriptor().Fields().ByName("project_id")
	if fd != nil && msg.Get(fd).String() == "" {
		msg.Set(fd, protoreflect.ValueOfString(projectID))
	}
}

func writeRESTError(w http.ResponseWriter, err error) {
	st := status.Convert(err)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	resttools.ErrorResponse(w, resttools.NoCodeHTTP, st.Code(), st.Message(), st.Details()...)
}
