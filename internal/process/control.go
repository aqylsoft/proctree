// Package process provides process control functions.
package process

import (
	"os/exec"
	"strconv"
	"syscall"

	"proctree/internal/collector"
)

// Kill sends a signal to terminate a process.
// If force is true, SIGKILL is sent; otherwise SIGTERM.
func Kill(pid int32, force bool) error {
	sig := syscall.SIGTERM
	if force {
		sig = syscall.SIGKILL
	}
	return syscall.Kill(int(pid), sig)
}

// KillGroup kills all processes in a group.
// Returns the count of killed and failed processes.
func KillGroup(g *collector.ProcGroup, force bool) (killed, failed int) {
	for _, p := range g.Procs {
		if err := Kill(p.PID, force); err != nil {
			failed++
		} else {
			killed++
		}
	}
	return
}

// SetMemoryLimit sets the address space limit for a process using prlimit.
func SetMemoryLimit(pid int32, limitMB int64) error {
	limitBytes := limitMB * 1024 * 1024
	cmd := exec.Command("prlimit",
		"--pid", strconv.Itoa(int(pid)),
		"--as="+strconv.FormatInt(limitBytes, 10)+":",
	)
	return cmd.Run()
}

// SetGroupMemoryLimit sets memory limits for all processes in a group.
// Returns the count of successful and failed operations.
func SetGroupMemoryLimit(g *collector.ProcGroup, limitMB int64) (success, failed int) {
	for _, p := range g.Procs {
		if err := SetMemoryLimit(p.PID, limitMB); err != nil {
			failed++
		} else {
			success++
		}
	}
	return
}
