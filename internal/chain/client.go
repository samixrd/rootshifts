// Package chain implements the read-only Gno ABCI and JSON-RPC client.
//
// It preserves requested vs. returned response heights, raw responses, and
// proof payloads separately, distinguishes HTTP, JSON-RPC, protocol, and ABCI
// application errors, enforces response size limits and timeouts, and contains
// no signing, key management, or transaction broadcast capabilities.
package chain

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultTimeout          = 15 * time.Second
	DefaultMaxResponseBytes = 16 << 20 // 16 MiB
	DefaultMaxRetries       = 2
	DefaultRetryBackoff     = 100 * time.Millisecond
)

var (
	ErrInvalidEndpoint  = errors.New("invalid RPC endpoint")
	ErrInvalidRequest   = errors.New("invalid ABCI query request")
	ErrResponseTooLarge = errors.New("RPC response exceeds size limit")
)

// HeightBinding classifies whether a query's returned height matches the requested height.
type HeightBinding string

const (
	HeightBindingLatest             HeightBinding = "latest"
	HeightBindingMatched            HeightBinding = "matched"
	HeightBindingResponseHeightZero HeightBinding = "response_height_zero"
	HeightBindingMismatch           HeightBinding = "mismatch"
)

// EvidenceClass classifies the cryptographic/observational strength of a response.
type EvidenceClass string

const (
	EvidenceRPCObserved EvidenceClass = "RPC_OBSERVED"
	EvidenceUnverified  EvidenceClass = "UNVERIFIED"
)

// ChainClient defines the read-only boundary to a Gno Tendermint/TM2 RPC node.
type ChainClient interface {
	Status(ctx context.Context) (Status, error)
	ABCIQuery(ctx context.Context, request ABCIRequest) (ABCIResponse, error)
}

// ABCIRequest represents a read-only abci_query request.
type ABCIRequest struct {
	Path   string
	Data   []byte
	Height int64
	Prove  bool
}

// ABCIResponse preserves the decoded ABCI query fields alongside raw metadata.
type ABCIResponse struct {
	RequestedHeight   int64
	ResponseHeight    int64
	HasResponseHeight bool
	ResponseHeightRaw json.RawMessage
	Key               []byte
	Value             []byte
	Data              []byte
	Proof             json.RawMessage
	ApplicationError  json.RawMessage
	Log               string
	HTTPStatus        int
	RawResponse       json.RawMessage
}

// HasProof reports whether a non-null, non-empty proof payload was returned.
func (r ABCIResponse) HasProof() bool {
	trimmed := bytes.TrimSpace(r.Proof)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null"))
}

// HeightBinding returns the explicit height-binding classification for this response.
func (r ABCIResponse) HeightBinding() HeightBinding {
	if r.RequestedHeight == 0 {
		return HeightBindingLatest
	}
	if !r.HasResponseHeight || r.ResponseHeight == 0 {
		return HeightBindingResponseHeightZero
	}
	if r.ResponseHeight == r.RequestedHeight {
		return HeightBindingMatched
	}
	return HeightBindingMismatch
}

// Status holds read-only /status metadata from the node.
type Status struct {
	ChainID           string
	NodeVersion       string
	BuildVersion      string
	LatestBlockHeight int64
	LatestBlockTime   string
	CatchingUp        bool
	HTTPStatus        int
	RawResponse       json.RawMessage
}

// ClientOption configures HTTPClient.
type ClientOption func(*HTTPClient)

// WithHTTPClient sets a custom underlying *http.Client.
func WithHTTPClient(c *http.Client) ClientOption {
	return func(h *HTTPClient) {
		if c != nil {
			h.client = c
		}
	}
}

// WithTimeout sets the HTTP client request timeout.
func WithTimeout(d time.Duration) ClientOption {
	return func(h *HTTPClient) {
		if d > 0 {
			h.client.Timeout = d
		}
	}
}

