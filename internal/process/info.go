package process

import (
	"fmt"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/process"
)

// GetInfo fetches detailed information about a process.
func GetInfo(pid int32) string {
	p, err := process.NewProcess(pid)
	if err != nil {
		return fmt.Sprintf("Error: %v", err)
	}

	var lines []string

	name, _ := p.Name()
	lines = append(lines, fmt.Sprintf("Name:     %s", name))
	lines = append(lines, fmt.Sprintf("PID:      %d", pid))

	if ppid, err := p.Ppid(); err == nil {
		lines = append(lines, fmt.Sprintf("PPID:     %d", ppid))
	}

	if username, err := p.Username(); err == nil {
		lines = append(lines, fmt.Sprintf("User:     %s", username))
	}

	if status, err := p.Status(); err == nil {
		lines = append(lines, fmt.Sprintf("Status:   %v", status))
	}

	if createTime, err := p.CreateTime(); err == nil {
		started := time.UnixMilli(createTime)
		uptime := time.Since(started).Round(time.Second)
		lines = append(lines, fmt.Sprintf("Started:  %s", started.Format("2006-01-02 15:04:05")))
		lines = append(lines, fmt.Sprintf("Uptime:   %s", uptime))
	}

	if exe, err := p.Exe(); err == nil {
		lines = append(lines, fmt.Sprintf("Exe:      %s", exe))
	}

	if cwd, err := p.Cwd(); err == nil {
		lines = append(lines, fmt.Sprintf("Cwd:      %s", cwd))
	}

	if mem, err := p.MemoryInfo(); err == nil && mem != nil {
		lines = append(lines, fmt.Sprintf("RSS:      %s", humanBytes(mem.RSS)))
		lines = append(lines, fmt.Sprintf("VMS:      %s", humanBytes(mem.VMS)))
	}

	if threads, err := p.NumThreads(); err == nil {
		lines = append(lines, fmt.Sprintf("Threads:  %d", threads))
	}

	if fds, err := p.NumFDs(); err == nil {
		lines = append(lines, fmt.Sprintf("Open FDs: %d", fds))
	}

	if cmdline, err := p.Cmdline(); err == nil && cmdline != "" {
		if len(cmdline) > 80 {
			cmdline = cmdline[:77] + "..."
		}
		lines = append(lines, fmt.Sprintf("Cmdline:  %s", cmdline))
	}

	return strings.Join(lines, "\n")
}

func humanBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%dB", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f%ciB", float64(b)/float64(div), "KMGTPE"[exp])
}
