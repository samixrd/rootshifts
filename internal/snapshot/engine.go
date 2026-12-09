package snapshot

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/samixrd/rootshifts/internal/amino"
	"github.com/samixrd/rootshifts/internal/chain"
	"github.com/samixrd/rootshifts/internal/config"
)

const (
	toolIdentifier = "rootshift/phase2-stage1"
)

// Snapshotter defines the bounded realm snapshot capture interface.
type Snapshotter interface {
	Capture(ctx context.Context, request CaptureRequest) (Snapshot, error)
}

// Engine executes bounded, deterministic RPC object-graph traversal.
type Engine struct {
	client chain.ChainClient
	now    func() time.Time
}

// NewEngine constructs a bounded Snapshotter backed by the given read-only ChainClient.
func NewEngine(client chain.ChainClient) (*Engine, error) {
	if client == nil {
		return nil, errors.New("snapshot engine requires a non-nil ChainClient")
	}
	return &Engine{
		client: client,
		now:    func() time.Time { return time.Now().UTC() },
	}, nil
}

// Capture inspects a realm package via vm/qpkg_json, vm/qobject_json, and
// vm/qtype_json within the configured traversal budgets.
func (e *Engine) Capture(ctx context.Context, req CaptureRequest) (Snapshot, error) {
	if strings.TrimSpace(req.PackagePath) == "" {
		return Snapshot{}, errors.New("package_path must not be empty")
	}
	if req.Height < 0 {
		return Snapshot{}, fmt.Errorf("height must be >= 0, got %d", req.Height)
	}

	budget := normalizeBudget(req.Budget)
	runCtx, cancel := context.WithTimeout(ctx, budget.Timeout)
	defer cancel()

	snap := Snapshot{
		SchemaVersion:    SchemaVersion,
		PackagePath:      req.PackagePath,
		RequestedHeight:  req.Height,
		Budget:           budget,
		PackageRoots:     []PackageRoot{},
		Nodes:            []ObjectNode{},
		Edges:            []ObjectEdge{},
		Types:            []TypeDefinition{},
		Omissions:        []Omission{},
		Unresolved:       []string{},
		UnsupportedTypes: []amino.UnsupportedType{},
		QueryFailures:    []QueryFailure{},
		EvidenceClassifications: []chain.EvidenceClass{
			chain.EvidenceRPCObserved,
		},
		CoverageNote: "COMPLETE means every discovered package root and supported reference was traversed within the declared scope and budgets; it does not prove cryptographic completeness of arbitrary realm state.",
		Provenance: Provenance{
			CapturedAtUTC: e.now().Format(time.RFC3339Nano),
			Tool:          toolIdentifier,
		},
	}

	// 1. Node status for chain ID, runtime version, and latest observed height.
	status, err := e.client.Status(runCtx)
	if err != nil {
		snap.Completeness = CompletenessFailed
		snap.QueryFailures = append(snap.QueryFailures, QueryFailure{
			QueryPath: "/status",
			Target:    req.PackagePath,
			Error:     err.Error(),
		})
		finalizeSnapshot(&snap)
		return snap, fmt.Errorf("query node status: %w", err)
	}
	snap.ChainID = status.ChainID
	snap.RuntimeVersion = status.BuildVersion
	if snap.RuntimeVersion == "" {
		snap.RuntimeVersion = status.NodeVersion
	}
	snap.ObservedLatestHeight = status.LatestBlockHeight
	snap.Provenance.NodeVersion = status.NodeVersion

	// 2. Root discovery via vm/qpkg_json.
	pkgResp, err := e.client.ABCIQuery(runCtx, chain.ABCIRequest{
		Path:   "vm/qpkg_json",
		Data:   []byte(req.PackagePath),
		Height: req.Height,
		Prove:  req.Prove,
	})
	if err != nil {
		snap.Completeness = CompletenessFailed
		snap.QueryFailures = append(snap.QueryFailures, QueryFailure{
			QueryPath: "vm/qpkg_json",
			Target:    req.PackagePath,
			Error:     err.Error(),
		})
		finalizeSnapshot(&snap)
		return snap, fmt.Errorf("query vm/qpkg_json for %q: %w", req.PackagePath, err)
	}

	snap.RootResponseHeight = pkgResp.ResponseHeight
	snap.RootHasResponseHeight = pkgResp.HasResponseHeight
	snap.RootHeightBinding = pkgResp.HeightBinding()
	snap.RootProofAvailable = pkgResp.HasProof()

	if len(pkgResp.Data) == 0 {
		snap.Completeness = CompletenessFailed
		snap.QueryFailures = append(snap.QueryFailures, QueryFailure{
			QueryPath: "vm/qpkg_json",
			Target:    req.PackagePath,
			Error:     "empty response data from vm/qpkg_json",
		})
		finalizeSnapshot(&snap)
		return snap, fmt.Errorf("empty response data from vm/qpkg_json for %q", req.PackagePath)
	}
	if len(pkgResp.Data) > budget.MaxBytes {
		snap.BudgetUsage.Exhausted = true
		snap.BudgetUsage.ExhaustedBy = "max_bytes"
		snap.Completeness = CompletenessFailed
		snap.Omissions = append(snap.Omissions, Omission{
			Target: req.PackagePath,
			Kind:   "package",
			Reason: OmissionBudgetMaxBytes,
			Detail: fmt.Sprintf("root qpkg_json payload (%d bytes) exceeds max_bytes (%d)", len(pkgResp.Data), budget.MaxBytes),
		})
		finalizeSnapshot(&snap)
		return snap, fmt.Errorf("root qpkg_json payload exceeds max_bytes (%d > %d)", len(pkgResp.Data), budget.MaxBytes)
	}
	snap.BudgetUsage.BytesObserved += len(pkgResp.Data)

	decodedPkg, err := amino.DecodePackageQueryWithOptions(pkgResp.Data, amino.DecodeOptions{
		PreserveUnknownTypes: true,
	})
	if err != nil {
		snap.Completeness = CompletenessFailed
		snap.QueryFailures = append(snap.QueryFailures, QueryFailure{
			QueryPath: "vm/qpkg_json",
			Target:    req.PackagePath,
			Error:     err.Error(),
		})
		finalizeSnapshot(&snap)
		return snap, fmt.Errorf("decode vm/qpkg_json for %q: %w", req.PackagePath, err)
	}
	snap.UnsupportedTypes = append(snap.UnsupportedTypes, decodedPkg.Unsupported...)

	seenObjects := make(map[string]struct{})
	seenTypes := make(map[string]struct{})
	unresolvedSet := make(map[string]struct{})

	addUnresolved := func(target string) {
		if _, ok := unresolvedSet[target]; !ok {
			unresolvedSet[target] = struct{}{}
			snap.Unresolved = append(snap.Unresolved, target)
		}
	}

	var objectQueue []string
	var typeQueue []string

	for i, name := range decodedPkg.Names {
		tv := decodedPkg.Values[i]
		var singleObjRefs []amino.ObjectRef
		var singleTypeRefs []amino.TypeRef
		tmpPkg := &amino.PackageResponse{
			Names:  []string{name},
			Values: []amino.TypedValue{tv},
		}
		singleObjRefs, singleTypeRefs = amino.ExtractPackageRefs(tmpPkg)

		root := PackageRoot{
			Name:       name,
			ObjectRefs: singleObjRefs,
			TypeRefs:   singleTypeRefs,
			Raw:        tv,
		}
		if tv.T != nil {
			root.TypeKind = tv.T.Kind
		}
		if tv.V != nil {
			root.ValueKind = tv.V.Kind
		}
		snap.PackageRoots = append(snap.PackageRoots, root)

		rootLabel := fmt.Sprintf("pkg:%s:%s", req.PackagePath, name)
		for _, ref := range singleObjRefs {
			oid := ref.ObjectID.String()
			_, alreadySeen := seenObjects[oid]
			if snap.BudgetUsage.EdgesRecorded < budget.MaxEdges {
				snap.Edges = append(snap.Edges, ObjectEdge{
					From:   rootLabel,
					To:     oid,
					Path:   ref.Path,
					Cyclic: alreadySeen,
				})
				snap.BudgetUsage.EdgesRecorded++
			} else {
				snap.BudgetUsage.Exhausted = true
				snap.BudgetUsage.ExhaustedBy = "max_edges"
				snap.Omissions = append(snap.Omissions, Omission{
					Target: fmt.Sprintf("%s -> %s", rootLabel, oid),
					Kind:   "edge",
					Reason: OmissionBudgetMaxEdges,
				})
			}
			if !alreadySeen {
				seenObjects[oid] = struct{}{}
				objectQueue = append(objectQueue, oid)
			}
		}
		for _, tref := range singleTypeRefs {
			if isBuiltinUverseType(tref.TypeID) {
				continue
			}
			if _, ok := seenTypes[tref.TypeID]; !ok {
				seenTypes[tref.TypeID] = struct{}{}
				typeQueue = append(typeQueue, tref.TypeID)
			}
		}
	}

	// 3. Bounded BFS traversal for objects (depth >= 1) and types.
	depth := 1
	for len(objectQueue) > 0 {
		sort.Strings(objectQueue)

		if runCtx.Err() != nil {
			snap.BudgetUsage.Exhausted = true
			snap.BudgetUsage.ExhaustedBy = "timeout"
			for _, oid := range objectQueue {
				snap.Omissions = append(snap.Omissions, Omission{
					Target: oid,
					Kind:   "object",
					Reason: OmissionTimeout,
					Depth:  depth,
					Detail: runCtx.Err().Error(),
				})
				addUnresolved(oid)
			}
			objectQueue = nil
			break
		}

		if depth > budget.MaxDepth {
			snap.BudgetUsage.Exhausted = true
			snap.BudgetUsage.ExhaustedBy = "max_depth"
			for _, oid := range objectQueue {
				snap.Omissions = append(snap.Omissions, Omission{
					Target: oid,
					Kind:   "object",
					Reason: OmissionBudgetMaxDepth,
					Depth:  depth,
				})
				addUnresolved(oid)
			}
			objectQueue = nil
			break
		}

		remainingNodes := budget.MaxNodes - snap.BudgetUsage.NodesTraversed
		if remainingNodes <= 0 {
			snap.BudgetUsage.Exhausted = true
			snap.BudgetUsage.ExhaustedBy = "max_nodes"
			for _, oid := range objectQueue {
				snap.Omissions = append(snap.Omissions, Omission{
					Target: oid,
					Kind:   "object",
					Reason: OmissionBudgetMaxNodes,
					Depth:  depth,
				})
				addUnresolved(oid)
			}
			objectQueue = nil
			break
		}

		batch := objectQueue
		if len(batch) > remainingNodes {
			snap.BudgetUsage.Exhausted = true
			snap.BudgetUsage.ExhaustedBy = "max_nodes"
			for _, oid := range batch[remainingNodes:] {
				snap.Omissions = append(snap.Omissions, Omission{
					Target: oid,
					Kind:   "object",
					Reason: OmissionBudgetMaxNodes,
					Depth:  depth,
				})
				addUnresolved(oid)
			}
			batch = batch[:remainingNodes]
		}

		if depth > snap.BudgetUsage.MaxDepthSeen {
			snap.BudgetUsage.MaxDepthSeen = depth
		}

		results := e.fetchABCIParallel(runCtx, "vm/qobject_json", batch, req.Height, req.Prove, budget.Concurrency)
		var nextObjectQueue []string

		for i, res := range results {
			oid := batch[i]
			if res.err != nil {
				reason := OmissionQueryFailed
				if errors.Is(res.err, context.DeadlineExceeded) || errors.Is(res.err, context.Canceled) {
					reason = OmissionTimeout
					snap.BudgetUsage.Exhausted = true
					snap.BudgetUsage.ExhaustedBy = "timeout"
				}
				snap.QueryFailures = append(snap.QueryFailures, QueryFailure{
					QueryPath: "vm/qobject_json",
					Target:    oid,
					Error:     res.err.Error(),
				})
				snap.Nodes = append(snap.Nodes, ObjectNode{
					ObjectID:          oid,
					Depth:             depth,
					SourceQuery:       "vm/qobject_json",
					RequestedHeight:   req.Height,
					ResponseHeight:    res.resp.ResponseHeight,
					HasResponseHeight: res.resp.HasResponseHeight,
					HeightBinding:     res.resp.HeightBinding(),
					ProofAvailable:    res.resp.HasProof(),
					EvidenceClass:     chain.EvidenceUnverified,
					Status:            NodeFailed,
					Error:             res.err.Error(),
				})
				snap.Omissions = append(snap.Omissions, Omission{
					Target: oid,
					Kind:   "object",
					Reason: reason,
					Depth:  depth,
					Detail: res.err.Error(),
				})
				addUnresolved(oid)
				continue
			}

			if snap.BudgetUsage.BytesObserved+len(res.resp.Data) > budget.MaxBytes {
				snap.BudgetUsage.Exhausted = true
				snap.BudgetUsage.ExhaustedBy = "max_bytes"
				for _, skippedOID := range batch[i:] {
					snap.Omissions = append(snap.Omissions, Omission{
						Target: skippedOID,
						Kind:   "object",
						Reason: OmissionBudgetMaxBytes,
						Depth:  depth,
					})
					addUnresolved(skippedOID)
				}
				nextObjectQueue = nil
				break
			}
			snap.BudgetUsage.BytesObserved += len(res.resp.Data)

			decodedObj, err := amino.DecodeObjectQueryWithOptions(res.resp.Data, amino.DecodeOptions{
				PreserveUnknownTypes: true,
			})
			if err != nil {
				snap.QueryFailures = append(snap.QueryFailures, QueryFailure{
					QueryPath: "vm/qobject_json",
					Target:    oid,
					Error:     err.Error(),
				})
				snap.Nodes = append(snap.Nodes, ObjectNode{
					ObjectID:          oid,
					Depth:             depth,
					SourceQuery:       "vm/qobject_json",
					RequestedHeight:   req.Height,
					ResponseHeight:    res.resp.ResponseHeight,
					HasResponseHeight: res.resp.HasResponseHeight,
					HeightBinding:     res.resp.HeightBinding(),
					ProofAvailable:    res.resp.HasProof(),
					EvidenceClass:     chain.EvidenceRPCObserved,
					Status:            NodeFailed,
					RawBytes:          len(res.resp.Data),
					Error:             err.Error(),
				})
				snap.Omissions = append(snap.Omissions, Omission{
					Target: oid,
					Kind:   "object",
					Reason: OmissionDecodeFailed,
					Depth:  depth,
					Detail: err.Error(),
				})
				addUnresolved(oid)
				continue
			}

			snap.UnsupportedTypes = append(snap.UnsupportedTypes, decodedObj.Unsupported...)
			nodeType := ""
			if decodedObj.Value != nil {
				nodeType = decodedObj.Value.Kind
				if decodedObj.Value.Value != nil && decodedObj.Value.Value.T != nil {
					if decodedObj.Value.Value.T.ID != "" {
						nodeType = decodedObj.Value.Value.T.ID
					} else {
						nodeType = decodedObj.Value.Value.T.Kind
					}
				}
			}

			snap.Nodes = append(snap.Nodes, ObjectNode{
				ObjectID:          oid,
				Type:              nodeType,
				Depth:             depth,
				SourceQuery:       "vm/qobject_json",
				RequestedHeight:   req.Height,
				ResponseHeight:    res.resp.ResponseHeight,
				HasResponseHeight: res.resp.HasResponseHeight,
				HeightBinding:     res.resp.HeightBinding(),
				ProofAvailable:    res.resp.HasProof(),
				EvidenceClass:     chain.EvidenceRPCObserved,
				Status:            NodeTraversed,
				RawBytes:          len(res.resp.Data),
				Value:             decodedObj.Value,
			})
			snap.BudgetUsage.NodesTraversed++

			objRefs, typeRefs := amino.ExtractObjectRefs(decodedObj)
			for _, ref := range objRefs {
				childOID := ref.ObjectID.String()
				_, alreadySeen := seenObjects[childOID]
				if snap.BudgetUsage.EdgesRecorded < budget.MaxEdges {
					snap.Edges = append(snap.Edges, ObjectEdge{
						From:   oid,
						To:     childOID,
						Path:   ref.Path,
						Cyclic: alreadySeen,
					})
					snap.BudgetUsage.EdgesRecorded++
				} else {
					snap.BudgetUsage.Exhausted = true
					snap.BudgetUsage.ExhaustedBy = "max_edges"
					snap.Omissions = append(snap.Omissions, Omission{
						Target: fmt.Sprintf("%s -> %s", oid, childOID),
						Kind:   "edge",
						Reason: OmissionBudgetMaxEdges,
						Depth:  depth,
					})
				}
				if !alreadySeen {
					seenObjects[childOID] = struct{}{}
					nextObjectQueue = append(nextObjectQueue, childOID)
				}
			}
			for _, tref := range typeRefs {
				if isBuiltinUverseType(tref.TypeID) {
					continue
				}
				if _, ok := seenTypes[tref.TypeID]; !ok {
					seenTypes[tref.TypeID] = struct{}{}
					typeQueue = append(typeQueue, tref.TypeID)
				}
			}
		}

		if snap.BudgetUsage.Exhausted && snap.BudgetUsage.ExhaustedBy == "max_bytes" {
			break
		}
		objectQueue = nextObjectQueue
		depth++
	}

	// 4. Resolve discovered package-qualified types via vm/qtype_json.
	for len(typeQueue) > 0 {
		sort.Strings(typeQueue)
		if runCtx.Err() != nil {
			snap.BudgetUsage.Exhausted = true
			snap.BudgetUsage.ExhaustedBy = "timeout"
			for _, tid := range typeQueue {
				snap.Omissions = append(snap.Omissions, Omission{
					Target: tid,
					Kind:   "type",
					Reason: OmissionTimeout,
					Detail: runCtx.Err().Error(),
				})
				addUnresolved(tid)
			}
			break
		}

		results := e.fetchABCIParallel(runCtx, "vm/qtype_json", typeQueue, req.Height, req.Prove, budget.Concurrency)
		var nextTypeQueue []string

		for i, res := range results {
			tid := typeQueue[i]
			if res.err != nil {
				snap.QueryFailures = append(snap.QueryFailures, QueryFailure{
					QueryPath: "vm/qtype_json",
					Target:    tid,
					Error:     res.err.Error(),
				})
				snap.Types = append(snap.Types, TypeDefinition{
					TypeID:            tid,
					SourceQuery:       "vm/qtype_json",
					RequestedHeight:   req.Height,
					ResponseHeight:    res.resp.ResponseHeight,
					HasResponseHeight: res.resp.HasResponseHeight,
					HeightBinding:     res.resp.HeightBinding(),
					ProofAvailable:    res.resp.HasProof(),
					EvidenceClass:     chain.EvidenceUnverified,
					Status:            NodeFailed,
					Error:             res.err.Error(),
				})
				snap.Omissions = append(snap.Omissions, Omission{
					Target: tid,
					Kind:   "type",
					Reason: OmissionQueryFailed,
					Detail: res.err.Error(),
				})
				addUnresolved(tid)
				continue
			}

			if snap.BudgetUsage.BytesObserved+len(res.resp.Data) > budget.MaxBytes {
				snap.BudgetUsage.Exhausted = true
				snap.BudgetUsage.ExhaustedBy = "max_bytes"
				for _, skippedTID := range typeQueue[i:] {
					snap.Omissions = append(snap.Omissions, Omission{
						Target: skippedTID,
						Kind:   "type",
						Reason: OmissionBudgetMaxBytes,
					})
					addUnresolved(skippedTID)
				}
				nextTypeQueue = nil
				break
			}
			snap.BudgetUsage.BytesObserved += len(res.resp.Data)

			decodedType, err := amino.DecodeTypeQueryWithOptions(res.resp.Data, amino.DecodeOptions{
				PreserveUnknownTypes: true,
			})
			if err != nil {
				snap.QueryFailures = append(snap.QueryFailures, QueryFailure{
					QueryPath: "vm/qtype_json",
					Target:    tid,
					Error:     err.Error(),
				})
				snap.Types = append(snap.Types, TypeDefinition{
					TypeID:            tid,
					SourceQuery:       "vm/qtype_json",
					RequestedHeight:   req.Height,
					ResponseHeight:    res.resp.ResponseHeight,
					HasResponseHeight: res.resp.HasResponseHeight,
					HeightBinding:     res.resp.HeightBinding(),
					ProofAvailable:    res.resp.HasProof(),
					EvidenceClass:     chain.EvidenceRPCObserved,
					Status:            NodeFailed,
					Error:             err.Error(),
				})
				snap.Omissions = append(snap.Omissions, Omission{
					Target: tid,
					Kind:   "type",
					Reason: OmissionDecodeFailed,
					Detail: err.Error(),
				})
				addUnresolved(tid)
				continue
			}

			snap.UnsupportedTypes = append(snap.UnsupportedTypes, decodedType.Unsupported...)
			snap.Types = append(snap.Types, TypeDefinition{
				TypeID:            tid,
				SourceQuery:       "vm/qtype_json",
				RequestedHeight:   req.Height,
				ResponseHeight:    res.resp.ResponseHeight,
				HasResponseHeight: res.resp.HasResponseHeight,
				HeightBinding:     res.resp.HeightBinding(),
				ProofAvailable:    res.resp.HasProof(),
				EvidenceClass:     chain.EvidenceRPCObserved,
				Status:            NodeTraversed,
				Type:              decodedType.Type,
			})

			for _, tref := range amino.ExtractTypeRefs(decodedType) {
				if isBuiltinUverseType(tref.TypeID) {
					continue
				}
				if _, ok := seenTypes[tref.TypeID]; !ok {
					seenTypes[tref.TypeID] = struct{}{}
					nextTypeQueue = append(nextTypeQueue, tref.TypeID)
				}
			}
		}
		if snap.BudgetUsage.Exhausted && snap.BudgetUsage.ExhaustedBy == "max_bytes" {
			break
		}
		typeQueue = nextTypeQueue
	}

	// 5. Determine strict completeness status.
	if !snap.BudgetUsage.Exhausted &&
		len(snap.Omissions) == 0 &&
		len(snap.Unresolved) == 0 &&
		len(snap.UnsupportedTypes) == 0 &&
		len(snap.QueryFailures) == 0 {
		snap.Completeness = CompletenessComplete
	} else {
		snap.Completeness = CompletenessPartial
	}

	finalizeSnapshot(&snap)
	return snap, nil
}

