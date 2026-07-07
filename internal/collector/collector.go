// Package collector provides process data collection and aggregation.
package collector

import (
	"fmt"
	"sort"
	"strings"

	"proctree/internal/category"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"
)

// ProcInfo holds information about a single process.
type ProcInfo struct {
	PID      int32
	Name     string
	Cmdline  string
	RSS      uint64
	CPU      float64
	Category category.Category
}

// ProcGroup represents a group of processes with the same name.
type ProcGroup struct {
	Name     string
	Procs    []*ProcInfo
	TotalMem uint64
	TotalCPU float64
	Category category.Category
	Expanded bool
}

// ProcData holds the collected process data and system information.
type ProcData struct {
	Groups   []*ProcGroup
	AllProcs []*ProcInfo
	Total    uint64
	SysMem   uint64
	CPUPct   float64
}

// Collect gathers process information from the system.
func Collect() *ProcData {
	d := &ProcData{
		AllProcs: make([]*ProcInfo, 0),
	}

	if vm, err := mem.VirtualMemory(); err == nil && vm != nil {
		d.SysMem = vm.Total
	}

	if cpuPcts, err := cpu.Percent(0, false); err == nil && len(cpuPcts) > 0 {
		d.CPUPct = cpuPcts[0]
	}

	procs, err := process.Processes()
	if err != nil {
		return d
	}

	groupMap := make(map[string]*ProcGroup)

	for _, p := range procs {
		name, err := p.Name()
		if err != nil || name == "" {
			name = fmt.Sprintf("pid-%d", p.Pid)
		}

		var rss uint64
		if mi, err := p.MemoryInfo(); err == nil && mi != nil {
			rss = mi.RSS
		}

		// Skip processes with minimal memory (< 1MB RAM)
		if rss < 1024*1024 {
			continue
		}

		cpuPct := 0.0

		// Get command line for more details (only for significant processes)
		cmdline := ""
		if rss > 5*1024*1024 {
			if cmdSlice, err := p.CmdlineSlice(); err == nil && len(cmdSlice) > 0 {
				if len(cmdSlice) > 1 {
					cmdline = strings.Join(cmdSlice[1:], " ")
				} else {
					cmdline = cmdSlice[0]
				}
				if len(cmdline) > 60 {
					cmdline = cmdline[:57] + "..."
				}
			}
		}

		info := &ProcInfo{
			PID:      p.Pid,
			Name:     name,
			Cmdline:  cmdline,
			RSS:      rss,
			CPU:      cpuPct,
			Category: category.Categorize(name),
		}

		d.AllProcs = append(d.AllProcs, info)
		d.Total += rss

		if g, ok := groupMap[name]; ok {
			g.Procs = append(g.Procs, info)
			g.TotalMem += rss
			g.TotalCPU += cpuPct
		} else {
			groupMap[name] = &ProcGroup{
				Name:     name,
				Procs:    []*ProcInfo{info},
				TotalMem: rss,
				TotalCPU: cpuPct,
				Category: info.Category,
			}
		}
	}

	for _, g := range groupMap {
		sort.Slice(g.Procs, func(i, j int) bool {
			return g.Procs[i].RSS > g.Procs[j].RSS
		})
		d.Groups = append(d.Groups, g)
	}

	sort.Slice(d.Groups, func(i, j int) bool {
		return d.Groups[i].TotalMem > d.Groups[j].TotalMem
	})

	return d
}

// FilterByCategory returns groups matching the specified category.
func (d *ProcData) FilterByCategory(cat category.Category) []*ProcGroup {
	if cat == category.All {
		return d.Groups
	}

	var filtered []*ProcGroup
	for _, g := range d.Groups {
		if g.Category == cat {
			filtered = append(filtered, g)
		}
	}
	return filtered
}

// CountByCategory returns process counts per category.
func (d *ProcData) CountByCategory() map[category.Category]int {
	counts := make(map[category.Category]int)
	for _, p := range d.AllProcs {
		counts[p.Category]++
	}
	counts[category.All] = len(d.AllProcs)
	return counts
}

// MemByCategory returns total memory usage per category.
func (d *ProcData) MemByCategory() map[category.Category]uint64 {
	m := make(map[category.Category]uint64)
	for _, p := range d.AllProcs {
		m[p.Category] += p.RSS
	}
	return m
}

// TopByMemory returns the top n groups by memory usage.
func (d *ProcData) TopByMemory(n int) []*ProcGroup {
	if n > len(d.Groups) {
		n = len(d.Groups)
	}
	return d.Groups[:n]
}
