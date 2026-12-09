package rehearsal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// newBoundedCmd builds a shell-free command with stdin fed from a string.
func newBoundedCmd(ctx context.Context, bin string, args []string, stdin string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdin = strings.NewReader(stdin)
	return cmd
}

// Throwaway genesis caller used ONLY for unsigned local genesis txs in the
// staging backend. This is the public Phase 1 fixture account already recorded
// in validation/evidence; no private key exists for it or is ever used.
const (
	StagingCallerAddress = "g1us8428u2a5satrlxzagqqa5m6vmuze025anjlj"
	StagingCallerPubKey  = "AmG6kzznyo1uNqWPAYU6wDpsmzQKDaEOrVRaZ08vOyX0"
)

// ErrUnsupportedBackendOp marks operations a backend cannot perform directly
// (staging backend executes seed/migration via genesis txs instead).
var ErrUnsupportedBackendOp = errors.New("operation not supported by this backend")

var gnokeyAddressRegex = regexp.MustCompile(`addr:\s*(g1[0-9a-z]+)`)

// runBounded executes a binary without a shell, with bounded captured output.
func runBounded(ctx context.Context, bin string, args []string, stdin string, timeout time.Duration) (string, error) {
	if timeout <= 0 {
		timeout = 90 * time.Second
	}
	rctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := newBoundedCmd(rctx, bin, args, stdin)
	out := &boundedBuffer{limit: MaxLogBytes}
	cmd.Stdout = out
	cmd.Stderr = out
	err := cmd.Run()
	text := out.String()
	if err != nil {
		return text, fmt.Errorf("%s %s: %w; output tail: %s", bin, strings.Join(args[:min(len(args), 3)], " "), err, tailLines(text, 12))
	}
	if strings.Contains(text, "--= Error =--") {
		return text, fmt.Errorf("%s %s reported an on-chain error", bin, strings.Join(args[:min(len(args), 3)], " "))
	}
	return text, nil
}

// GnokeyBackend runs a single-node rehearsal: one gnodev staging node, package
// deployment and Gno-native MsgCall execution via a throwaway local gnokey key.
type GnokeyBackend struct {
	GnokeyBin string
}

// PrepareKey creates a throwaway key in the isolated home and returns its address.
// Mnemonic/backup output is suppressed (-nobackup) and never persisted to evidence.
func (b *GnokeyBackend) PrepareKey(ctx context.Context, homeDir string) (string, error) {
	if err := os.MkdirAll(homeDir, 0o700); err != nil {
		return "", err
	}
	pw := ThrowawayPassword + "\n" + ThrowawayPassword + "\n"
	if _, err := runBounded(ctx, b.GnokeyBin, []string{"add", "-home", homeDir, "-insecure-password-stdin", "-nobackup", ThrowawayKeyName}, pw, 30*time.Second); err != nil {
		return "", fmt.Errorf("gnokey add throwaway rehearsal key: %w", err)
	}
	out, err := runBounded(ctx, b.GnokeyBin, []string{"list", "-home", homeDir, "-insecure-password-stdin"}, ThrowawayPassword+"\n", 30*time.Second)
	if err != nil {
		return "", fmt.Errorf("gnokey list throwaway rehearsal key: %w", err)
	}
	m := gnokeyAddressRegex.FindStringSubmatch(out)
	if m == nil {
		return "", fmt.Errorf("could not parse throwaway key address from gnokey list output")
	}
	return m[1], nil
}

// StartNode starts an empty gnodev staging node (packages deployed via gnokey).
func (b *GnokeyBackend) StartNode(ctx context.Context, opts NodeStartOptions) (NodeHandle, error) {
	opts.PkgDirArg = ""
	opts.TxsFile = ""
	return startNodeProcess(ctx, opts)
}

// DeployPackage broadcasts a local (loopback-only) MsgAddPackage via gnokey.
func (b *GnokeyBackend) DeployPackage(ctx context.Context, opts DeployOptions) error {
	args := []string{"maketx", "addpkg",
		"-home", opts.HomeDir,
		"-insecure-password-stdin",
		"-remote", opts.RPCAddress,
		"-chainid", "dev",
		"-gas-wanted", GasWanted,
		"-gas-fee", GasFee,
		"-pkgpath", opts.PackagePath,
		"-pkgdir", opts.PackageDir,
		ThrowawayKeyName,
	}
	_, err := runBounded(ctx, opts.GnokeyBin, args, ThrowawayPassword+"\n", 120*time.Second)
	if err != nil {
		return fmt.Errorf("gnokey maketx addpkg %s: %w", opts.PackagePath, err)
	}
	return nil
}

