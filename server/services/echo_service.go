// Copyright 2018 Google LLC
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

package services

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	lropb "cloud.google.com/go/longrunning/autogen/longrunningpb"
	"github.com/googleapis/gapic-showcase/server"
	pb "github.com/googleapis/gapic-showcase/server/genproto"
	errdetails "google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	anypb "google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
)

// NewEchoServer returns a new EchoServer for the Showcase API.
func NewEchoServer() pb.EchoServer {
	return &echoServerImpl{waiter: server.GetWaiterInstance()}
}

type echoServerImpl struct {
	waiter server.Waiter
}

func (s *echoServerImpl) Echo(ctx context.Context, in *pb.EchoRequest) (*pb.EchoResponse, error) {
	err := status.ErrorProto(in.GetError())
	if err != nil {
		return nil, err
	}
	echoHeaders(ctx)
	echoTrailers(ctx)
	return &pb.EchoResponse{Content: in.GetContent(), Severity: in.GetSeverity(), RequestId: in.GetRequestId(), OtherRequestId: in.GetOtherRequestId()}, nil
}

func (s *echoServerImpl) EchoImplicitRouting(ctx context.Context, in *pb.EchoImplicitRoutingRequest) (*pb.EchoImplicitRoutingResponse, error) {
	echoHeaders(ctx)
	echoTrailers(ctx)
	return &pb.EchoImplicitRoutingResponse{
		Content:           in.GetContent(),
		Parent:            in.GetParent(),
		DestinationParent: in.GetDestinationParent(),
	}, nil
}

func (s *echoServerImpl) EchoRoutingTemplates(ctx context.Context, in *pb.EchoRoutingTemplatesRequest) (*pb.EchoRoutingTemplatesResponse, error) {
	echoHeaders(ctx)
	echoTrailers(ctx)
	return &pb.EchoRoutingTemplatesResponse{
		Content:             in.GetContent(),
		TrailingSlashHeader: in.GetTrailingSlashHeader(),
		ShorthandHeader:     in.GetShorthandHeader(),
		ColonVerbHeader:     in.GetColonVerbHeader(),
		DotLiteralHeader:    in.GetDotLiteralHeader(),
	}, nil
}

func (s *echoServerImpl) EchoErrorDetails(ctx context.Context, in *pb.EchoErrorDetailsRequest) (*pb.EchoErrorDetailsResponse, error) {
	var singleDetailError *pb.EchoErrorDetailsResponse_SingleDetail
	singleDetailText := in.GetSingleDetailText()
	if len(singleDetailText) > 0 {
		singleErrorInfo := &errdetails.ErrorInfo{Reason: singleDetailText}
		singleMarshalledError, err := anypb.New(singleErrorInfo)
		if err != nil {
			return nil, fmt.Errorf("failure with single error detail in EchoErrorDetails: %w", err)
		}
		singleDetailError = &pb.EchoErrorDetailsResponse_SingleDetail{
			Error: &pb.ErrorWithSingleDetail{Details: singleMarshalledError},
		}
	}

	var multipleDetailsError *pb.EchoErrorDetailsResponse_MultipleDetails
	multipleDetailText := in.GetMultiDetailText()
	if len(multipleDetailText) > 0 {
		details := []*anypb.Any{}
		for idx, text := range multipleDetailText {
			errorInfo := &errdetails.ErrorInfo{
				Reason: text,
			}
			marshalledError, err := anypb.New(errorInfo)
			if err != nil {
				return nil, fmt.Errorf("failure in EchoErrorDetails[%d]: %w", idx, err)
			}

			details = append(details, marshalledError)
		}

		multipleDetailsError = &pb.EchoErrorDetailsResponse_MultipleDetails{
			Error: &pb.ErrorWithMultipleDetails{Details: details},
		}
	}

	echoHeaders(ctx)
	echoTrailers(ctx)
	response := &pb.EchoErrorDetailsResponse{
		SingleDetail:    singleDetailError,
		MultipleDetails: multipleDetailsError,
	}
	return response, nil
}

// DetailedError satisfies the interface defined in https://pkg.go.dev/google.golang.org/grpc/status#FromError to convert an error to a status.Status.
type DetailedError struct {
	grpcStatus *status.Status
}

func (de DetailedError) Error() string {
	return fmt.Sprintf("DetailedError.Error(): %d: %s [(%d details)]", de.grpcStatus.Code(), de.grpcStatus.Message(), len(de.grpcStatus.Details()))
}

// GRPCStatus returns the gRPC status associated with the given
// DetailedError as a way of satisfying the interface defined in
// https://pkg.go.dev/google.golang.org/grpc/status#FromError
func (de *DetailedError) GRPCStatus() *status.Status {
	return de.grpcStatus
}

