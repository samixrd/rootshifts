package rpc

import (
	"bytes"
	"context"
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

const defaultMaxResponseBytes = 16 << 20

var (
	ErrInvalidEndpoint  = errors.New("invalid RPC endpoint")
	ErrInvalidRequest   = errors.New("invalid ABCI query request")
	ErrResponseTooLarge = errors.New("RPC response exceeds size limit")
)

type ChainClient interface {
	Status(ctx context.Context) (Status, error)
	ABCIQuery(ctx context.Context, request ABCIRequest) (ABCIResponse, error)
}

type ABCIRequest struct {
	Path   string
	Data   []byte
	Height int64
	Prove  bool
}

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
	HTTPStatus        int
	RawResponse       json.RawMessage
}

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

type HTTPClient struct {
	endpoint         *url.URL
	client           *http.Client
	maxResponseBytes int64
}

type TransportError struct {
	Err error
}

func (e *TransportError) Error() string {
	return fmt.Sprintf("RPC transport failed: %v", e.Err)
}

func (e *TransportError) Unwrap() error {
	return e.Err
}

type HTTPStatusError struct {
	StatusCode int
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("RPC returned HTTP status %d", e.StatusCode)
}

type ProtocolError struct {
	Err error
}

func (e *ProtocolError) Error() string {
	return fmt.Sprintf("invalid RPC response: %v", e.Err)
}

func (e *ProtocolError) Unwrap() error {
	return e.Err
}

type ResponseTooLargeError struct {
	Limit int64
}

func (e *ResponseTooLargeError) Error() string {
	return fmt.Sprintf("%v (%d bytes)", ErrResponseTooLarge, e.Limit)
}

func (e *ResponseTooLargeError) Is(target error) bool {
	return target == ErrResponseTooLarge
}

type JSONRPCError struct {
	Code    int
	Message string
	Data    json.RawMessage
}

func (e *JSONRPCError) Error() string {
	return fmt.Sprintf("JSON-RPC error %d: %s", e.Code, e.Message)
}

type rpcEnvelope struct {
	Result json.RawMessage `json:"result"`
	Error  *JSONRPCError   `json:"error"`
}

type statusResult struct {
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
}

type queryResult struct {
	Response struct {
		Height       json.RawMessage `json:"height"`
		Key          []byte          `json:"Key"`
		Value        []byte          `json:"Value"`
		Proof        json.RawMessage `json:"proof"`
		ResponseBase json.RawMessage `json:"ResponseBase"`
	} `json:"response"`
}

type responseBase struct {
	Data  []byte          `json:"Data"`
	Error json.RawMessage `json:"Error"`
}

func NewHTTPClient(endpoint string) (*HTTPClient, error) {
	parsed, err := url.ParseRequestURI(endpoint)
	if err != nil || parsed.Host == "" ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("%w: expected an HTTP(S) URL without credentials, query, or fragment", ErrInvalidEndpoint)
	}

	return &HTTPClient{
		endpoint:         parsed,
		client:           &http.Client{Timeout: 20 * time.Second},
		maxResponseBytes: defaultMaxResponseBytes,
	}, nil
}

