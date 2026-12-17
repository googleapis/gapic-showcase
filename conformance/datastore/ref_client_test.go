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
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	pb "cloud.google.com/go/datastore/apiv1/datastorepb"
	"github.com/googleapis/gapic-showcase/conformance/datastore/v1/harnesspb"
	genproto "github.com/googleapis/gapic-showcase/server/genproto"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type refKindError struct {
	kind       harnesspb.ErrorKind
	rpcCode    *harnesspb.RpcCode
	httpStatus *int32
	errorInfo  *harnesspb.ErrorInfoSpec
	msg        string
}

func (e *refKindError) Error() string { return e.msg }

func toRefClientError(err error) *harnesspb.ClientError {
	if err == nil {
		return nil
	}
	var rk *refKindError
	if errors.As(err, &rk) {
		return &harnesspb.ClientError{
			Kind:       rk.kind,
			RpcCode:    rk.rpcCode,
			HttpStatus: rk.httpStatus,
			ErrorInfo:  rk.errorInfo,
			Message:    rk.msg,
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_TIMEOUT, Message: err.Error()}
	}
	if st, ok := status.FromError(err); ok {
		return &harnesspb.ClientError{
			Kind:      harnesspb.ErrorKind_ERROR_KIND_SERVICE,
			RpcCode:   RpcCodePtr(GRPCCodeToRpcCode(st.Code())),
			ErrorInfo: ExtractErrorInfo(err),
			Message:   st.Message(),
		}
	}
	return &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION, Message: err.Error()}
}

type refClient struct {
	id          string
	projectID   string
	databaseID  string
	namespaceID string
	endpoint    string
	transport   harnesspb.Transport
	policy      *harnesspb.ClientPolicySpec

	grpcConn   *grpc.ClientConn
	grpcClient pb.DatastoreClient
	httpClient *http.Client
}

type referenceHarnessServer struct {
	harnesspb.UnimplementedDatastoreHarnessServer

	mu      sync.Mutex
	clients map[string]*refClient
	nextID  atomic.Uint64
}

func newReferenceHarnessServer() *referenceHarnessServer {
	return &referenceHarnessServer{clients: make(map[string]*refClient)}
}

func (s *referenceHarnessServer) Close() {
	s.mu.Lock()
	list := make([]*refClient, 0, len(s.clients))
	for _, c := range s.clients {
		list = append(list, c)
	}
	s.clients = make(map[string]*refClient)
	s.mu.Unlock()
	for _, c := range list {
		if c.grpcConn != nil {
			_ = c.grpcConn.Close()
		}
	}
}

func (s *referenceHarnessServer) getClient(id string) (*refClient, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.clients[id]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "unknown client %q", id)
	}
	return c, nil
}

func (s *referenceHarnessServer) CreateClient(ctx context.Context, req *harnesspb.CreateClientRequest) (*harnesspb.CreateClientResponse, error) {
	tr := req.Transport
	if tr == harnesspb.Transport_TRANSPORT_UNSPECIFIED {
		tr = harnesspb.Transport_TRANSPORT_GRPC
	}
	c := &refClient{
		id:          strconv.FormatUint(s.nextID.Add(1), 10),
		projectID:   req.ProjectId,
		databaseID:  req.DatabaseId,
		namespaceID: req.NamespaceId,
		endpoint:    req.Endpoint,
		transport:   tr,
		policy:      req.Policy,
	}
	switch tr {
	case harnesspb.Transport_TRANSPORT_GRPC:
		conn, err := grpc.NewClient(req.Endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			return &harnesspb.CreateClientResponse{Error: toRefClientError(err)}, nil
		}
		c.grpcConn = conn
		c.grpcClient = pb.NewDatastoreClient(conn)
	case harnesspb.Transport_TRANSPORT_HTTP_JSON:
		c.httpClient = &http.Client{}
	default:
		return &harnesspb.CreateClientResponse{
			Error: &harnesspb.ClientError{Kind: harnesspb.ErrorKind_ERROR_KIND_FEATURE_NOT_IMPLEMENTED, Message: fmt.Sprintf("unsupported transport %v", tr)},
		}, nil
	}
	s.mu.Lock()
	s.clients[c.id] = c
	s.mu.Unlock()
	return &harnesspb.CreateClientResponse{ClientId: c.id}, nil
}