// WithMaxResponseBytes overrides the maximum response body size in bytes.
func WithMaxResponseBytes(limit int64) ClientOption {
	return func(h *HTTPClient) {
		if limit > 0 {
			h.maxResponseBytes = limit
		}
	}
}

// WithRetries configures bounded retry count and initial backoff for safe read-only calls.
func WithRetries(maxRetries int, backoff time.Duration) ClientOption {
	return func(h *HTTPClient) {
		if maxRetries >= 0 {
			h.maxRetries = maxRetries
		}
		if backoff > 0 {
			h.retryBackoff = backoff
		}
	}
}

// TransportError indicates an underlying HTTP/network transport failure.
type TransportError struct{ Err error }

func (e *TransportError) Error() string { return fmt.Sprintf("RPC transport failed: %v", e.Err) }
func (e *TransportError) Unwrap() error { return e.Err }

// HTTPStatusError indicates a non-200 HTTP response from the RPC server.
type HTTPStatusError struct{ StatusCode int }

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("RPC returned HTTP status %d", e.StatusCode)
}

// ProtocolError indicates malformed JSON or missing/invalid JSON-RPC/ABCI fields.
type ProtocolError struct{ Err error }

func (e *ProtocolError) Error() string { return fmt.Sprintf("invalid RPC response: %v", e.Err) }
func (e *ProtocolError) Unwrap() error { return e.Err }

// ResponseTooLargeError indicates the HTTP response exceeded the configured byte limit.
type ResponseTooLargeError struct{ Limit int64 }

func (e *ResponseTooLargeError) Error() string {
	return fmt.Sprintf("%v (limit %d bytes)", ErrResponseTooLarge, e.Limit)
}
func (e *ResponseTooLargeError) Unwrap() error { return ErrResponseTooLarge }

// JSONRPCError indicates a JSON-RPC level error object inside an HTTP 200 response.
type JSONRPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (e *JSONRPCError) Error() string {
	return fmt.Sprintf("JSON-RPC error %d: %s", e.Code, e.Message)
}

// ApplicationError indicates an ABCI ResponseBase.Error inside an HTTP 200 response.
type ApplicationError struct {
	Response ABCIResponse
}

func (e *ApplicationError) Error() string {
	if e.Response.Log != "" {
		return fmt.Sprintf("ABCI application error: %s (%s)", string(e.Response.ApplicationError), e.Response.Log)
	}
	return fmt.Sprintf("ABCI application error: %s", string(e.Response.ApplicationError))
}

// HTTPClient is a read-only JSON-RPC/HTTP implementation of ChainClient.
type HTTPClient struct {
	endpoint         *url.URL
	client           *http.Client
	maxResponseBytes int64
	maxRetries       int
	retryBackoff     time.Duration
}

// NewHTTPClient constructs a read-only HTTPClient for the given http/https RPC endpoint.
func NewHTTPClient(endpoint string, opts ...ClientOption) (*HTTPClient, error) {
	parsed, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("%w: %q", ErrInvalidEndpoint, endpoint)
	}
	h := &HTTPClient{
		endpoint:         parsed,
		client:           &http.Client{Timeout: DefaultTimeout},
		maxResponseBytes: DefaultMaxResponseBytes,
		maxRetries:       DefaultMaxRetries,
		retryBackoff:     DefaultRetryBackoff,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(h)
		}
	}
	return h, nil
}

