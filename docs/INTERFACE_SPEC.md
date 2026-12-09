# Interface Specifications

## ChainClient

```go
type ChainClient interface {
	Status(ctx context.Context) (Status, error)
	ABCIQuery(ctx context.Context, request ABCIRequest) (ABCIResponse, error)
}
```

`ABCIRequest` includes path, base64 or raw data policy, requested height, prove flag, and timeout. `ABCIResponse` preserves key, value, proof, response height, and application `ResponseBase.Error`.

## Snapshot Engine

```go
type Snapshotter interface {
	Capture(ctx context.Context, request CaptureRequest) (Snapshot, error)
}
```

Snapshot status is never inferred from an empty object set.

## Analyzer

```go
type Rule interface {
	ID() string
	Evaluate(ctx context.Context, input RuleInput) Finding
}
```

Rules are pure and deterministic for the same input. Evidence is required for pass, fail, and review.

## Migration Adapter

```go
type AdapterManifest struct {
	ID, Version, SHA256 string
	SourcePackages []string
	TargetPackages []string
	Parameters map[string]json.RawMessage
}
```

Execution protocol is deferred to implementation; no adapter can emit a pass result as unverified engine evidence.
