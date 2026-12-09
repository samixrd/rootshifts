package chain

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestHTTPClientStatusAndABCIQuerySuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/status":
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","result":{"node_info":{"network":"onyx-1","version":"v1.0.0-rc.0"},"sync_info":{"latest_block_height":"1567660","latest_block_time":"2026-12-02T07:49:29Z","catching_up":false},"build_version":"v1.8.0-rc.1"}}`))
		case "/abci_query":
			val := base64.StdEncoding.EncodeToString([]byte(`{"names":["x"],"values":[]}`))
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","result":{"response":{"ResponseBase":{"Error":null,"Data":null,"Log":""},"Key":null,"Value":"` + val + `","Proof":null,"Height":"0"}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client, err := NewHTTPClient(srv.URL)
	if err != nil {
		t.Fatalf("NewHTTPClient: %v", err)
	}

	st, err := client.Status(context.Background())
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.ChainID != "onyx-1" || st.LatestBlockHeight != 1567660 || st.BuildVersion != "v1.8.0-rc.1" {
		t.Fatalf("unexpected status: %+v", st)
	}

	resp, err := client.ABCIQuery(context.Background(), ABCIRequest{
		Path:   "vm/qpkg_json",
		Data:   []byte("gno.land/r/demo/app"),
		Height: 1567660,
		Prove:  true,
	})
	if err != nil {
		t.Fatalf("ABCIQuery: %v", err)
	}
	if resp.RequestedHeight != 1567660 || resp.ResponseHeight != 0 || !resp.HasResponseHeight {
		t.Fatalf("unexpected heights: req=%d resp=%d has=%v", resp.RequestedHeight, resp.ResponseHeight, resp.HasResponseHeight)
	}
	if resp.HeightBinding() != HeightBindingResponseHeightZero {
		t.Fatalf("HeightBinding = %s, want %s", resp.HeightBinding(), HeightBindingResponseHeightZero)
	}
	if resp.HasProof() {
		t.Fatal("expected HasProof() == false for null proof")
	}
}

