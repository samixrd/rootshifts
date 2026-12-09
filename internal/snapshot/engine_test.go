package snapshot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/samixrd/rootshifts/internal/chain"
)

type mockChainClient struct {
	statusFunc func(ctx context.Context) (chain.Status, error)
	abciFunc   func(ctx context.Context, req chain.ABCIRequest) (chain.ABCIResponse, error)
	calls      atomic.Int64
}

func (m *mockChainClient) Status(ctx context.Context) (chain.Status, error) {
	if m.statusFunc != nil {
		return m.statusFunc(ctx)
	}
	return chain.Status{
		ChainID:           "onyx-1",
		NodeVersion:       "v1.0.0-rc.0",
		BuildVersion:      "v1.8.0-rc.1",
		LatestBlockHeight: 1567660,
	}, nil
}

func (m *mockChainClient) ABCIQuery(ctx context.Context, req chain.ABCIRequest) (chain.ABCIResponse, error) {
	m.calls.Add(1)
	if m.abciFunc != nil {
		return m.abciFunc(ctx, req)
	}
	return chain.ABCIResponse{}, errors.New("unmocked ABCIQuery")
}

const (
	oid1 = "0a4270b76e39219aa1edf989b9f5930b4dd5fe25:1"
	oid2 = "0a4270b76e39219aa1edf989b9f5930b4dd5fe25:2"
	oid3 = "0a4270b76e39219aa1edf989b9f5930b4dd5fe25:3"
	oid4 = "0a4270b76e39219aa1edf989b9f5930b4dd5fe25:4"
)