// Status queries the node's /status endpoint.
func (c *HTTPClient) Status(ctx context.Context) (Status, error) {
	u := *c.endpoint
	u.Path = strings.TrimRight(u.Path, "/") + "/status"

	httpStatus, body, err := c.doGetWithRetry(ctx, u.String())
	if err != nil {
		return Status{}, err
	}

	var envelope struct {
		Error  *JSONRPCError `json:"error"`
		Result *struct {
			NodeInfo struct {
				Network string `json:"network"`
				Version string `json:"version"`
			} `json:"node_info"`
			SyncInfo struct {
				LatestBlockHeight json.RawMessage `json:"latest_block_height"`
				LatestBlockTime   string          `json:"latest_block_time"`
				CatchingUp        bool            `json:"catching_up"`
			} `json:"sync_info"`
			BuildVersion string `json:"build_version"`
		} `json:"result"`
	}
	if err := decodeStrictJSON(body, &envelope); err != nil {
		return Status{}, &ProtocolError{Err: err}
	}
	if envelope.Error != nil {
		return Status{}, envelope.Error
	}
	if envelope.Result == nil {
		return Status{}, &ProtocolError{Err: errors.New("missing result in status response")}
	}
	if strings.TrimSpace(envelope.Result.NodeInfo.Network) == "" {
		return Status{}, &ProtocolError{Err: errors.New("missing node_info.network in status response")}
	}
	height, ok, err := parseFlexibleInt64(envelope.Result.SyncInfo.LatestBlockHeight)
	if err != nil || !ok {
		return Status{}, &ProtocolError{Err: fmt.Errorf("invalid latest_block_height %s", string(envelope.Result.SyncInfo.LatestBlockHeight))}
	}

	return Status{
		ChainID:           envelope.Result.NodeInfo.Network,
		NodeVersion:       envelope.Result.NodeInfo.Version,
		BuildVersion:      envelope.Result.BuildVersion,
		LatestBlockHeight: height,
		LatestBlockTime:   envelope.Result.SyncInfo.LatestBlockTime,
		CatchingUp:        envelope.Result.SyncInfo.CatchingUp,
		HTTPStatus:        httpStatus,
		RawResponse:       append(json.RawMessage(nil), body...),
	}, nil
}

// ABCIQuery executes a read-only /abci_query request and preserves raw metadata.
func (c *HTTPClient) ABCIQuery(ctx context.Context, req ABCIRequest) (ABCIResponse, error) {
	if strings.TrimSpace(req.Path) == "" || req.Height < 0 {
		return ABCIResponse{}, fmt.Errorf("%w: path=%q height=%d", ErrInvalidRequest, req.Path, req.Height)
	}

	u := *c.endpoint
	u.Path = strings.TrimRight(u.Path, "/") + "/abci_query"
	q := u.Query()
	q.Set("path", strconv.Quote(req.Path))
	q.Set("data", fmt.Sprintf("0x%x", req.Data))
	q.Set("height", strconv.FormatInt(req.Height, 10))
	q.Set("prove", strconv.FormatBool(req.Prove))
	u.RawQuery = q.Encode()

	httpStatus, body, err := c.doGetWithRetry(ctx, u.String())
	if err != nil {
		return ABCIResponse{}, err
	}

	var envelope struct {
		Error  *JSONRPCError `json:"error"`
		Result *struct {
			Response *struct {
				ResponseBase struct {
					Error json.RawMessage `json:"Error"`
					Data  *string         `json:"Data"`
					Log   string          `json:"Log"`
				} `json:"ResponseBase"`
				Key    *string         `json:"Key"`
				Value  *string         `json:"Value"`
				Proof  json.RawMessage `json:"Proof"`
				Height json.RawMessage `json:"Height"`
			} `json:"response"`
		} `json:"result"`
	}
	if err := decodeStrictJSON(body, &envelope); err != nil {
		return ABCIResponse{}, &ProtocolError{Err: err}
	}
	if envelope.Error != nil {
		return ABCIResponse{}, envelope.Error
	}
	if envelope.Result == nil || envelope.Result.Response == nil {
		return ABCIResponse{}, &ProtocolError{Err: errors.New("missing result.response in abci_query response")}
	}

	rawResp := envelope.Result.Response
	respHeight, hasRespHeight, err := parseFlexibleInt64(rawResp.Height)
	if err != nil {
		return ABCIResponse{}, &ProtocolError{Err: fmt.Errorf("invalid response Height %s: %w", string(rawResp.Height), err)}
	}
	keyBytes, err := decodeOptionalBase64(rawResp.Key)
	if err != nil {
		return ABCIResponse{}, &ProtocolError{Err: fmt.Errorf("decode response Key: %w", err)}
	}
	valBytes, err := decodeOptionalBase64(rawResp.Value)
	if err != nil {
		return ABCIResponse{}, &ProtocolError{Err: fmt.Errorf("decode response Value: %w", err)}
	}
	dataBytes, err := decodeOptionalBase64(rawResp.ResponseBase.Data)
	if err != nil {
		return ABCIResponse{}, &ProtocolError{Err: fmt.Errorf("decode ResponseBase.Data: %w", err)}
	}

	out := ABCIResponse{
		RequestedHeight:   req.Height,
		ResponseHeight:    respHeight,
		HasResponseHeight: hasRespHeight,
		ResponseHeightRaw: append(json.RawMessage(nil), rawResp.Height...),
		Key:               keyBytes,
		Value:             valBytes,
		Data:              dataBytes,
		Proof:             append(json.RawMessage(nil), rawResp.Proof...),
		ApplicationError:  append(json.RawMessage(nil), rawResp.ResponseBase.Error...),
		Log:               rawResp.ResponseBase.Log,
		HTTPStatus:        httpStatus,
		RawResponse:       append(json.RawMessage(nil), body...),
	}

	appErrTrimmed := bytes.TrimSpace(rawResp.ResponseBase.Error)
	if len(appErrTrimmed) > 0 && !bytes.Equal(appErrTrimmed, []byte("null")) {
		return out, &ApplicationError{Response: out}
	}

	return out, nil
}