// CallFunc broadcasts a local (loopback-only) MsgCall via gnokey.
func (b *GnokeyBackend) CallFunc(ctx context.Context, opts CallOptions) error {
	args := []string{"maketx", "call",
		"-home", opts.HomeDir,
		"-insecure-password-stdin",
		"-remote", opts.RPCAddress,
		"-chainid", "dev",
		"-gas-wanted", GasWanted,
		"-gas-fee", GasFee,
		"-pkgpath", opts.PackagePath,
		"-func", opts.Func,
	}
	for _, a := range opts.Args {
		args = append(args, "-args", a)
	}
	if opts.Send != "" {
		args = append(args, "-send", opts.Send)
	}
	args = append(args, ThrowawayKeyName)
	_, err := runBounded(ctx, opts.GnokeyBin, args, ThrowawayPassword+"\n", 120*time.Second)
	if err != nil {
		return fmt.Errorf("gnokey maketx call %s.%s: %w", opts.PackagePath, opts.Func, err)
	}
	return nil
}

// StagingBackend runs the two-node genesis-replay rehearsal proven in Phase 1:
// source node (seed txs), capture, stop; target node (migration txs), capture, stop.
// No signing keys exist; genesis txs are unsigned and executed only by the local node.
type StagingBackend struct{}

// PrepareKey returns the throwaway genesis caller (no key material involved).
func (b *StagingBackend) PrepareKey(_ context.Context, _ string) (string, error) {
	return StagingCallerAddress, nil
}

// StartNode starts a gnodev staging node with the configured package dir / txs file.
func (b *StagingBackend) StartNode(ctx context.Context, opts NodeStartOptions) (NodeHandle, error) {
	return startNodeProcess(ctx, opts)
}

// DeployPackage is folded into genesis staging for this backend.
func (b *StagingBackend) DeployPackage(_ context.Context, _ DeployOptions) error {
	return ErrUnsupportedBackendOp
}

// CallFunc is folded into genesis txs for this backend.
func (b *StagingBackend) CallFunc(_ context.Context, _ CallOptions) error {
	return ErrUnsupportedBackendOp
}

// GenesisCall is one unsigned MsgCall in a staging genesis txs file.
type GenesisCall struct {
	PackagePath string   `json:"pkg_path"`
	Func        string   `json:"func"`
	Args        []string `json:"args,omitempty"`
	Send        string   `json:"send,omitempty"`
}

// BuildGenesisTxsFile writes unsigned MsgCall genesis transactions in the exact
// Phase 1 proven JSON format. It never signs and never broadcasts.
func BuildGenesisTxsFile(path, caller, pubKey string, calls []GenesisCall) error {
	if len(calls) == 0 {
		return fmt.Errorf("no genesis calls to write")
	}
	var lines []string
	for _, c := range calls {
		if c.PackagePath == "" || c.Func == "" {
			return fmt.Errorf("genesis call requires pkg_path and func")
		}
		args := c.Args
		if args == nil {
			args = []string{}
		}
		// Empty send is the Phase 1 proven genesis format; "0ugnot" is rejected
		// by the pinned VM amino parser (non-positive coin amount).
		send := c.Send
		doc := map[string]any{
			"tx": map[string]any{
				"msg": []map[string]any{{
					"@type":    "/vm.m_call",
					"caller":   caller,
					"send":     send,
					"pkg_path": c.PackagePath,
					"func":     c.Func,
					"args":     args,
				}},
				"fee": map[string]any{
					"gas_wanted": "2000000",
					"gas_fee":    "1000000ugnot",
				},
				"signatures": []map[string]any{{
					"pub_key":   map[string]any{"@type": "/tm.PubKeySecp256k1", "value": pubKey},
					"signature": "",
				}},
				"memo": "",
			},
		}
		enc, err := json.Marshal(doc)
		if err != nil {
			return err
		}
		lines = append(lines, string(enc))
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}