type abciResult struct {
	resp chain.ABCIResponse
	err  error
}

func (e *Engine) fetchABCIParallel(ctx context.Context, path string, targets []string, height int64, prove bool, concurrency int) []abciResult {
	results := make([]abciResult, len(targets))
	if len(targets) == 0 {
		return results
	}
	if concurrency < 1 {
		concurrency = 1
	}
	if concurrency > len(targets) {
		concurrency = len(targets)
	}

	jobs := make(chan int, len(targets))
	for i := range targets {
		jobs <- i
	}
	close(jobs)

	var wg sync.WaitGroup
	wg.Add(concurrency)
	for w := 0; w < concurrency; w++ {
		go func() {
			defer wg.Done()
			for idx := range jobs {
				resp, err := e.client.ABCIQuery(ctx, chain.ABCIRequest{
					Path:   path,
					Data:   []byte(targets[idx]),
					Height: height,
					Prove:  prove,
				})
				results[idx] = abciResult{resp: resp, err: err}
			}
		}()
	}
	wg.Wait()
	return results
}

func normalizeBudget(b Budget) Budget {
	if b.MaxNodes <= 0 {
		b.MaxNodes = config.DefaultMaxNodes
	}
	if b.MaxEdges <= 0 {
		b.MaxEdges = config.DefaultMaxEdges
	}
	if b.MaxDepth <= 0 {
		b.MaxDepth = config.DefaultMaxDepth
	}
	if b.MaxBytes <= 0 {
		b.MaxBytes = config.DefaultMaxBytes
	}
	if b.Timeout <= 0 {
		b.Timeout = time.Duration(config.DefaultTimeoutSeconds) * time.Second
	}
	if b.Concurrency <= 0 {
		b.Concurrency = config.DefaultConcurrency
	}
	return b
}