func (c *HTTPClient) doGetWithRetry(ctx context.Context, rawURL string) (int, []byte, error) {
	attempts := c.maxRetries + 1
	var lastErr error

	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			backoff := c.retryBackoff << (attempt - 1)
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return 0, nil, &TransportError{Err: ctx.Err()}
			case <-timer.C:
			}
		}

		status, body, retryable, err := c.doGetOnce(ctx, rawURL)
		if err == nil {
			return status, body, nil
		}
		lastErr = err
		if !retryable || ctx.Err() != nil {
			return 0, nil, err
		}
	}
	return 0, nil, lastErr
}

func (c *HTTPClient) doGetOnce(ctx context.Context, rawURL string) (int, []byte, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, nil, false, &TransportError{Err: err}
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return 0, nil, true, &TransportError{Err: err}
	}
	defer resp.Body.Close()

	limited := io.LimitReader(resp.Body, c.maxResponseBytes+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return 0, nil, true, &TransportError{Err: err}
	}
	if int64(len(body)) > c.maxResponseBytes {
		return 0, nil, false, &ResponseTooLargeError{Limit: c.maxResponseBytes}
	}
	if resp.StatusCode != http.StatusOK {
		retryable := resp.StatusCode == http.StatusTooManyRequests ||
			resp.StatusCode == http.StatusBadGateway ||
			resp.StatusCode == http.StatusServiceUnavailable ||
			resp.StatusCode == http.StatusGatewayTimeout
		return 0, nil, retryable, &HTTPStatusError{StatusCode: resp.StatusCode}
	}
	return resp.StatusCode, body, false, nil
}

func decodeStrictJSON(body []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(body))
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("unexpected trailing JSON data")
	}
	return nil
}

func parseFlexibleInt64(raw json.RawMessage) (int64, bool, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return 0, false, nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return 0, false, err
		}
		v, err := strconv.ParseInt(s, 10, 64)
		return v, err == nil, err
	}
	var v int64
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return 0, false, err
	}
	return v, true, nil
}

func decodeOptionalBase64(s *string) ([]byte, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	return base64.StdEncoding.DecodeString(*s)
}
