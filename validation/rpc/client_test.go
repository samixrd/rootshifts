package rpc

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPClientStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/status" {
			t.Errorf("request = %s %s, want GET /status", r.Method, r.URL.Path)
		}
		fmt.Fprint(w, `{"result":{"node_info":{"network":"onyx-1","version":"v1"},"sync_info":{"latest_block_height":"42","latest_block_time":"2026-01-02T03:04:05Z","catching_up":false},"build_version":"v1.8.0-rc.1"}}`)
	}))
	defer server.Close()

	client, err := NewHTTPClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	status, err := client.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.ChainID != "onyx-1" || status.LatestBlockHeight != 42 ||
		status.NodeVersion != "v1" || status.BuildVersion != "v1.8.0-rc.1" {
		t.Fatalf("unexpected status: %+v", status)
	}
}

func TestABCIQueryPreservesRequestAndResponseMetadata(t *testing.T) {
	data := []byte{0, 1, 2, 255}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/" {
			t.Errorf("request = %s %s, want POST /", r.Method, r.URL.Path)
		}
		var request struct {
			Method string `json:"method"`
			Params struct {
				Path   string `json:"path"`
				Data   string `json:"data"`
				Height int64  `json:"height"`
				Prove  bool   `json:"prove"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}
		if request.Method != "abci_query" || request.Params.Path != "vm/qeval_json" ||
			request.Params.Data != base64.StdEncoding.EncodeToString(data) ||
			request.Params.Height != 1552505 || !request.Params.Prove {
			t.Errorf("unexpected query request: %+v", request)
			return
		}
		fmt.Fprint(w, `{"result":{"response":{"height":"0","proof":null,"ResponseBase":{"Data":"AQID","Error":null}}}}`)
	}))
	defer server.Close()

	client, err := NewHTTPClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.ABCIQuery(context.Background(), ABCIRequest{
		Path:   "vm/qeval_json",
		Data:   data,
		Height: 1552505,
		Prove:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.RequestedHeight != 1552505 || !response.HasResponseHeight ||
		response.ResponseHeight != 0 || string(response.ResponseHeightRaw) != `"0"` {
		t.Fatalf("height metadata was not preserved: %+v", response)
	}
	if string(response.Data) != "\x01\x02\x03" || string(response.Proof) != "null" ||
		string(response.ApplicationError) != "null" {
		t.Fatalf("unexpected response payload: %+v", response)
	}
}

func TestABCIQueryPreservesApplicationError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"result":{"response":{"height":"0","proof":null,"ResponseBase":{"Data":null,"Error":{"@type":"/vm.ObjectNotFoundError"}}}}}`)
	}))
	defer server.Close()
	client, err := NewHTTPClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.ABCIQuery(context.Background(), ABCIRequest{Path: "vm/qobject_json"})
	if err != nil {
		t.Fatal(err)
	}
	if string(response.ApplicationError) != `{"@type":"/vm.ObjectNotFoundError"}` {
		t.Fatalf("application error = %s", response.ApplicationError)
	}
}

func TestABCIQueryPreservesDirectStoreKeyValueAndProof(t *testing.T) {
	key := []byte("gasPrice")
	value := []byte("108ugnot")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"result":{"response":{"ResponseBase":{"Data":null,"Error":null},"Key":"%s","Value":"%s","Proof":{"ops":[{"type":"ics23:bptree","key":"Z2FzUHJpY2U=","data":"AAAA"},{"type":"ics23:simple","key":"bWFpbg==","data":"BBBB"}]},"Height":"1568092"}}}`, base64.StdEncoding.EncodeToString(key), base64.StdEncoding.EncodeToString(value))
	}))
	defer server.Close()

	client, err := NewHTTPClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.ABCIQuery(context.Background(), ABCIRequest{
		Path:   ".store/main/key",
		Data:   key,
		Height: 1568092,
		Prove:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(response.Key) != "gasPrice" || string(response.Value) != "108ugnot" {
		t.Fatalf("direct store key/value = %q/%q", response.Key, response.Value)
	}
	if response.ResponseHeight != 1568092 {
		t.Fatalf("response height = %d", response.ResponseHeight)
	}
	if !strings.Contains(string(response.Proof), "ics23:bptree") ||
		!strings.Contains(string(response.Proof), "ics23:simple") {
		t.Fatalf("proof = %s", response.Proof)
	}
}

func TestHTTPClientReportsProtocolAndHTTPFailures(t *testing.T) {
	tests := []struct {
		name        string
		statusCode  int
		body        string
		wantJSONRPC bool
		wantHTTP    bool
	}{
		{name: "JSON-RPC", body: `{"error":{"code":-32602,"message":"invalid params"}}`, wantJSONRPC: true},
		{name: "HTTP", statusCode: http.StatusServiceUnavailable, body: "unavailable", wantHTTP: true},
		{name: "malformed JSON", body: `{`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			statusCode := test.statusCode
			if statusCode == 0 {
				statusCode = http.StatusOK
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(statusCode)
				fmt.Fprint(w, test.body)
			}))
			defer server.Close()
			client, err := NewHTTPClient(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.ABCIQuery(context.Background(), ABCIRequest{Path: "vm/qeval"})
			if err == nil {
				t.Fatal("expected query error")
			}
			var rpcErr *JSONRPCError
			var httpErr *HTTPStatusError
			var protocolErr *ProtocolError
			if errors.As(err, &rpcErr) != test.wantJSONRPC ||
				errors.As(err, &httpErr) != test.wantHTTP ||
				(!test.wantJSONRPC && !test.wantHTTP && !errors.As(err, &protocolErr)) {
				t.Fatalf("unexpected error type: %T %v", err, err)
			}
		})
	}
}

func TestStatusRejectsMissingHeight(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"result":{"node_info":{"network":"onyx-1"},"sync_info":{}}}`)
	}))
	defer server.Close()
	client, err := NewHTTPClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Status(context.Background())
	var protocolErr *ProtocolError
	if !errors.As(err, &protocolErr) {
		t.Fatalf("status error = %T %v, want ProtocolError", err, err)
	}
}

func TestABCIQueryRejectsIncompleteResponseBase(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "missing", body: `{"result":{"response":{}}}`},
		{name: "empty", body: `{"result":{"response":{"ResponseBase":{}}}}`},
		{name: "null data without error", body: `{"result":{"response":{"ResponseBase":{"Data":null,"Error":null}}}}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, test.body)
			}))
			defer server.Close()
			client, err := NewHTTPClient(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.ABCIQuery(context.Background(), ABCIRequest{Path: "vm/qeval"})
			var protocolErr *ProtocolError
			if !errors.As(err, &protocolErr) {
				t.Fatalf("query error = %T %v, want ProtocolError", err, err)
			}
		})
	}
}

func TestABCIQueryRejectsInvalidInputsAndOversizedResponses(t *testing.T) {
	client, err := NewHTTPClient("http://example.test")
	if err != nil {
		t.Fatal(err)
	}
	for _, request := range []ABCIRequest{
		{Height: 0},
		{Path: "vm/qeval", Height: -1},
	} {
		if _, err := client.ABCIQuery(context.Background(), request); !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("request %+v error = %v, want ErrInvalidRequest", request, err)
		}
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"result":"`+strings.Repeat("x", 64)+`"}`)
	}))
	defer server.Close()
	client, err = NewHTTPClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	client.maxResponseBytes = 32
	_, err = client.ABCIQuery(context.Background(), ABCIRequest{Path: "vm/qeval"})
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("oversized response error = %v, want ErrResponseTooLarge", err)
	}
}
