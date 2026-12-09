//go:build windows

package rehearsal

import "os"

// terminateProcess asks the OS to terminate the process (no SIGTERM on Windows;
// local node holds only disposable temp state, so termination is safe).
func terminateProcess(p *os.Process) {
	_ = p.Kill()
}