func (s *referenceHarnessServer) CloseClient(ctx context.Context, req *harnesspb.CloseClientRequest) (*harnesspb.CloseClientResponse, error) {
	s.mu.Lock()
	c, ok := s.clients[req.ClientId]
	if ok {
		delete(s.clients, req.ClientId)
	}
	s.mu.Unlock()
	if ok && c.grpcConn != nil {
		_ = c.grpcConn.Close()
	}
	return &harnesspb.CloseClientResponse{}, nil
}

func refEffectivePolicy(override, base *harnesspb.ClientPolicySpec) (maxAttempts, maxDeferred int, backoff time.Duration) {
	maxAttempts, maxDeferred, backoff = 3, 10, 2*time.Millisecond
	apply := func(p *harnesspb.ClientPolicySpec) {
		if p == nil {
			return
		}
		if p.MaxRpcAttempts != nil && p.GetMaxRpcAttempts() > 0 {
			maxAttempts = int(p.GetMaxRpcAttempts())
		}
		if p.MaxDeferredRounds != nil && p.GetMaxDeferredRounds() > 0 {
			maxDeferred = int(p.GetMaxDeferredRounds())
		}
		if p.InitialBackoff != nil && p.InitialBackoff.AsDuration() > 0 {
			backoff = p.InitialBackoff.AsDuration()
		}
	}
	apply(base)
	apply(override)
	return maxAttempts, maxDeferred, backoff
}

func refHeaderPairs(c *refClient) map[string]string {
	reqParams := "project_id=" + url.QueryEscape(c.projectID)
	resPrefix := "projects/" + c.projectID
	if c.databaseID != "" {
		reqParams += "&database_id=" + url.QueryEscape(c.databaseID)
		resPrefix += "/databases/" + c.databaseID
	}
	apiClient := "gccl/1.0.0 grpc/1.85.0"
	if c.transport == harnesspb.Transport_TRANSPORT_HTTP_JSON {
		apiClient = "gccl/1.0.0 rest/1.0.0"
	}
	return map[string]string{
		"x-goog-request-params":        reqParams,
		"google-cloud-resource-prefix": resPrefix,
		"x-goog-api-client":            apiClient,
	}
}

func (c *refClient) partition(reqNS string) *pb.PartitionId {
	ns := reqNS
	if ns == "" {
		ns = c.namespaceID
	}
	return &pb.PartitionId{ProjectId: c.projectID, DatabaseId: c.databaseID, NamespaceId: ns}
}

func refResolveKey(c *refClient, k *harnesspb.KeySpec, reqNS string) *pb.Key {
	if k == nil {
		return nil
	}
	wire := KeyToPB(k)
	if k.Kind == harnesspb.KeyKind_KEY_KIND_ABSOLUTE {
		return wire
	}
	ns := k.GetPartitionId().GetNamespaceId()
	if ns == "" {
		ns = reqNS
	}
	if ns == "" {
		ns = c.namespaceID
	}
	if k.Kind == harnesspb.KeyKind_KEY_KIND_INCOMPLETE && k.PartitionId != nil && (k.PartitionId.ProjectId != "" || k.PartitionId.DatabaseId != "") {
		return wire
	}
	wire.PartitionId = &pb.PartitionId{ProjectId: c.projectID, DatabaseId: c.databaseID, NamespaceId: ns}
	return wire
}

func refResolveEntity(c *refClient, e *harnesspb.EntitySpec, reqNS string) *pb.Entity {
	if e == nil {
		return nil
	}
	out := EntityToPB(e)
	out.Key = refResolveKey(c, e.Key, reqNS)
	return out
}

func refValidateKeyAncestors(k *harnesspb.KeySpec) error {
	if k == nil || len(k.Path) == 0 {
		return errors.New("key path must not be empty")
	}
	for i := 0; i < len(k.Path)-1; i++ {
		if k.Path[i].IdType == nil {
			return fmt.Errorf("key ancestor path[%d] (%q) must be complete", i, k.Path[i].Kind)
		}
	}
	return nil
}

