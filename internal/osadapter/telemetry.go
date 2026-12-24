package osadapter

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// ProcessInfo represents a live Linux process inspected safely from /proc without shell calls.
type ProcessInfo struct {
	PID     int     `json:"pid"`
	Name    string  `json:"name"`
	State   string  `json:"state"`
	RSSMB   float64 `json:"rss_mb"`
	Cmdline string  `json:"cmdline"`
}

// BatteryInfo summarizes a battery/AC supply entry from /sys/class/power_supply.
type BatteryInfo struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	Capacity int    `json:"capacity_pct"`
}

// ThermalInfo summarizes a thermal sensor reading from /sys/class/thermal.
type ThermalInfo struct {
	Zone  string  `json:"zone"`
	Type  string  `json:"type"`
	TempC float64 `json:"temp_c"`
}

// PowerThermalSnapshot combines battery and thermal zone telemetry.
type PowerThermalSnapshot struct {
	Batteries []BatteryInfo `json:"batteries"`
	Thermals  []ThermalInfo `json:"thermals"`
}

// TopProcesses inspects /proc and returns the top processes sorted by resident RAM usage.
func TopProcesses(limit int) []ProcessInfo {
	if limit <= 0 || limit > 100 {
		limit = 15
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	var procs []ProcessInfo
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(ent.Name())
		if err != nil || pid <= 0 {
			continue
		}
		statusBytes, err := os.ReadFile(filepath.Join("/proc", ent.Name(), "status"))
		if err != nil {
			continue
		}
		var name, state string
		var rssKB uint64
		for _, line := range strings.Split(string(statusBytes), "\n") {
			if strings.HasPrefix(line, "Name:") {
				name = strings.TrimSpace(strings.TrimPrefix(line, "Name:"))
			} else if strings.HasPrefix(line, "State:") {
				state = strings.TrimSpace(strings.TrimPrefix(line, "State:"))
				if f := strings.Fields(state); len(f) > 0 {
					state = f[0]
				}
			} else if strings.HasPrefix(line, "VmRSS:") {
				f := strings.Fields(line)
				if len(f) >= 2 {
					rssKB, _ = strconv.ParseUint(f[1], 10, 64)
				}
			}
		}
		if name == "" {
			continue
		}
		cmd := name
		if rawCmd, err := os.ReadFile(filepath.Join("/proc", ent.Name(), "cmdline")); err == nil && len(rawCmd) > 0 {
			cmd = strings.TrimSpace(strings.ReplaceAll(string(rawCmd), "\x00", " "))
			if len(cmd) > 96 {
				cmd = cmd[:96] + "…"
			}
		}
		procs = append(procs, ProcessInfo{
			PID:     pid,
			Name:    name,
			State:   state,
			RSSMB:   float64(rssKB) / 1024.0,
			Cmdline: cmd,
		})
	}
	sort.Slice(procs, func(i, j int) bool {
		if procs[i].RSSMB != procs[j].RSSMB {
			return procs[i].RSSMB > procs[j].RSSMB
		}
		return procs[i].PID < procs[j].PID
	})
	if len(procs) > limit {
		procs = procs[:limit]
	}
	return procs
}

// ReadPowerThermal inspects /sys/class/power_supply and /sys/class/thermal safely (read-only).
func ReadPowerThermal() PowerThermalSnapshot {
	snap := PowerThermalSnapshot{}
	if psEntries, err := os.ReadDir("/sys/class/power_supply"); err == nil {
		for _, e := range psEntries {
			dir := filepath.Join("/sys/class/power_supply", e.Name())
			capStr, err := os.ReadFile(filepath.Join(dir, "capacity"))
			if err != nil {
				continue
			}
			capVal, err := strconv.Atoi(strings.TrimSpace(string(capStr)))
			if err != nil {
				continue
			}
			status := "unknown"
			if st, err := os.ReadFile(filepath.Join(dir, "status")); err == nil {
				status = strings.TrimSpace(string(st))
			}
			snap.Batteries = append(snap.Batteries, BatteryInfo{
				Name:     e.Name(),
				Status:   status,
				Capacity: capVal,
			})
		}
	}
	if tzEntries, err := os.ReadDir("/sys/class/thermal"); err == nil {
		for _, e := range tzEntries {
			if !strings.HasPrefix(e.Name(), "thermal_zone") {
				continue
			}
			dir := filepath.Join("/sys/class/thermal", e.Name())
			rawTemp, err := os.ReadFile(filepath.Join(dir, "temp"))
			if err != nil {
				continue
			}
			milli, err := strconv.ParseFloat(strings.TrimSpace(string(rawTemp)), 64)
			if err != nil || milli <= -50000 || milli >= 200000 {
				continue
			}
			zType := e.Name()
			if rt, err := os.ReadFile(filepath.Join(dir, "type")); err == nil {
				zType = strings.TrimSpace(string(rt))
			}
			snap.Thermals = append(snap.Thermals, ThermalInfo{
				Zone:  e.Name(),
				Type:  zType,
				TempC: milli / 1000.0,
			})
		}
	}
	return snap
}

// FormatPowerThermal renders a human-readable summary.
func (s PowerThermalSnapshot) Format() string {
	var b strings.Builder
	b.WriteString("=== Battery & Thermal Sensors ===\n")
	if len(s.Batteries) == 0 {
		b.WriteString("Batteries: none detected (desktop / VM / AC only)\n")
	} else {
		for _, bat := range s.Batteries {
			fmt.Fprintf(&b, "Battery %s: %d%% (%s)\n", bat.Name, bat.Capacity, bat.Status)
		}
	}
	if len(s.Thermals) == 0 {
		b.WriteString("Thermal zones: none exposed by kernel/hypervisor\n")
	} else {
		b.WriteString("Temperatures:\n")
		for _, t := range s.Thermals {
			fmt.Fprintf(&b, "  %-18s (%s): %.1f°C\n", t.Type, t.Zone, t.TempC)
		}
	}
	return b.String()
}