func (s *echoServerImpl) FailEchoWithDetails(ctx context.Context, in *pb.FailEchoWithDetailsRequest) (*pb.FailEchoWithDetailsResponse, error) {

	detailInfo := &errdetails.ErrorInfo{
		Reason: "some ErrorInfo reason",
	}

	detailLocalized := &errdetails.LocalizedMessage{
		Locale:  "fr-CH",
		Message: "This LocalizedMessage should be treated specially",
	}

	poem := in.GetMessage()
	if poem == "" {
		poem = "roses are red"
	}
	detailPoetry := &pb.PoetryError{
		Poem: poem,
	}

	duration, _ := time.ParseDuration("11s")
	detailRetry := &errdetails.RetryInfo{
		RetryDelay: durationpb.New(duration),
	}

	detailDebug := &errdetails.DebugInfo{
		Detail: "a DebugInfo detail",
	}

	detailQuotaFailure := &errdetails.QuotaFailure{
		Violations: []*errdetails.QuotaFailure_Violation{
			{Description: "First QuotaFailure description"},
			{Description: "Second QuotaFailure description"},
		},
	}

	detailPreconditionFailure := &errdetails.PreconditionFailure{
		Violations: []*errdetails.PreconditionFailure_Violation{
			{Description: "First PreconditionFailure description"},
			{Description: "Second PreconditionFailure description"},
		},
	}

	detailBadRequest := &errdetails.BadRequest{
		FieldViolations: []*errdetails.BadRequest_FieldViolation{
			{Description: "First BadRequest description"},
			{Description: "Second BadRequest description"},
		},
	}

	detailRequestInfo := &errdetails.RequestInfo{
		RequestId:   "RequestInfo: showcase-request-id",
		ServingData: "RequestInfo: showcase serving data",
	}

	detailResourceInfo := &errdetails.ResourceInfo{
		ResourceType: "ResourceInfo: showcase resource",
	}

	detailHelp := &errdetails.Help{
		Links: []*errdetails.Help_Link{
			{Description: "Help: first showcase help link"},
			{Description: "Help: second showcase help link"},
		},
	}

	theStatus, err := status.New(codes.Aborted, "This is an error generated by the server").WithDetails(
		detailInfo,
		detailLocalized,
		detailPoetry,
		detailRetry,
		detailDebug,
		detailQuotaFailure,
		detailPreconditionFailure,
		detailBadRequest,
		detailRequestInfo,
		detailResourceInfo,
		detailHelp)
	if err != nil {
		return nil, fmt.Errorf("failure in FailEchoWithDetails: %w", err)
	}

	detailedError := &DetailedError{
		grpcStatus: theStatus,
	}

	return nil, detailedError
}

func (s *echoServerImpl) Expand(in *pb.ExpandRequest, stream pb.Echo_ExpandServer) error {
	for _, word := range strings.Fields(in.GetContent()) {
		err := stream.Send(&pb.EchoResponse{Content: word})
		if err != nil {
			return err
		}
		time.Sleep(in.GetStreamWaitTime().AsDuration())
	}
	echoStreamingHeaders(stream)
	if in.GetError() != nil {
		return status.ErrorProto(in.GetError())
	}
	echoStreamingTrailers(stream)
	return nil
}

func (s *echoServerImpl) Collect(stream pb.Echo_CollectServer) error {
	var resp []string

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			echoStreamingHeaders(stream)
			echoStreamingTrailers(stream)
			return stream.SendAndClose(&pb.EchoResponse{Content: strings.Join(resp, " ")})
		}
		if err != nil {
			return err
		}
		s := status.ErrorProto(req.GetError())
		if s != nil {
			return s
		}
		if req.GetContent() != "" {
			resp = append(resp, req.GetContent())
		}
	}
}

func (s *echoServerImpl) Chat(stream pb.Echo_ChatServer) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			// Echo headers and trailers when the stream ends
			echoStreamingHeaders(stream)
			echoStreamingTrailers(stream)
			return nil
		}
		if err != nil {
			return err
		}

		s := status.ErrorProto(req.GetError())
		if s != nil {
			return s
		}
		stream.Send(&pb.EchoResponse{Content: req.GetContent()})
	}
}

func (s *echoServerImpl) PagedExpandLegacy(ctx context.Context, in *pb.PagedExpandLegacyRequest) (*pb.PagedExpandResponse, error) {
	req := &pb.PagedExpandRequest{
		Content:   in.Content,
		PageSize:  in.MaxResults,
		PageToken: in.PageToken,
	}
	return s.PagedExpand(ctx, req)
}

func (s *echoServerImpl) PagedExpand(ctx context.Context, in *pb.PagedExpandRequest) (*pb.PagedExpandResponse, error) {
	words := strings.Fields(in.GetContent())

	start, end, nextToken, err := processPageTokens(len(words), in.GetPageSize(), in.GetPageToken())
	if err != nil {
		return nil, err
	}

	responses := []*pb.EchoResponse{}
	for _, word := range words[start:end] {
		responses = append(responses, &pb.EchoResponse{Content: word})
	}

	echoHeaders(ctx)
	echoTrailers(ctx)
	return &pb.PagedExpandResponse{
		Responses:     responses,
		NextPageToken: nextToken,
	}, nil
}

