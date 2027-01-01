// Copyright 2021 Google LLC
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
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/gapic-showcase/server"
	pb "github.com/googleapis/gapic-showcase/server/genproto"
	"github.com/googleapis/gapic-showcase/server/genrest"
	"github.com/googleapis/gapic-showcase/server/services"
	"github.com/googleapis/gapic-showcase/util/genrest/resttools"
	"google.golang.org/genproto/googleapis/rpc/code"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/testing/protocmp"
)

// TestRESTCalls tests that arbitrary rest calls received by the Showcase REST server are handled
// correctly.
func TestRESTCalls(t *testing.T) {
	server := httptest.NewUnstartedServer(nil)
	backend := createBackends()
	restServer := newEndpointREST(net.Listener(nil), backend)

	server.Config = restServer.server
	server.Start()
	defer server.Close()

	for idx, testCase := range []struct {
		verb       string
		path       string
		body       string
		fullJSON   bool
		want       string
		statusCode int // 0 taken to mean 200 for simplicity
	}{
		{
			verb: "GET",
			path: "/hello",
			want: "GAPIC Showcase: HTTP/REST endpoint using gorilla/mux\n",
		},
		{
			verb: "POST",
			path: "/v1beta1/repeat:body",
			body: `{"info":{"fString":"jonas^ mila"}}`,
			want: `{"request":{"info":{"fString":"jonas^ mila"}}, "bindingUri":"/v1beta1/repeat:body"}`,
		},
		{
			verb: "GET",
			path: "/v1beta1/repeat:query?info.fString=jonas+mila",
			want: `{"request":{"info":{"fString":"jonas mila"}}, "bindingUri":"/v1beta1/repeat:query"}`,
		},
		{
			verb: "GET",
			path: "/v1beta1/repeat:query?info.fBytes=Z3JlZXRpbmdz",
			want: `{"request":{"info":{"fBytes":"Z3JlZXRpbmdz"}}, "bindingUri":"/v1beta1/repeat:query"}`,
		},
		{
			verb:       "GET",
			path:       "/v1beta1/repeat:query?info.fBytes=notbase64",
			statusCode: 400, // invalid base64
		},
		{
			verb: "GET",
			path: "/v1beta1/repeat:query?info.fString=jonas^mila",

			// TODO: Fix so that this returns an error, because `^` is not URL-escaped
			statusCode: 200,
			want:       `{"request":{"info":{"fString":"jonas^mila"}}, "bindingUri":"/v1beta1/repeat:query"}`,
		},
		{
			verb:       "GET",
			path:       "/v1beta1/repeat:query?info.fString=jonas mila",
			statusCode: 400, // unescaped space in query param
		},
		{
			verb:       "GET",
			path:       "/v1beta1/repeat:query?info.p_kingdom=EXTRATERRESTRIAL",
			statusCode: 400, // unknown enum value symbol
		},
		{
			verb:       "GET",
			path:       "/v1beta1/repeat:query?info.p_kingdom=ANIMALIA",
			statusCode: 400, // non-camel-cased field name
		},
		{
			verb:       "GET",
			path:       "/v1beta1/repeat:query?info.PKingdom=ANIMALIA",
			statusCode: 400, // non-lower-camel-cased field name
		},

		{
			// Test sending an enum as a number in the query parameter
			verb: "GET",
			path: "/v1beta1/repeat:query?info.pKingdom=1",
			want: `{
                          "request":{
                            "info":{
                              "pKingdom":"ARCHAEBACTERIA"
                             }
                            },
                          "bindingUri":"/v1beta1/repeat:query"
                          }`,
		},
		{
			// Test sending an enum as a number in the body
			verb: "POST",
			path: "/v1beta1/repeat:body",
			body: `{"info":{"pKingdom": 1}}`,
			want: `{
                          "request":{
                            "info":{
                              "pKingdom":"ARCHAEBACTERIA"
                             }
                            },
                          "bindingUri":"/v1beta1/repeat:body"
                          }`,
		},
		{
			// Test responses:
			//   1. unset optional field absent
			//   2. zero-set optional field present
			//   3. unset non-optional field present
			//   4. enum field is symbolic rather than numeric
			verb:     "POST",
			path:     "/v1beta1/repeat:body",
			body:     `{"info":{"fString":"jonas^ mila", "pDouble": 0}}`,
			fullJSON: true,
			want: `{
                          "request": {
                            "name": "",
                            "info": {
                              "fString": "jonas^ mila",
                              "fInt32": 0,
                              "fSint32": 0,
                              "fSfixed32": 0,
                              "fUint32": 0,
                              "fFixed32": 0,
                              "fInt64": "0",
                              "fSint64": "0",
                              "fSfixed64": "0",
                              "fUint64": "0",
                              "fFixed64": "0",
                              "fDouble": 0,
                              "fFloat": 0,
                              "fBool": false,
                              "fBytes": "",
                              "fKingdom": "LIFE_KINGDOM_UNSPECIFIED",
                              "fChild": null,
                              "pDouble": 0
                            },
                            "serverVerify": false,
                            "fInt32": 0,
                            "fInt64": "0",
                            "fDouble": 0
                          },
                          "bindingUri":"/v1beta1/repeat:body"
                        }
                      `,
		},
	} {

		var jsonOptions *resttools.JSONMarshalOptions
		if testCase.fullJSON {
			jsonOptions = allowFullJSON()
		} else {
			jsonOptions = allowCompactJSON()
		}

		request, err := http.NewRequest(testCase.verb, server.URL+testCase.path, strings.NewReader(testCase.body))
		if err != nil {
			jsonOptions.Restore()
			t.Fatal(err)
		}

		resttools.PopulateRequestHeaders(request)

		response, err := http.DefaultClient.Do(request)
		if err != nil {
			jsonOptions.Restore()
			t.Fatal(err)
		}

		want := testCase.statusCode
		if want == 0 {
			want = 200
		}
		if got := response.StatusCode; got != want {
			t.Errorf("testcase %2d: status code: got %d, want %d", idx, got, want)
			t.Errorf("  request: %v", request)
		} else if want != 200 {
			// we got the expected error
			jsonOptions.Restore()
			continue
		}

		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil {
			jsonOptions.Restore()
			log.Fatal(err)
		}
		if got, want := string(body), testCase.want; noSpace(got) != noSpace(want) {
			t.Errorf("testcase %2d: body: got %q, want %q", idx, noSpace(got), noSpace(want))
			t.Errorf("  request: %v", request)
		}
		jsonOptions.Restore()
	}

}

