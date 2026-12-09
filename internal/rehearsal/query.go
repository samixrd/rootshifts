package rehearsal

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/samixrd/rootshifts/internal/analyzer"
	"github.com/samixrd/rootshifts/internal/chain"
	"github.com/samixrd/rootshifts/internal/invariants"
)

// QueryAppState executes a read-only vm/qeval_json call against a realm's
// declared state-export function (e.g. "Snapshot") and decodes its JSON string.
func QueryAppState(ctx context.Context, client chain.ChainClient, pkgPath, queryFunc string) *invariants.AppStateExport {
	exp := &invariants.AppStateExport{
		PackagePath:   pkgPath,
		QueryFunc:     queryFunc,
		EvidenceClass: analyzer.EvidenceUnverified,
	}
	if client == nil {
		exp.Error = "nil ChainClient"
		return exp
	}

	expr := fmt.Sprintf("%s.%s()", pkgPath, queryFunc)
	resp, err := client.ABCIQuery(ctx, chain.ABCIRequest{
		Path:   "vm/qeval_json",
		Data:   []byte(expr),
		Height: 0,
		Prove:  false,
	})
	exp.Height = resp.ResponseHeight
	exp.HeightBinding = resp.HeightBinding()
	if err != nil {
		exp.Error = fmt.Sprintf("vm/qeval_json %s: %v", expr, err)
		return exp
	}
	if len(resp.Data) == 0 {
		exp.Error = fmt.Sprintf("empty vm/qeval_json response for %s", expr)
		return exp
	}

	var evalPayload struct {
		Results []struct {
			V *struct {
				Type  string `json:"@type"`
				Value string `json:"value"`
			} `json:"V"`
			S *string `json:"S"`
		} `json:"results"`
	}
	if err := json.Unmarshal(resp.Data, &evalPayload); err != nil {
		exp.Error = fmt.Sprintf("decode qeval_json envelope: %v", err)
		return exp
	}
	if len(evalPayload.Results) == 0 {
		exp.Error = fmt.Sprintf("qeval_json %s returned 0 results", expr)
		return exp
	}

	var jsonText string
	res0 := evalPayload.Results[0]
	switch {
	case res0.V != nil && res0.V.Value != "":
		jsonText = res0.V.Value
	case res0.S != nil && *res0.S != "":
		jsonText = *res0.S
	default:
		exp.Error = fmt.Sprintf("qeval_json %s did not return a string value", expr)
		return exp
	}

	parsed, err := invariants.DecodeJSONStrict([]byte(jsonText))
	if err != nil {
		exp.Error = fmt.Sprintf("decode %s JSON payload: %v", expr, err)
		return exp
	}

	exp.RawJSON = json.RawMessage(jsonText)
	exp.Parsed = parsed
	exp.EvidenceClass = analyzer.EvidenceLocalReplayVerified
	return exp
}