func TestHTTPClientAdversarialErrors(t *testing.T) {
	t.Run("ABCI application error in HTTP 200", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","result":{"response":{"ResponseBase":{"Error":{"@type":"/vm.ObjectNotFoundError"},"Data":null,"Log":"missing oid"},"Key":null,"Value":null,"Proof":null,"Height":"0"}}}`))
		}))
		defer srv.Close()

		c, _ := NewHTTPClient(srv.URL, WithRetries(0, time.Millisecond))
		resp, err := c.ABCIQuery(context.Background(), ABCIRequest{Path: "vm/qobject_json", Data: []byte("bad:1"), Height: 10})
		var appErr *ApplicationError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected ApplicationError, got %T: %v", err, err)
		}
		if resp.RequestedHeight != 10 || resp.Log != "missing oid" {
			t.Fatalf("unexpected response metadata: %+v", resp)
		}
	})

	t.Run("malformed JSON", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"jsonrpc":`))
		}))
		defer srv.Close()

		c, _ := NewHTTPClient(srv.URL, WithRetries(0, time.Millisecond))
		_, err := c.Status(context.Background())
		var protoErr *ProtocolError
		if !errors.As(err, &protoErr) {
			t.Fatalf("expected ProtocolError, got %T: %v", err, err)
		}
	})

	t.Run("null result in abci_query", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","result":null}`))
		}))
		defer srv.Close()

		c, _ := NewHTTPClient(srv.URL, WithRetries(0, time.Millisecond))
		_, err := c.ABCIQuery(context.Background(), ABCIRequest{Path: "vm/qpkg_json", Data: []byte("x")})
		var protoErr *ProtocolError
		if !errors.As(err, &protoErr) {
			t.Fatalf("expected ProtocolError, got %T: %v", err, err)
		}
	})

	t.Run("oversized response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(strings.Repeat("a", 256)))
		}))
		defer srv.Close()

		c, _ := NewHTTPClient(srv.URL, WithMaxResponseBytes(64), WithRetries(0, time.Millisecond))
		_, err := c.Status(context.Background())
		if !errors.Is(err, ErrResponseTooLarge) {
			t.Fatalf("expected ErrResponseTooLarge, got %v", err)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(150 * time.Millisecond)
			_, _ = w.Write([]byte(`{}`))
		}))
		defer srv.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()
		c, _ := NewHTTPClient(srv.URL, WithRetries(0, time.Millisecond))
		_, err := c.Status(ctx)
		var transErr *TransportError
		if !errors.As(err, &transErr) {
			t.Fatalf("expected TransportError on timeout, got %T: %v", err, err)
		}
	})

	t.Run("retry on transient 503", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","result":{"node_info":{"network":"onyx-1","version":"v1.0.0"},"sync_info":{"latest_block_height":"42","latest_block_time":"2026-12-02T00:00:00Z","catching_up":false}}}`))
		}))
		defer srv.Close()

		c, _ := NewHTTPClient(srv.URL, WithRetries(1, time.Millisecond))
		st, err := c.Status(context.Background())
		if err != nil {
			t.Fatalf("expected retry success, got %v", err)
		}
		if st.LatestBlockHeight != 42 || calls.Load() != 2 {
			t.Fatalf("calls=%d height=%d", calls.Load(), st.LatestBlockHeight)
		}
	})

	t.Run("connection reset", func(t *testing.T) {
		var srv *httptest.Server
		srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srv.CloseClientConnections()
		}))
		defer srv.Close()

		c, _ := NewHTTPClient(srv.URL, WithRetries(0, time.Millisecond))
		_, err := c.Status(context.Background())
		var transErr *TransportError
		if !errors.As(err, &transErr) {
			t.Fatalf("expected TransportError on connection reset, got %T: %v", err, err)
		}
	})

	t.Run("JSON-RPC error in HTTP 200", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","error":{"code":-32602,"message":"invalid params"}}`))
		}))
		defer srv.Close()

		c, _ := NewHTTPClient(srv.URL, WithRetries(0, time.Millisecond))
		_, err := c.ABCIQuery(context.Background(), ABCIRequest{Path: "vm/qpkg_json", Data: []byte("x")})
		var rpcErr *JSONRPCError
		if !errors.As(err, &rpcErr) || rpcErr.Code != -32602 {
			t.Fatalf("expected JSONRPCError -32602, got %T: %v", err, err)
		}
	})

	t.Run("non-200 HTTP status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		c, _ := NewHTTPClient(srv.URL, WithRetries(0, time.Millisecond))
		_, err := c.Status(context.Background())
		var httpErr *HTTPStatusError
		if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusInternalServerError {
			t.Fatalf("expected HTTPStatusError 500, got %T: %v", err, err)
		}
	})

	t.Run("wrong response height and matched height", func(t *testing.T) {
		resp := ABCIResponse{RequestedHeight: 100, ResponseHeight: 105, HasResponseHeight: true}
		if resp.HeightBinding() != HeightBindingMismatch {
			t.Fatalf("got %s, want %s", resp.HeightBinding(), HeightBindingMismatch)
		}
		matched := ABCIResponse{RequestedHeight: 100, ResponseHeight: 100, HasResponseHeight: true}
		if matched.HeightBinding() != HeightBindingMatched {
			t.Fatalf("got %s, want %s", matched.HeightBinding(), HeightBindingMatched)
		}
	})

	t.Run("malformed proof preserved as non-null", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","result":{"response":{"ResponseBase":{"Error":null,"Data":null,"Log":""},"Key":null,"Value":null,"Proof":{"ops":"not-an-array"},"Height":"100"}}}`))
		}))
		defer srv.Close()

		c, _ := NewHTTPClient(srv.URL, WithRetries(0, time.Millisecond))
		resp, err := c.ABCIQuery(context.Background(), ABCIRequest{Path: "vm/qpkg_json", Data: []byte("x"), Height: 100, Prove: true})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !resp.HasProof() || string(resp.Proof) != `{"ops":"not-an-array"}` {
			t.Fatalf("proof not preserved: %s", string(resp.Proof))
		}
	})
}

func TestInvalidEndpointAndRequestRejected(t *testing.T) {
	if _, err := NewHTTPClient("ftp://bad.example"); !errors.Is(err, ErrInvalidEndpoint) {
		t.Fatalf("expected ErrInvalidEndpoint, got %v", err)
	}
	c, _ := NewHTTPClient("https://rpc.onyx.testnets.gno.land:443")
	if _, err := c.ABCIQuery(context.Background(), ABCIRequest{Path: "", Height: 0}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest for empty path, got %v", err)
	}
	if _, err := c.ABCIQuery(context.Background(), ABCIRequest{Path: "vm/qpkg_json", Height: -1}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest for negative height, got %v", err)
	}
}