func refValidateCompleteKey(k *harnesspb.KeySpec) error {
	if err := refValidateKeyAncestors(k); err != nil {
		return err
	}
	last := k.Path[len(k.Path)-1]
	if last.IdType == nil {
		return fmt.Errorf("key path[%d] (%q) is incomplete", len(k.Path)-1, last.Kind)
	}
	return nil
}

func refOutputKey(c *refClient, wk *pb.Key) *harnesspb.KeySpec {
	if wk == nil {
		return nil
	}
	ks := KeyFromPB(wk)
	p := wk.GetPartitionId()
	proj, db, ns := p.GetProjectId(), p.GetDatabaseId(), p.GetNamespaceId()
	if !isIncompleteWireKey(wk) {
		ks.Kind = harnesspb.KeyKind_KEY_KIND_ABSOLUTE
		if proj == "" {
			proj = c.projectID
		}
		if db == "" {
			db = c.databaseID
		}
	}
	if proj != "" || db != "" || ns != "" {
		ks.PartitionId = &harnesspb.PartitionSpec{ProjectId: proj, DatabaseId: db, NamespaceId: ns}
	}
	return ks
}

func refOutputValue(c *refClient, v *pb.Value) *harnesspb.ValueSpec {
	out := ValueFromPB(v)
	if out == nil {
		return nil
	}
	switch vt := out.ValueType.(type) {
	case *harnesspb.ValueSpec_KeyValue:
		vt.KeyValue = refOutputKey(c, v.GetKeyValue())
	case *harnesspb.ValueSpec_EntityValue:
		vt.EntityValue = refOutputEntity(c, v.GetEntityValue())
	case *harnesspb.ValueSpec_ArrayValue:
		if arr := v.GetArrayValue(); arr != nil {
			for i, elem := range arr.Values {
				if i < len(vt.ArrayValue.Values) {
					vt.ArrayValue.Values[i] = refOutputValue(c, elem)
				}
			}
		}
	}
	return out
}

func refOutputEntity(c *refClient, e *pb.Entity) *harnesspb.EntitySpec {
	if e == nil {
		return nil
	}
	out := &harnesspb.EntitySpec{
		Key:        refOutputKey(c, e.Key),
		Properties: make(map[string]*harnesspb.ValueSpec, len(e.Properties)),
	}
	for k, v := range e.Properties {
		out.Properties[k] = refOutputValue(c, v)
	}
	return out
}

func refCanonicalKey(c *refClient, k *pb.Key) string {
	if k == nil {
		return ""
	}
	p := k.GetPartitionId()
	proj, db, ns := p.GetProjectId(), p.GetDatabaseId(), p.GetNamespaceId()
	if proj == "" {
		proj = c.projectID
	}
	if db == "" {
		db = c.databaseID
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s/%s/%s:", proj, db, ns)
	for _, el := range k.Path {
		switch id := el.IdType.(type) {
		case *pb.Key_PathElement_Id:
			fmt.Fprintf(&b, "/%s#%d", el.Kind, id.Id)
		case *pb.Key_PathElement_Name:
			fmt.Fprintf(&b, "/%s$%s", el.Kind, id.Name)
		default:
			fmt.Fprintf(&b, "/%s?", el.Kind)
		}
	}
	return b.String()
}

func (c *refClient) callRPC(ctx context.Context, verb string, req, resp proto.Message) error {
	hdrs := refHeaderPairs(c)
	if c.transport == harnesspb.Transport_TRANSPORT_HTTP_JSON {
		return c.callREST(ctx, verb, hdrs, req, resp)
	}
	md := metadata.New(hdrs)
	outCtx := metadata.NewOutgoingContext(ctx, md)
	method := "/google.datastore.v1.Datastore/" + strings.ToUpper(verb[:1]) + verb[1:]
	return c.grpcConn.Invoke(outCtx, method, req, resp)
}

func (c *refClient) callREST(ctx context.Context, verb string, hdrs map[string]string, req, resp proto.Message) error {
	body, err := (protojson.MarshalOptions{UseProtoNames: false}).Marshal(req)
	if err != nil {
		return &refKindError{kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION, msg: err.Error()}
	}
	u := fmt.Sprintf("http://%s/v1/projects/%s:%s", c.endpoint, url.PathEscape(c.projectID), verb)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return &refKindError{kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_VALIDATION, msg: err.Error()}
	}
	httpReq.Header.Set("Content-Type", "application/json")
	for k, v := range hdrs {
		httpReq.Header.Set(k, v)
	}
	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return &refKindError{kind: harnesspb.ErrorKind_ERROR_KIND_SERVICE, msg: err.Error()}
	}
	defer func() { _ = httpResp.Body.Close() }()
	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return &refKindError{kind: harnesspb.ErrorKind_ERROR_KIND_SERVICE, msg: err.Error()}
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return parseRESTServiceError(httpResp.StatusCode, respBody)
	}
	if len(bytes.TrimSpace(respBody)) > 0 {
		if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(respBody, resp); err != nil {
			return &refKindError{kind: harnesspb.ErrorKind_ERROR_KIND_CLIENT_DECODING, msg: err.Error()}
		}
	}
	return nil
}