// allowCompactJSON ensures that resttools JSONMarshaler uses the compact representation until
// explicitly restored; this makes some tests shorter to configure and easier to understand.
func allowCompactJSON() *resttools.JSONMarshalOptions {
	resttools.JSONMarshaler.Replace(&protojson.MarshalOptions{
		Multiline:       false,
		AllowPartial:    false,
		UseEnumNumbers:  false,
		EmitUnpopulated: false,
		UseProtoNames:   false, // we want lower-camel-cased field names
	})
	return &resttools.JSONMarshaler
}

// allowFullJSON ensures that resttools JSONMarshaler uses the production configuration until
// explicitly restored.
func allowFullJSON() *resttools.JSONMarshalOptions {
	resttools.JSONMarshaler.Replace(nil)
	return &resttools.JSONMarshaler
}

// noSpace removes whitespace from src. This is useful for processing formatted responses or
// expected values without having to worry about whitespace matches.
func noSpace(src string) string {
	str := strings.ReplaceAll(src, "\n", "")
	return strings.ReplaceAll(str, " ", "")
}

// TestResumableUploadMiddlewareOrder verifies that outer middleware (such as TLS HTTP middleware)
// executes on Resumable Upload protocol requests.
func TestResumableUploadMiddlewareOrder(t *testing.T) {
	backend := createBackends()
	restServer := newEndpointREST(net.Listener(nil), backend)

	// Record TLS handshake state for the client address
	server.RecordTLSHandshake("192.0.2.1:1234", tls.ConnectionState{CurveID: tls.X25519}, []tls.CurveID{tls.X25519})
	defer server.RemoveTLSState("192.0.2.1:1234")

	req := httptest.NewRequest("POST", "/resumable/upload/v1beta1/files:upload", strings.NewReader(`{"name":"sample.txt"}`))
	req.RemoteAddr = "192.0.2.1:1234"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Upload-Protocol", "resumable")
	req.Header.Set("X-Goog-Upload-Command", "start")
	rec := httptest.NewRecorder()

	restServer.server.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}
	if got, want := rec.Header().Get("x-showcase-tls-group"), "X25519"; got != want {
		t.Fatalf("expected TLS group %s, got %s", want, got)
	}
}