func (c *HTTPClient) Status(ctx context.Context) (Status, error) {
	endpoint := *c.endpoint
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/status"
	body, statusCode, err := c.request(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return Status{}, err
	}

	var envelope struct {
		Result statusResult  `json:"result"`
		Error  *JSONRPCError `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return Status{}, &ProtocolError{Err: err}
	}
	if envelope.Error != nil {
		return Status{}, envelope.Error
	}

	height, hasHeight, err := parseHeight(envelope.Result.SyncInfo.LatestBlockHeight)
	if err != nil {
		return Status{}, &ProtocolError{Err: fmt.Errorf("parse latest block height: %w", err)}
	}
	if !hasHeight {
		return Status{}, &ProtocolError{Err: errors.New("status response has no latest block height")}
	}
	if envelope.Result.NodeInfo.Network == "" {
		return Status{}, &ProtocolError{Err: errors.New("status response has no chain ID")}
	}

	return Status{
		ChainID:           envelope.Result.NodeInfo.Network,
		NodeVersion:       envelope.Result.NodeInfo.Version,
		BuildVersion:      envelope.Result.BuildVersion,
		LatestBlockHeight: height,
		LatestBlockTime:   envelope.Result.SyncInfo.LatestBlockTime,
		CatchingUp:        envelope.Result.SyncInfo.CatchingUp,
		HTTPStatus:        statusCode,
		RawResponse:       append(json.RawMessage(nil), body...),
	}, nil
}

func (c *HTTPClient) ABCIQuery(ctx context.Context, request ABCIRequest) (ABCIResponse, error) {
	if strings.TrimSpace(request.Path) == "" || request.Height < 0 {
		return ABCIResponse{}, fmt.Errorf("%w: path must be non-empty and height non-negative", ErrInvalidRequest)
	}

	requestBody, err := json.Marshal(struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Method  string `json:"method"`
		Params  struct {
			Path   string `json:"path"`
			Data   []byte `json:"data"`
			Height int64  `json:"height"`
			Prove  bool   `json:"prove"`
		} `json:"params"`
	}{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "abci_query",
		Params: struct {
			Path   string `json:"path"`
			Data   []byte `json:"data"`
			Height int64  `json:"height"`
			Prove  bool   `json:"prove"`
		}{
			Path:   request.Path,
			Data:   request.Data,
			Height: request.Height,
			Prove:  request.Prove,
		},
	})
	if err != nil {
		return ABCIResponse{}, &ProtocolError{Err: fmt.Errorf("encode query request: %w", err)}
	}

	body, statusCode, err := c.request(ctx, http.MethodPost, c.endpoint.String(), bytes.NewReader(requestBody))
	if err != nil {
		return ABCIResponse{}, err
	}

	var envelope rpcEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return ABCIResponse{}, &ProtocolError{Err: err}
	}
	if envelope.Error != nil {
		return ABCIResponse{}, envelope.Error
	}
	if len(envelope.Result) == 0 || string(envelope.Result) == "null" {
		return ABCIResponse{}, &ProtocolError{Err: errors.New("JSON-RPC response has no result")}
	}

	var result queryResult
	if err := json.Unmarshal(envelope.Result, &result); err != nil {
		return ABCIResponse{}, &ProtocolError{Err: err}
	}
	if len(result.Response.ResponseBase) == 0 || string(result.Response.ResponseBase) == "null" {
		return ABCIResponse{}, &ProtocolError{Err: errors.New("ABCI response has no ResponseBase")}
	}
	var responseBase responseBase
	if err := json.Unmarshal(result.Response.ResponseBase, &responseBase); err != nil {
		return ABCIResponse{}, &ProtocolError{Err: fmt.Errorf("decode ResponseBase: %w", err)}
	}
	var responseFields map[string]json.RawMessage
	if err := json.Unmarshal(result.Response.ResponseBase, &responseFields); err != nil {
		return ABCIResponse{}, &ProtocolError{Err: fmt.Errorf("inspect ResponseBase: %w", err)}
	}
	data, hasData := responseFields["Data"]
	hasApplicationError := responseBase.Error != nil && string(responseBase.Error) != "null"
	hasDirectStoreKeyValue := len(result.Response.Key) > 0 && result.Response.Value != nil
	if (!hasData || string(data) == "null") && !hasApplicationError && !hasDirectStoreKeyValue {
		return ABCIResponse{}, &ProtocolError{Err: errors.New("ResponseBase has neither Data nor an application error")}
	}
	responseHeight, hasHeight, err := parseHeight(result.Response.Height)
	if err != nil {
		return ABCIResponse{}, &ProtocolError{Err: fmt.Errorf("parse response height: %w", err)}
	}

	return ABCIResponse{
		RequestedHeight:   request.Height,
		ResponseHeight:    responseHeight,
		HasResponseHeight: hasHeight,
		ResponseHeightRaw: append(json.RawMessage(nil), result.Response.Height...),
		Key:               append([]byte(nil), result.Response.Key...),
		Value:             append([]byte(nil), result.Response.Value...),
		Data:              append([]byte(nil), responseBase.Data...),
		Proof:             append(json.RawMessage(nil), result.Response.Proof...),
		ApplicationError:  append(json.RawMessage(nil), responseBase.Error...),
		HTTPStatus:        statusCode,
		RawResponse:       append(json.RawMessage(nil), body...),
	}, nil
}

func (c *HTTPClient) request(ctx context.Context, method, endpoint string, body io.Reader) ([]byte, int, error) {
	request, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, 0, &ProtocolError{Err: err}
	}
	if method == http.MethodPost {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.client.Do(request)
	if err != nil {
		return nil, 0, &TransportError{Err: err}
	}
	defer response.Body.Close()

	data, err := io.ReadAll(io.LimitReader(response.Body, c.maxResponseBytes+1))
	if err != nil {
		return nil, response.StatusCode, &TransportError{Err: err}
	}
	if int64(len(data)) > c.maxResponseBytes {
		return nil, response.StatusCode, &ResponseTooLargeError{Limit: c.maxResponseBytes}
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, response.StatusCode, &HTTPStatusError{StatusCode: response.StatusCode}
	}
	return data, response.StatusCode, nil
}

func parseHeight(raw json.RawMessage) (int64, bool, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, false, nil
	}

	value := string(raw)
	if raw[0] == '"' {
		if err := json.Unmarshal(raw, &value); err != nil {
			return 0, false, err
		}
	}
	height, err := strconv.ParseInt(value, 10, 64)
	if err != nil || height < 0 {
		if err == nil {
			err = errors.New("height must be non-negative")
		}
		return 0, true, err
	}
	return height, true, nil
}
