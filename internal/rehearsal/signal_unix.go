//go:build !windows

package rehearsal

import (
	"os"
	"syscall"
)

// terminateProcess sends SIGTERM for graceful shutdown.
func terminateProcess(p *os.Process) {
	_ = p.Signal(syscall.SIGTERM)
}