func (s *echoServerImpl) PagedExpandLegacyMapped(ctx context.Context, in *pb.PagedExpandRequest) (*pb.PagedExpandLegacyMappedResponse, error) {
	words := strings.Fields(in.GetContent())
	start, end, nextToken, err := processPageTokens(len(words), in.GetPageSize(), in.GetPageToken())
	if err != nil {
		return nil, err
	}

	// Construct a map with the following properties:
	//
	// 1. The map has a one-rune string key corresponding to the first rune of EVERY word in words.
	// 2. The value corresponding to a given rune key is a list of only those words between
	// `start` and `end` whose first rune is that key.
	// 3. Consequently, initial runes that only appear outside the [start,end) range will have
	// empty list entries, even if they are non-empty in subsequent pages.
	alphabetized := make(map[string]*pb.PagedExpandResponseList, 255) //assume most input is ASCII
	for idx, word := range words {
		initialRune, _ := utf8.DecodeRuneInString(word)
		key := string(initialRune) // enforces #1
		prev, ok := alphabetized[key]
		if !ok {
			prev = &pb.PagedExpandResponseList{} // enforces #3
			alphabetized[key] = prev
		}
		if int32(idx) >= start && int32(idx) < end { // enforces #2
			prev.Words = append(prev.Words, word)
		}
	}

	echoHeaders(ctx)
	echoTrailers(ctx)
	return &pb.PagedExpandLegacyMappedResponse{
		Alphabetized:  alphabetized,
		NextPageToken: nextToken,
	}, nil
}

func processPageTokens(numElements int, pageSize int32, pageToken string) (start, end int32, nextToken string, err error) {
	if pageSize < 0 {
		return 0, 0, "", status.Error(codes.InvalidArgument, "the page size provided must not be negative.")
	}

	if pageToken != "" {
		token, err := strconv.Atoi(pageToken)
		token32 := int32(token)
		if err != nil || token32 < 0 || token32 >= int32(numElements) {
			return 0, 0, "", status.Errorf(
				codes.InvalidArgument,
				"invalid page token: %s. Token must be within the range [0, %d)",
				pageToken,
				numElements)
		}
		start = token32
	}

	if pageSize == 0 {
		pageSize = int32(numElements)
	}
	end = min(start+pageSize, int32(numElements))

	if end < int32(numElements) {
		nextToken = strconv.Itoa(int(end))
	}

	return start, end, nextToken, nil
}

func min(x int32, y int32) int32 {
	if x < y {
		return x
	}
	return y
}

func (s *echoServerImpl) Wait(ctx context.Context, in *pb.WaitRequest) (*lropb.Operation, error) {
	echoHeaders(ctx)
	echoTrailers(ctx)
	return s.waiter.Wait(in), nil
}

func (s *echoServerImpl) Block(ctx context.Context, in *pb.BlockRequest) (*pb.BlockResponse, error) {
	d := in.GetResponseDelay().AsDuration()
	time.Sleep(d)
	if in.GetError() != nil {
		return nil, status.ErrorProto(in.GetError())
	}
	echoHeaders(ctx)
	echoTrailers(ctx)
	return in.GetSuccess(), nil
}

// echo any provided headers in the metadata
func echoHeaders(ctx context.Context) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return
	}
	fmt.Printf("Received headers: %v\n", md)

	headersToEcho := []string{"x-goog-request-params", "traceparent", "tracestate"}
	for _, headerName := range headersToEcho {
		values := md.Get(headerName)
		for _, value := range values {
			header := metadata.Pairs(headerName, value)
			grpc.SetHeader(ctx, header)
		}
	}
}

func echoStreamingHeaders(stream grpc.ServerStream) {
	md, ok := metadata.FromIncomingContext(stream.Context())
	if !ok {
		return
	}

	headersToEcho := []string{"x-goog-request-params", "traceparent", "tracestate"}
	for _, headerName := range headersToEcho {
		values := md.Get(headerName)
		for _, value := range values {
			header := metadata.Pairs(headerName, value)
			if stream.SetHeader(header) != nil {
				return
			}
		}
	}
}

// echo any provided trailing metadata
func echoTrailers(ctx context.Context) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return
	}

	for k, v := range md {
		for _, value := range v {
			trailer := metadata.Pairs(k, value)
			grpc.SetTrailer(ctx, trailer)
		}
	}
}

func echoStreamingTrailers(stream grpc.ServerStream) {
	md, ok := metadata.FromIncomingContext(stream.Context())
	if !ok {
		return
	}

	for k, v := range md {
		for _, value := range v {
			trailer := metadata.Pairs(k, value)
			stream.SetTrailer(trailer)
		}
	}
}