func isBuiltinUverseType(typeID string) bool {
	return strings.HasPrefix(typeID, ".uverse.")
}

func finalizeSnapshot(snap *Snapshot) {
	sort.Slice(snap.Nodes, func(i, j int) bool {
		return snap.Nodes[i].ObjectID < snap.Nodes[j].ObjectID
	})
	sort.Slice(snap.Edges, func(i, j int) bool {
		if snap.Edges[i].From != snap.Edges[j].From {
			return snap.Edges[i].From < snap.Edges[j].From
		}
		if snap.Edges[i].To != snap.Edges[j].To {
			return snap.Edges[i].To < snap.Edges[j].To
		}
		return snap.Edges[i].Path < snap.Edges[j].Path
	})
	sort.Slice(snap.Types, func(i, j int) bool {
		return snap.Types[i].TypeID < snap.Types[j].TypeID
	})
	sort.Slice(snap.Omissions, func(i, j int) bool {
		if snap.Omissions[i].Kind != snap.Omissions[j].Kind {
			return snap.Omissions[i].Kind < snap.Omissions[j].Kind
		}
		if snap.Omissions[i].Target != snap.Omissions[j].Target {
			return snap.Omissions[i].Target < snap.Omissions[j].Target
		}
		return snap.Omissions[i].Reason < snap.Omissions[j].Reason
	})
	sort.Strings(snap.Unresolved)
	sort.Slice(snap.UnsupportedTypes, func(i, j int) bool {
		if snap.UnsupportedTypes[i].Discriminator != snap.UnsupportedTypes[j].Discriminator {
			return snap.UnsupportedTypes[i].Discriminator < snap.UnsupportedTypes[j].Discriminator
		}
		return snap.UnsupportedTypes[i].Path < snap.UnsupportedTypes[j].Path
	})
	sort.Slice(snap.QueryFailures, func(i, j int) bool {
		if snap.QueryFailures[i].QueryPath != snap.QueryFailures[j].QueryPath {
			return snap.QueryFailures[i].QueryPath < snap.QueryFailures[j].QueryPath
		}
		return snap.QueryFailures[i].Target < snap.QueryFailures[j].Target
	})

	if raw, err := snap.MarshalCanonicalJSON(); err == nil {
		sum := sha256.Sum256(raw)
		snap.CanonicalHash = "sha256:" + hex.EncodeToString(sum[:])
	}
}