func TestRESTBackendReportGRPCError(t *testing.T) {
	abortedStatus, err := status.New(codes.Aborted, "aborted msg").WithDetails(&errdetails.ErrorInfo{
		Reason: "CUSTOM",
		Domain: "test.domain",
	})
	if err != nil {
		t.Fatalf("building status: %v", err)
	}

	for _, test := range []struct {
		name           string
		err            error
		wantHTTPStatus int
		wantGRPCStatus code.Code
		wantMessage    string
		wantErrorInfo  *errdetails.ErrorInfo
		wantLogSubstr  string
	}{
		{
			name:           "nil_error",
			err:            nil,
			wantHTTPStatus: http.StatusOK,
		},
		{
			name:           "grpc_error_with_details",
			err:            abortedStatus.Err(),
			wantHTTPStatus: http.StatusConflict,
			wantGRPCStatus: code.Code_ABORTED,
			wantMessage:    "aborted msg",
			wantErrorInfo:  &errdetails.ErrorInfo{Reason: "CUSTOM", Domain: "test.domain"},
			wantLogSubstr:  "aborted msg",
		},
		{
			name:           "non_grpc_error",
			err:            errors.New("boom"),
			wantHTTPStatus: http.StatusInternalServerError,
			wantGRPCStatus: code.Code_INTERNAL,
			wantMessage:    "non-gRPC error",
			wantErrorInfo:  &errdetails.ErrorInfo{Reason: "boom", Domain: "showcase server"},
			wantLogSubstr:  "boom",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var logBuf bytes.Buffer
			backend := (*genrest.RESTBackend)(&services.Backend{
				ErrLog: log.New(&logBuf, "", 0),
			})
			rec := httptest.NewRecorder()
			backend.ReportGRPCError(rec, test.err)

			if rec.Code != test.wantHTTPStatus {
				t.Errorf("HTTP status = %d, want %d", rec.Code, test.wantHTTPStatus)
			}
			if test.err == nil {
				if rec.Body.Len() != 0 {
					t.Errorf("body = %q, want empty", rec.Body.String())
				}
				return
			}
			if !strings.Contains(logBuf.String(), test.wantLogSubstr) {
				t.Errorf("ErrLog = %q, want substring %q", logBuf.String(), test.wantLogSubstr)
			}
			ei := parseRESTErrorInfo(t, rec.Body.Bytes(), int32(test.wantHTTPStatus), test.wantGRPCStatus, test.wantMessage)
			if diff := cmp.Diff(test.wantErrorInfo, ei, protocmp.Transform()); diff != "" {
				t.Errorf("ErrorInfo mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNonGRPCErrorReporting(t *testing.T) {
	t.Parallel()
	serverEndpoint := CreateAllEndpoints(RuntimeConfig{
		port:         ":0",
		fallbackPort: ":0",
	})
	go func() {
		if err := serverEndpoint.Serve(); err != nil && !strings.Contains(err.Error(), "closed") {
			t.Logf("server exited with: %v", err)
		}
	}()
	defer serverEndpoint.Shutdown()

	addr := fmt.Sprintf("localhost:%d", serverEndpoint.GetAddr().(*net.TCPAddr).Port)
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("grpc.NewClient: %v", err)
	}
	defer conn.Close()
	grpcClient := pb.NewComplianceClient(conn)
	httpClient := directHTTPClient(5 * time.Second)

	for _, test := range []struct {
		name             string
		grpcCall         func() error
		restPath         string
		restBody         string
		wantReasonPrefix string
	}{
		{
			name: "compliance_repeat_not_found",
			grpcCall: func() error {
				_, err := grpcClient.RepeatDataBody(t.Context(), &pb.RepeatRequest{
					Name:         "unknown-case",
					ServerVerify: true,
				})
				return err
			},
			restPath:         "/v1beta1/repeat:body",
			restBody:         `{"name":"unknown-case","serverVerify":true}`,
			wantReasonPrefix: `(ComplianceSuiteRequestNotFoundError) compliance suite does not contain a request "unknown-case"`,
		},
		{
			name: "compliance_verify_enum",
			grpcCall: func() error {
				_, err := grpcClient.VerifyEnum(t.Context(), &pb.EnumResponse{
					Request:   &pb.EnumRequest{},
					Continent: pb.Continent_CONTINENT_UNSPECIFIED,
				})
				return err
			},
			restPath:         "/v1beta1/compliance/enum",
			restBody:         `{"request":{},"continent":"CONTINENT_UNSPECIFIED"}`,
			wantReasonPrefix: "(UnexpectedEnumError)",
		},
	} {
		t.Run(test.name+"/grpc", func(t *testing.T) {
			gotErr := test.grpcCall()
			st, ok := status.FromError(gotErr)
			if !ok {
				t.Fatalf("status.FromError(%v) ok = false, want true", gotErr)
			}
			if st.Code() != codes.Internal {
				t.Errorf("Code() = %v, want %v", st.Code(), codes.Internal)
			}
			if st.Message() != "non-gRPC error" {
				t.Errorf("Message() = %q, want %q", st.Message(), "non-gRPC error")
			}
			details := st.Details()
			if len(details) != 1 {
				t.Fatalf("len(Details) = %d, want 1", len(details))
			}
			ei, ok := details[0].(*errdetails.ErrorInfo)
			if !ok {
				t.Fatalf("Details[0] type = %T, want *errdetails.ErrorInfo", details[0])
			}
			if ei.GetDomain() != "showcase server" {
				t.Errorf("Domain = %q, want %q", ei.GetDomain(), "showcase server")
			}
			if !strings.HasPrefix(ei.GetReason(), test.wantReasonPrefix) {
				t.Errorf("Reason = %q, want prefix %q", ei.GetReason(), test.wantReasonPrefix)
			}
		})

		t.Run(test.name+"/rest", func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, "http://"+addr+test.restPath, strings.NewReader(test.restBody))
			if err != nil {
				t.Fatalf("http.NewRequest: %v", err)
			}
			resttools.PopulateRequestHeaders(req)
			resp, err := httpClient.Do(req)
			if err != nil {
				t.Fatalf("httpClient.Do: %v", err)
			}
			body, readErr := io.ReadAll(resp.Body)
			resp.Body.Close()
			if readErr != nil {
				t.Fatalf("io.ReadAll: %v", readErr)
			}
			if resp.StatusCode != http.StatusInternalServerError {
				t.Errorf("HTTP status = %d, want %d (body: %s)", resp.StatusCode, http.StatusInternalServerError, body)
			}
			ei := parseRESTErrorInfo(t, body, http.StatusInternalServerError, code.Code_INTERNAL, "non-gRPC error")
			if ei.GetDomain() != "showcase server" {
				t.Errorf("Domain = %q, want %q", ei.GetDomain(), "showcase server")
			}
			if !strings.HasPrefix(ei.GetReason(), test.wantReasonPrefix) {
				t.Errorf("Reason = %q, want prefix %q", ei.GetReason(), test.wantReasonPrefix)
			}
		})
	}
}

func parseRESTErrorInfo(t *testing.T, body []byte, wantCode int32, wantStatus code.Code, wantMessage string) *errdetails.ErrorInfo {
	t.Helper()
	var restErr pb.RestError
	if err := protojson.Unmarshal(body, &restErr); err != nil {
		t.Fatalf("protojson.Unmarshal(%s): %v", body, err)
	}
	errStatus := restErr.GetError()
	if errStatus.GetCode() != wantCode {
		t.Errorf("RestError.Code = %d, want %d", errStatus.GetCode(), wantCode)
	}
	if errStatus.GetStatus() != wantStatus {
		t.Errorf("RestError.Status = %v, want %v", errStatus.GetStatus(), wantStatus)
	}
	if errStatus.GetMessage() != wantMessage {
		t.Errorf("RestError.Message = %q, want %q", errStatus.GetMessage(), wantMessage)
	}
	if len(errStatus.GetDetails()) != 1 {
		t.Fatalf("len(RestError.Details) = %d, want 1", len(errStatus.GetDetails()))
	}
	var gotErrorInfo errdetails.ErrorInfo
	if err := errStatus.GetDetails()[0].UnmarshalTo(&gotErrorInfo); err != nil {
		t.Fatalf("UnmarshalTo(ErrorInfo): %v", err)
	}
	return &gotErrorInfo
}