func TestCaptureCompleteDiamondAndCycleGraph(t *testing.T) {
	// Graph: pkg -> {oid1, oid2}; oid1 -> oid3; oid2 -> oid3 (shared); oid3 -> oid1 (cycle).
	var oid3Queries atomic.Int32
	client := &mockChainClient{
		abciFunc: func(ctx context.Context, req chain.ABCIRequest) (chain.ABCIResponse, error) {
			key := string(req.Data)
			switch req.Path {
			case "vm/qpkg_json":
				return chain.ABCIResponse{
					RequestedHeight:   req.Height,
					ResponseHeight:    0,
					HasResponseHeight: true,
					Data: []byte(fmt.Sprintf(`{
						"names": ["A", "B"],
						"values": [
							{"T":{"@type":"/gno.RefType","ID":"gno.land/r/demo/app.Node"},"V":{"@type":"/gno.RefValue","ObjectID":%q}},
							{"T":{"@type":"/gno.RefType","ID":".uverse.realm"},"V":{"@type":"/gno.RefValue","ObjectID":%q}}
						]
					}`, oid1, oid2)),
				}, nil
			case "vm/qobject_json":
				switch key {
				case oid1:
					return chain.ABCIResponse{
						RequestedHeight:   req.Height,
						ResponseHeight:    0,
						HasResponseHeight: true,
						Data: []byte(fmt.Sprintf(`{
							"objectid":%q,
							"value":{"@type":"/gno.HeapItemValue","ObjectInfo":{"ID":%q},"Value":{"T":{"@type":"/gno.RefType","ID":"gno.land/r/demo/app.Node"},"V":{"@type":"/gno.RefValue","ObjectID":%q}}}
						}`, oid1, oid1, oid3)),
					}, nil
				case oid2:
					return chain.ABCIResponse{
						RequestedHeight:   req.Height,
						ResponseHeight:    0,
						HasResponseHeight: true,
						Data: []byte(fmt.Sprintf(`{
							"objectid":%q,
							"value":{"@type":"/gno.HeapItemValue","ObjectInfo":{"ID":%q},"Value":{"T":{"@type":"/gno.RefType","ID":"gno.land/r/demo/app.Node"},"V":{"@type":"/gno.RefValue","ObjectID":%q}}}
						}`, oid2, oid2, oid3)),
					}, nil
				case oid3:
					oid3Queries.Add(1)
					return chain.ABCIResponse{
						RequestedHeight:   req.Height,
						ResponseHeight:    0,
						HasResponseHeight: true,
						Data: []byte(fmt.Sprintf(`{
							"objectid":%q,
							"value":{"@type":"/gno.HeapItemValue","ObjectInfo":{"ID":%q},"Value":{"T":{"@type":"/gno.RefType","ID":"gno.land/r/demo/app.Node"},"V":{"@type":"/gno.RefValue","ObjectID":%q}}}
						}`, oid3, oid3, oid1)),
					}, nil
				}
			case "vm/qtype_json":
				if key == "gno.land/r/demo/app.Node" {
					return chain.ABCIResponse{
						RequestedHeight:   req.Height,
						ResponseHeight:    0,
						HasResponseHeight: true,
						Data: []byte(`{
							"typeid":"gno.land/r/demo/app.Node",
							"type":{"@type":"/gno.DeclaredType","PkgPath":"gno.land/r/demo/app","Name":"Node","Base":{"@type":"/gno.StructType","Fields":[]}}
						}`),
					}, nil
				}
			}
			return chain.ABCIResponse{}, fmt.Errorf("unexpected query %s %s", req.Path, key)
		},
	}

	engine, err := NewEngine(client)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	var tick atomic.Int64
	engine.now = func() time.Time {
		n := tick.Add(1)
		return time.Unix(1700000000+n, 0).UTC()
	}

	req := CaptureRequest{
		PackagePath: "gno.land/r/demo/app",
		Height:      1567660,
		Prove:       true,
		Budget: Budget{
			MaxNodes:    100,
			MaxEdges:    100,
			MaxDepth:    10,
			MaxBytes:    1024 * 1024,
			Timeout:     5 * time.Second,
			Concurrency: 4,
		},
	}

	s1, err := engine.Capture(context.Background(), req)
	if err != nil {
		t.Fatalf("Capture 1: %v", err)
	}
	s2, err := engine.Capture(context.Background(), req)
	if err != nil {
		t.Fatalf("Capture 2: %v", err)
	}

	if s1.Completeness != CompletenessComplete {
		t.Fatalf("Completeness = %s, want COMPLETE (omissions=%+v failures=%+v)", s1.Completeness, s1.Omissions, s1.QueryFailures)
	}
	if len(s1.Nodes) != 3 || len(s1.Types) != 1 {
		t.Fatalf("nodes=%d types=%d, want 3/1", len(s1.Nodes), len(s1.Types))
	}
	if oid3Queries.Load() != 2 { // once per Capture run -> deduplicated!
		t.Fatalf("oid3 queried %d times across 2 runs, want 2 (1 per run)", oid3Queries.Load())
	}
	if s1.RootHeightBinding != chain.HeightBindingResponseHeightZero || s1.RootProofAvailable {
		t.Fatalf("unexpected root height/proof binding: %s proof=%v", s1.RootHeightBinding, s1.RootProofAvailable)
	}

	cyclicCount := 0
	for _, e := range s1.Edges {
		if e.Cyclic {
			cyclicCount++
		}
	}
	if cyclicCount == 0 {
		t.Fatal("expected cyclic edge to be marked Cyclic=true")
	}

	b1, _ := s1.MarshalCanonicalJSON()
	b2, _ := s2.MarshalCanonicalJSON()
	if !bytes.Equal(b1, b2) || s1.CanonicalHash != s2.CanonicalHash {
		t.Fatalf("canonical output not deterministic across runs: h1=%s h2=%s", s1.CanonicalHash, s2.CanonicalHash)
	}
}