func parseRESTServiceError(httpCode int, body []byte) error {
	var restErr genproto.RestError
	_ = (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(body, &restErr)
	var rpcCode harnesspb.RpcCode
	if stCode := restErr.GetError().GetStatus(); stCode != 0 {
		rpcCode = harnesspb.RpcCode(stCode)
	} else {
		rpcCode = restStatusToRpcCode("", httpCode)
	}
	hs := int32(httpCode)
	rk := &refKindError{
		kind:       harnesspb.ErrorKind_ERROR_KIND_SERVICE,
		rpcCode:    RpcCodePtr(rpcCode),
		httpStatus: &hs,
		msg:        restErr.GetError().GetMessage(),
	}
	if rk.msg == "" {
		rk.msg = string(body)
	}
	for _, anyDet := range restErr.GetError().GetDetails() {
		var ei errdetails.ErrorInfo
		if anyDet.UnmarshalTo(&ei) == nil {
			rk.errorInfo = &harnesspb.ErrorInfoSpec{Reason: ei.Reason, Domain: ei.Domain, Metadata: ei.Metadata}
			break
		}
	}
	return rk
}

func restStatusToRpcCode(_ string, httpCode int) harnesspb.RpcCode {
	switch httpCode {
	case http.StatusBadRequest:
		return harnesspb.RpcCode_RPC_CODE_INVALID_ARGUMENT
	case http.StatusNotFound:
		return harnesspb.RpcCode_RPC_CODE_NOT_FOUND
	case http.StatusConflict:
		return harnesspb.RpcCode_RPC_CODE_ABORTED
	case http.StatusGatewayTimeout:
		return harnesspb.RpcCode_RPC_CODE_DEADLINE_EXCEEDED
	case http.StatusServiceUnavailable:
		return harnesspb.RpcCode_RPC_CODE_UNAVAILABLE
	}
	return harnesspb.RpcCode_RPC_CODE_INTERNAL
}

func isRetryableServiceErr(err error) bool {
	if st, ok := status.FromError(err); ok {
		return st.Code() == codes.Unavailable
	}
	var rk *refKindError
	if errors.As(err, &rk) && rk.rpcCode != nil {
		return *rk.rpcCode == harnesspb.RpcCode_RPC_CODE_UNAVAILABLE
	}
	return false
}

func (c *refClient) callIdempotent(ctx context.Context, verb string, policyOverride *harnesspb.ClientPolicySpec, req, resp proto.Message) error {
	maxAttempts, _, backoff := refEffectivePolicy(policyOverride, c.policy)
	for attempt := 0; ; attempt++ {
		err := c.callRPC(ctx, verb, req, resp)
		if err == nil || !isRetryableServiceErr(err) || attempt+1 >= maxAttempts {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
	}
}
