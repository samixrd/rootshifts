package rehearsal

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/samixrd/rootshifts/internal/chain"
)

// boundedBuffer is a concurrency-safe capped log buffer.
type boundedBuffer struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	room := b.limit - b.buf.Len()
	if room <= 0 {
		b.truncated = true
		return len(p), nil
	}
	if len(p) > room {
		b.buf.Write(p[:room])
		b.truncated = true
	} else {
		b.buf.Write(p)
	}
	return len(p), nil
}

func (b *boundedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.buf.String()
	if b.truncated {
		s += "\n[... log truncated at bound ...]"
	}
	return s
}

// nodeProcess owns a single gnodev staging subprocess.
type nodeProcess struct {
	cmd     *exec.Cmd
	rpcAddr string
	logs    *boundedBuffer
	exited  chan struct{} // closed exactly once when the process exits
	waitErr error
}

func (n *nodeProcess) RPCAddress() string { return n.rpcAddr }

func (n *nodeProcess) Logs() string {
	if n == nil || n.logs == nil {
		return ""
	}
	return n.logs.String()
}

// Stop terminates the node gracefully, escalating to a kill after grace.
// Safe to call multiple times concurrently or sequentially.
func (n *nodeProcess) Stop(ctx context.Context) error {
	if n == nil || n.cmd == nil || n.cmd.Process == nil {
		return nil
	}
	select {
	case <-n.exited:
		return nil
	default:
	}
	terminateProcess(n.cmd.Process)
	grace := time.NewTimer(10 * time.Second)
	defer grace.Stop()
	select {
	case <-n.exited:
		return nil
	case <-ctx.Done():
		_ = n.cmd.Process.Kill()
		<-n.exited
		return ctx.Err()
	case <-grace.C:
		_ = n.cmd.Process.Kill()
		<-n.exited
		return fmt.Errorf("gnodev pid %d required forced kill after graceful timeout", n.cmd.Process.Pid)
	}
}

// startNodeProcess launches gnodev staging bound to loopback only and waits
// for RPC readiness, failing fast if the process exits early.
func startNodeProcess(ctx context.Context, opts NodeStartOptions) (*nodeProcess, error) {
	host, _, err := net.SplitHostPort(opts.RPCAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid RPC address %q: %w", opts.RPCAddress, err)
	}
	if host != "127.0.0.1" {
		return nil, fmt.Errorf("refusing non-loopback gnodev RPC listener %q", opts.RPCAddress)
	}
	// Port-collision preflight: fail fast if something already listens there.
	if conn, derr := net.DialTimeout("tcp", opts.RPCAddress, 300*time.Millisecond); derr == nil {
		_ = conn.Close()
		return nil, fmt.Errorf("port collision: %s already has a listener", opts.RPCAddress)
	}

	homeDir := opts.HomeDir
	if opts.EmptyHome {
		homeDir = "" // Phase 1 proven: avoids creating/logging a default mnemonic key
	}
	args := []string{"staging",
		"-home", homeDir,
		"-root", opts.GnoRoot,
		"-no-examples", "-no-web", "-no-watch", "-unsafe-api=false",
		"-node-rpc-listener", opts.RPCAddress,
	}
	funds := opts.CallerBalance
	if funds == "" {
		funds = DefaultCallerFunds
	}
	if opts.CallerAddress != "" && opts.CallerAddress != DefaultDeployAddress {
		args = append(args, "-add-account", opts.CallerAddress+"="+funds)
	}
	// Always premine the pinned default deploy-key account: gnodev imports it
	// silently, whereas any other deploy key makes it CREATE a default key and
	// log a mnemonic (verified experimentally on v1.8.0-rc.1). This is the
	// public Phase 1 fixture account; no private key is involved.
	args = append(args, "-add-account", DefaultDeployAddress+"="+funds, "-deploy-key", DefaultDeployAddress)
	if opts.TxsFile != "" {
		args = append(args, "-txs-file", opts.TxsFile)
	}
	if opts.PkgDirArg != "" {
		args = append(args, opts.PkgDirArg)
	}
	wait := opts.ReadinessWait
	if wait <= 0 {
		wait = DefaultReadinessTimeout
	}

	cmd := exec.Command(opts.GnodevBin, args...)
	if opts.WorkDir != "" {
		cmd.Dir = opts.WorkDir
	}
	logs := &boundedBuffer{limit: MaxLogBytes}
	cmd.Stdout = logs
	cmd.Stderr = logs
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start gnodev %q: %w", opts.GnodevBin, err)
	}
	np := &nodeProcess{cmd: cmd, rpcAddr: opts.RPCAddress, logs: logs, exited: make(chan struct{})}
	go func() {
		np.waitErr = cmd.Wait()
		close(np.exited)
	}()

	client, err := chain.NewHTTPClient("http://"+opts.RPCAddress, chain.WithTimeout(2*time.Second))
	if err != nil {
		_ = np.Stop(context.Background())
		return nil, err
	}
	deadline := time.Now().Add(wait)
	var statusOKSince time.Time
	for {
		select {
		case <-np.exited:
			return nil, fmt.Errorf("gnodev exited before RPC readiness (err=%v); log tail:\n%s", np.waitErr, tailLines(logs.String(), 20))
		default:
		}
		if ctx.Err() != nil {
			_ = np.Stop(context.Background())
			return nil, ctx.Err()
		}
		if time.Now().After(deadline) {
			_ = np.Stop(context.Background())
			return nil, fmt.Errorf("gnodev RPC not ready within %s at %s; log tail:\n%s", wait, opts.RPCAddress, tailLines(logs.String(), 20))
		}
		st, serr := client.Status(ctx)
		if serr == nil && st.ChainID != "" {
			if statusOKSince.IsZero() {
				statusOKSince = time.Now()
			}
			if strings.Contains(logs.String(), "mnemonic") {
				_ = np.Stop(context.Background())
				return nil, fmt.Errorf("refusing to continue: gnodev log contains mnemonic material")
			}
			// /status can become ready marginally before staging finishes
			// eager-loading packages/genesis txs; prefer the node's own
			// ready line, falling back to sustained status after 10s.
			logReady := strings.Contains(logs.String(), "node is ready")
			if logReady || time.Since(statusOKSince) > 10*time.Second {
				return np, nil
			}
		}
		select {
		case <-ctx.Done():
			_ = np.Stop(context.Background())
			return nil, ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func tailLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[len(lines)-n:], "\n")
}