func TestCapturePartialOnMissingObjectMissingTypeAndUnsupported(t *testing.T) {
	client := &mockChainClient{
		abciFunc: func(ctx context.Context, req chain.ABCIRequest) (chain.ABCIResponse, error) {
			key := string(req.Data)
			switch req.Path {
			case "vm/qpkg_json":
				return chain.ABCIResponse{
					Data: []byte(fmt.Sprintf(`{
						"names": ["A", "Missing"],
						"values": [
							{"T":{"@type":"/gno.RefType","ID":"gno.land/r/demo/app.MissingType"},"V":{"@type":"/gno.RefValue","ObjectID":%q}},
							{"T":{"@type":"/gno.RefType","ID":".uverse.realm"},"V":{"@type":"/gno.RefValue","ObjectID":%q}}
						]
					}`, oid1, oid2)),
				}, nil
			case "vm/qobject_json":
				if key == oid1 {
					return chain.ABCIResponse{
						Data: []byte(fmt.Sprintf(`{
							"objectid":%q,
							"value":{"@type":"/gno.UnknownCustomValue","Raw":1}
						}`, oid1)),
					}, nil
				}
				return chain.ABCIResponse{}, &chain.ApplicationError{
					Response: chain.ABCIResponse{Log: "object not found"},
				}
			case "vm/qtype_json":
				return chain.ABCIResponse{}, &chain.ApplicationError{
					Response: chain.ABCIResponse{Log: "type not found"},
				}
			}
			return chain.ABCIResponse{}, errors.New("unexpected")
		},
	}

	engine, _ := NewEngine(client)
	snap, err := engine.Capture(context.Background(), CaptureRequest{
		PackagePath: "gno.land/r/demo/app",
		Height:      10,
	})
	if err != nil {
		t.Fatalf("Capture returned error for partial snapshot: %v", err)
	}
	if snap.Completeness != CompletenessPartial {
		t.Fatalf("Completeness = %s, want PARTIAL", snap.Completeness)
	}
	if len(snap.UnsupportedTypes) != 1 || snap.UnsupportedTypes[0].Discriminator != "/gno.UnknownCustomValue" {
		t.Fatalf("expected 1 unsupported type, got %+v", snap.UnsupportedTypes)
	}
	if len(snap.Omissions) < 2 || len(snap.Unresolved) < 2 {
		t.Fatalf("expected omissions and unresolved entries, got omissions=%+v unresolved=%+v", snap.Omissions, snap.Unresolved)
	}
}

func TestCaptureBudgetExhaustionAndTimeouts(t *testing.T) {
	makeChainClient := func(delay time.Duration) *mockChainClient {
		return &mockChainClient{
			abciFunc: func(ctx context.Context, req chain.ABCIRequest) (chain.ABCIResponse, error) {
				if delay > 0 {
					select {
					case <-time.After(delay):
					case <-ctx.Done():
						return chain.ABCIResponse{}, ctx.Err()
					}
				}
				switch req.Path {
				case "vm/qpkg_json":
					return chain.ABCIResponse{
						Data: []byte(fmt.Sprintf(`{"names":["Root"],"values":[{"T":{"@type":"/gno.PrimitiveType","value":"1"},"V":{"@type":"/gno.RefValue","ObjectID":%q}}]}`, oid1)),
					}, nil
				case "vm/qobject_json":
					switch string(req.Data) {
					case oid1:
						return chain.ABCIResponse{
							Data: []byte(fmt.Sprintf(`{"objectid":%q,"value":{"@type":"/gno.HeapItemValue","ObjectInfo":{"ID":%q},"Value":{"T":{"@type":"/gno.PrimitiveType","value":"1"},"V":{"@type":"/gno.RefValue","ObjectID":%q}}}}`, oid1, oid1, oid2)),
						}, nil
					case oid2:
						return chain.ABCIResponse{
							Data: []byte(fmt.Sprintf(`{"objectid":%q,"value":{"@type":"/gno.HeapItemValue","ObjectInfo":{"ID":%q},"Value":{"T":{"@type":"/gno.PrimitiveType","value":"1"},"V":{"@type":"/gno.RefValue","ObjectID":%q}}}}`, oid2, oid2, oid3)),
						}, nil
					case oid3:
						return chain.ABCIResponse{
							Data: []byte(fmt.Sprintf(`{"objectid":%q,"value":{"@type":"/gno.HeapItemValue","ObjectInfo":{"ID":%q},"Value":{"T":{"@type":"/gno.PrimitiveType","value":"1"},"V":{"@type":"/gno.RefValue","ObjectID":%q}}}}`, oid3, oid3, oid4)),
						}, nil
					}
				}
				return chain.ABCIResponse{}, errors.New("unexpected")
			},
		}
	}

	t.Run("max_nodes", func(t *testing.T) {
		e, _ := NewEngine(makeChainClient(0))
		snap, err := e.Capture(context.Background(), CaptureRequest{
			PackagePath: "gno.land/r/demo/app",
			Budget:      Budget{MaxNodes: 1, MaxEdges: 10, MaxDepth: 10, MaxBytes: 1024 * 1024, Timeout: time.Second, Concurrency: 1},
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if snap.Completeness != CompletenessPartial || !snap.BudgetUsage.Exhausted || snap.BudgetUsage.ExhaustedBy != "max_nodes" {
			t.Fatalf("unexpected budget state: %s %+v", snap.Completeness, snap.BudgetUsage)
		}
	})

	t.Run("max_depth", func(t *testing.T) {
		e, _ := NewEngine(makeChainClient(0))
		snap, err := e.Capture(context.Background(), CaptureRequest{
			PackagePath: "gno.land/r/demo/app",
			Budget:      Budget{MaxNodes: 10, MaxEdges: 10, MaxDepth: 1, MaxBytes: 1024 * 1024, Timeout: time.Second, Concurrency: 1},
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if snap.Completeness != CompletenessPartial || !snap.BudgetUsage.Exhausted || snap.BudgetUsage.ExhaustedBy != "max_depth" {
			t.Fatalf("unexpected budget state: %s %+v", snap.Completeness, snap.BudgetUsage)
		}
	})

	t.Run("max_edges", func(t *testing.T) {
		e, _ := NewEngine(makeChainClient(0))
		snap, err := e.Capture(context.Background(), CaptureRequest{
			PackagePath: "gno.land/r/demo/app",
			Budget:      Budget{MaxNodes: 10, MaxEdges: 1, MaxDepth: 10, MaxBytes: 1024 * 1024, Timeout: time.Second, Concurrency: 1},
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if snap.Completeness != CompletenessPartial || !snap.BudgetUsage.Exhausted || snap.BudgetUsage.ExhaustedBy != "max_edges" {
			t.Fatalf("unexpected budget state: %s %+v", snap.Completeness, snap.BudgetUsage)
		}
	})

	t.Run("max_bytes", func(t *testing.T) {
		e, _ := NewEngine(makeChainClient(0))
		snap, err := e.Capture(context.Background(), CaptureRequest{
			PackagePath: "gno.land/r/demo/app",
			Budget:      Budget{MaxNodes: 10, MaxEdges: 10, MaxDepth: 10, MaxBytes: 250, Timeout: time.Second, Concurrency: 1},
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if snap.Completeness != CompletenessPartial || !snap.BudgetUsage.Exhausted || snap.BudgetUsage.ExhaustedBy != "max_bytes" {
			t.Fatalf("unexpected budget state: %s %+v", snap.Completeness, snap.BudgetUsage)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		e, _ := NewEngine(makeChainClient(40 * time.Millisecond))
		snap, err := e.Capture(context.Background(), CaptureRequest{
			PackagePath: "gno.land/r/demo/app",
			Budget:      Budget{MaxNodes: 10, MaxEdges: 10, MaxDepth: 10, MaxBytes: 1024 * 1024, Timeout: 55 * time.Millisecond, Concurrency: 1},
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if snap.Completeness != CompletenessPartial {
			t.Fatalf("expected PARTIAL on timeout, got %s", snap.Completeness)
		}
	})
}

func TestCaptureFailedOnRootFailure(t *testing.T) {
	client := &mockChainClient{
		abciFunc: func(ctx context.Context, req chain.ABCIRequest) (chain.ABCIResponse, error) {
			return chain.ABCIResponse{}, &chain.ApplicationError{
				Response: chain.ABCIResponse{Log: "package not found"},
			}
		},
	}
	e, _ := NewEngine(client)
	snap, err := e.Capture(context.Background(), CaptureRequest{PackagePath: "gno.land/r/missing/app"})
	if err == nil {
		t.Fatal("expected error when root qpkg_json fails")
	}
	if snap.Completeness != CompletenessFailed || len(snap.QueryFailures) == 0 {
		t.Fatalf("expected FAILED snapshot with QueryFailures, got %s %+v", snap.Completeness, snap.QueryFailures)
	}
}
