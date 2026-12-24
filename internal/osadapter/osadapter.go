package osadapter

import (
	"bufio"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

//go:embed profiles/*.json
var embeddedProfiles embed.FS

// CommandTemplate is a declarative, shell-free argv template for a distro adapter.
type CommandTemplate struct {
	Bin          string   `json:"bin"`
	Args         []string `json:"args"`
	RequiresRoot bool     `json:"requires_root"`
}

// DistroProfile defines an extensible distribution mapping loaded without rewriting core code.
type DistroProfile struct {
	ID             string                     `json:"id"`
	DisplayName    string                     `json:"display_name"`
	MatchIDs       []string                   `json:"match_ids"`
	PackageManager string                     `json:"package_manager"`
	InitSystem     string                     `json:"init_system"`
	Commands       map[string]CommandTemplate `json:"commands"`
	NotesEN        string                     `json:"notes_en"`
	NotesFA        string                     `json:"notes_fa"`
}

// MountInfo describes a detected storage mount point.
type MountInfo struct {
	Device     string `json:"device"`
	MountPoint string `json:"mount_point"`
	FSType     string `json:"fs_type"`
	TotalBytes uint64 `json:"total_bytes"`
	FreeBytes  uint64 `json:"free_bytes"`
	UsedBytes  uint64 `json:"used_bytes"`
	UsedPct    float64 `json:"used_pct"`
	LabelHint  string `json:"label_hint,omitempty"`
}

// HardwareSnapshot reports live OS resource usage for monitoring and planner decisions.
type HardwareSnapshot struct {
	Timestamp    string      `json:"timestamp"`
	CPUModel     string      `json:"cpu_model"`
	CPUCores     int         `json:"cpu_cores"`
	LoadAvg1     float64     `json:"load_avg_1"`
	LoadAvg5     float64     `json:"load_avg_5"`
	LoadAvg15    float64     `json:"load_avg_15"`
	MemTotalMB   uint64      `json:"mem_total_mb"`
	MemAvailMB   uint64      `json:"mem_avail_mb"`
	MemUsedMB    uint64      `json:"mem_used_mb"`
	MemUsedPct   float64     `json:"mem_used_pct"`
	SwapTotalMB  uint64      `json:"swap_total_mb"`
	SwapFreeMB   uint64      `json:"swap_free_mb"`
	RSProcessRSS uint64      `json:"rs_process_rss_mb"`
	UptimeSec    uint64      `json:"uptime_sec"`
	Disks        []MountInfo `json:"disks"`
}

// SystemContext captures live environment metadata used by planner, KB, and UI.
type SystemContext struct {
	DistroID        string           `json:"distro_id"`
	DistroLike      string           `json:"distro_like"`
	PrettyName      string           `json:"pretty_name"`
	VersionID       string           `json:"version_id"`
	KernelVersion   string           `json:"kernel_version"`
	Architecture    string           `json:"architecture"`
	Hostname        string           `json:"hostname"`
	Username        string           `json:"username"`
	HomeDir         string           `json:"home_dir"`
	IsRoot          bool             `json:"is_root"`
	CanSudo         bool             `json:"can_sudo"`
	Shell           string           `json:"shell"`
	DesktopEnv      string           `json:"desktop_env"`
	DisplayServer   string           `json:"display_server"`
	PackageManager  string           `json:"package_manager"`
	InitSystem      string           `json:"init_system"`
	HasNetworkMgr   bool             `json:"has_nmcli"`
	HasIW           bool             `json:"has_iw"`
	ActiveServices  []string         `json:"active_services,omitempty"`
	Mounts          []MountInfo      `json:"mounts"`
	Profile         DistroProfile    `json:"profile"`
	Hardware        HardwareSnapshot `json:"hardware"`
	LoadedProfiles  []string         `json:"loaded_profiles"`
}

// Registry stores embedded and user-supplied distro profiles.
type Registry struct {
	Profiles map[string]DistroProfile
}

// LoadRegistry loads embedded distro profiles and merges custom JSON profiles from extraDir.
func LoadRegistry(extraDir string) (*Registry, error) {
	reg := &Registry{Profiles: make(map[string]DistroProfile)}
	entries, err := embeddedProfiles.ReadDir("profiles")
	if err != nil {
		return nil, fmt.Errorf("read embedded distro profiles: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		raw, err := embeddedProfiles.ReadFile("profiles/" + e.Name())
		if err != nil {
			continue
		}
		var p DistroProfile
		if err := json.Unmarshal(raw, &p); err == nil && p.ID != "" {
			reg.Profiles[p.ID] = p
		}
	}
	if extraDir != "" {
		if files, err := os.ReadDir(extraDir); err == nil {
			for _, f := range files {
				if f.IsDir() || filepath.Ext(f.Name()) != ".json" {
					continue
				}
				raw, err := os.ReadFile(filepath.Join(extraDir, f.Name()))
				if err != nil {
					continue
				}
				var p DistroProfile
				if err := json.Unmarshal(raw, &p); err == nil && p.ID != "" {
					reg.Profiles[p.ID] = p
				}
			}
		}
	}
	return reg, nil
}

// Match selects the best DistroProfile matching distroID, ID_LIKE, or override.
func (r *Registry) Match(override, distroID, distroLike string) DistroProfile {
	if override != "" {
		if p, ok := r.Profiles[strings.ToLower(override)]; ok {
			return p
		}
	}
	candidates := []string{strings.ToLower(distroID)}
	for _, tok := range strings.Fields(strings.ToLower(distroLike)) {
		candidates = append(candidates, tok)
	}
	for _, c := range candidates {
		if p, ok := r.Profiles[c]; ok {
			return p
		}
		for _, p := range r.Profiles {
			for _, m := range p.MatchIDs {
				if strings.ToLower(m) == c {
					return p
				}
			}
		}
	}
	if p, ok := r.Profiles["generic"]; ok {
		return p
	}
	return DistroProfile{ID: "generic", DisplayName: "Generic Linux", Commands: map[string]CommandTemplate{}}
}

// ProfileIDs returns sorted available distro adapter IDs.
func (r *Registry) ProfileIDs() []string {
	ids := make([]string, 0, len(r.Profiles))
	for id := range r.Profiles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// ResolveCommand renders a declarative command template using validated parameter values.
func (p DistroProfile) ResolveCommand(key string, params map[string]string) (bin string, args []string, requiresRoot bool, ok bool) {
	tpl, exists := p.Commands[key]
	if !exists || tpl.Bin == "" {
		return "", nil, false, false
	}
	outArgs := make([]string, 0, len(tpl.Args))
	for _, a := range tpl.Args {
		rendered := a
		for k, v := range params {
			rendered = strings.ReplaceAll(rendered, "{{"+k+"}}", v)
		}
		if strings.Contains(rendered, "{{") {
			return "", nil, false, false
		}
		outArgs = append(outArgs, rendered)
	}
	return tpl.Bin, outArgs, tpl.RequiresRoot, true
}

// DetectSystem inspects the live Linux host without invoking any shell.
func DetectSystem(reg *Registry, distroOverride string) SystemContext {
	osr := readOSRelease()
	distroID := osr["ID"]
	distroLike := osr["ID_LIKE"]
	if distroID == "" {
		distroID = "linux"
	}

	profile := reg.Match(distroOverride, distroID, distroLike)
	hw := ReadHardwareSnapshot()
	hostname, _ := os.Hostname()
	u, _ := user.Current()
	username := "unknown"
	homeDir, _ := os.UserHomeDir()
	if u != nil {
		username = u.Username
		if homeDir == "" {
			homeDir = u.HomeDir
		}
	}

	_, errNmcli := exec.LookPath("nmcli")
	_, errIW := exec.LookPath("iw")
	_, errSudo := exec.LookPath("sudo")

	displayServer := "tty"
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		displayServer = "wayland"
	} else if os.Getenv("DISPLAY") != "" {
		displayServer = "x11"
	}

	desktop := os.Getenv("XDG_CURRENT_DESKTOP")
	if desktop == "" {
		desktop = os.Getenv("DESKTOP_SESSION")
	}

	return SystemContext{
		DistroID:       distroID,
		DistroLike:     distroLike,
		PrettyName:     firstNonEmpty(osr["PRETTY_NAME"], profile.DisplayName, "Linux"),
		VersionID:      osr["VERSION_ID"],
		KernelVersion:  readKernelRelease(),
		Architecture:   runtime.GOARCH,
		Hostname:       hostname,
		Username:       username,
		HomeDir:        homeDir,
		IsRoot:         os.Geteuid() == 0,
		CanSudo:        errSudo == nil,
		Shell:          os.Getenv("SHELL"),
		DesktopEnv:     desktop,
		DisplayServer:  displayServer,
		PackageManager: profile.PackageManager,
		InitSystem:     profile.InitSystem,
		HasNetworkMgr:  errNmcli == nil,
		HasIW:          errIW == nil,
		ActiveServices: detectCoreServices(),
		Mounts:         hw.Disks,
		Profile:        profile,
		Hardware:       hw,
		LoadedProfiles: reg.ProfileIDs(),
	}
}

// ReadHardwareSnapshot collects live CPU, memory, load, RS RSS, uptime, and disk metrics from /proc.
func ReadHardwareSnapshot() HardwareSnapshot {
	memTotal, memAvail, swapTotal, swapFree := readMemInfo()
	usedMem := uint64(0)
	if memTotal >= memAvail {
		usedMem = memTotal - memAvail
	}
	memPct := 0.0
	if memTotal > 0 {
		memPct = float64(usedMem) * 100.0 / float64(memTotal)
	}
	l1, l5, l15 := readLoadAvg()

	return HardwareSnapshot{
		Timestamp:    time.Now().UTC().Format(time.RFC3339),
		CPUModel:     readCPUModel(),
		CPUCores:     runtime.NumCPU(),
		LoadAvg1:     l1,
		LoadAvg5:     l5,
		LoadAvg15:    l15,
		MemTotalMB:   memTotal / 1024,
		MemAvailMB:   memAvail / 1024,
		MemUsedMB:    usedMem / 1024,
		MemUsedPct:   memPct,
		SwapTotalMB:  swapTotal / 1024,
		SwapFreeMB:   swapFree / 1024,
		RSProcessRSS: readSelfRSSMB(),
		UptimeSec:    readUptimeSec(),
		Disks:        readMounts(),
	}
}

// ResolveDriveHint maps Windows-style drive hints (e.g. "D") to likely Linux mount points.
func ResolveDriveHint(mounts []MountInfo, driveLetter, homeDir string) (resolved string, candidates []string, note string) {
	dl := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(driveLetter), ":"))
	for _, m := range mounts {
		mpLower := strings.ToLower(m.MountPoint)
		if strings.Contains(mpLower, "/"+dl) || strings.Contains(mpLower, "drive_"+dl) ||
			strings.Contains(mpLower, "data") || strings.Contains(mpLower, "/mnt/") ||
			strings.Contains(mpLower, "/media/") || m.FSType == "ntfs" || m.FSType == "ntfs3" || m.FSType == "fuseblk" || m.FSType == "vfat" {
			candidates = append(candidates, m.MountPoint)
		}
	}
	if len(candidates) == 1 {
		return candidates[0], candidates, fmt.Sprintf("Mapped Windows drive %s: to mounted volume %s", strings.ToUpper(dl), candidates[0])
	}
	if len(candidates) > 1 {
		return "", candidates, fmt.Sprintf("Multiple candidate mounts found for drive %s:; please choose explicitly.", strings.ToUpper(dl))
	}
	if homeDir != "" {
		return "", []string{homeDir}, fmt.Sprintf("Linux does not use drive letters like %s:. No matching external/NTFS mount was detected; you can search inside %s or specify a mount path.", strings.ToUpper(dl), homeDir)
	}
	return "", nil, fmt.Sprintf("Linux does not use drive letters like %s:.", strings.ToUpper(dl))
}

func readOSRelease() map[string]string {
	res := map[string]string{}
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return res
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.Trim(v, `"`)
		res[k] = v
	}
	return res
}

func readKernelRelease() string {
	data, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(data))
}

func readCPUModel() string {
	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return runtime.GOARCH
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "model name") || strings.HasPrefix(line, "Hardware") {
			if _, v, ok := strings.Cut(line, ":"); ok {
				return strings.TrimSpace(v)
			}
		}
	}
	return runtime.GOARCH
}

func readMemInfo() (memTotal, memAvail, swapTotal, swapFree uint64) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 {
			continue
		}
		val, _ := strconv.ParseUint(fields[1], 10, 64)
		switch fields[0] {
		case "MemTotal:":
			memTotal = val
		case "MemAvailable:":
			memAvail = val
		case "SwapTotal:":
			swapTotal = val
		case "SwapFree:":
			swapFree = val
		}
	}
	return
}

func readLoadAvg() (l1, l5, l15 float64) {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return
	}
	fields := strings.Fields(string(data))
	if len(fields) >= 3 {
		l1, _ = strconv.ParseFloat(fields[0], 64)
		l5, _ = strconv.ParseFloat(fields[1], 64)
		l15, _ = strconv.ParseFloat(fields[2], 64)
	}
	return
}

func readUptimeSec() uint64 {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0
	}
	f, _ := strconv.ParseFloat(fields[0], 64)
	return uint64(f)
}

func readSelfRSSMB() uint64 {
	f, err := os.Open("/proc/self/status")
	if err != nil {
		return 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "VmRSS:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				kb, _ := strconv.ParseUint(fields[1], 10, 64)
				return kb / 1024
			}
		}
	}
	return 0
}

func readMounts() []MountInfo {
	f, err := os.Open("/proc/mounts")
	if err != nil {
		return nil
	}
	defer f.Close()
	ignoreFS := map[string]bool{
		"proc": true, "sysfs": true, "devtmpfs": true, "devpts": true, "tmpfs": true,
		"securityfs": true, "cgroup": true, "cgroup2": true, "pstore": true, "bpf": true,
		"debugfs": true, "tracefs": true, "hugetlbfs": true, "mqueue": true, "fusectl": true,
		"configfs": true, "autofs": true, "ramfs": true, "nsfs": true, "squashfs": true,
	}
	seen := map[string]bool{}
	var out []MountInfo
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 3 {
			continue
		}
		dev, mp, fst := fields[0], fields[1], fields[2]
		if ignoreFS[fst] || seen[mp] {
			continue
		}
		if strings.HasPrefix(mp, "/snap/") || strings.HasPrefix(mp, "/run/") || strings.HasPrefix(mp, "/sys/") {
			continue
		}
		var st syscall.Statfs_t
		if err := syscall.Statfs(mp, &st); err != nil {
			continue
		}
		total := st.Blocks * uint64(st.Bsize)
		if total == 0 {
			continue
		}
		free := st.Bavail * uint64(st.Bsize)
		used := uint64(0)
		if total >= free {
			used = total - free
		}
		pct := float64(used) * 100.0 / float64(total)
		seen[mp] = true
		out = append(out, MountInfo{
			Device:     dev,
			MountPoint: mp,
			FSType:     fst,
			TotalBytes: total,
			FreeBytes:  free,
			UsedBytes:  used,
			UsedPct:    pct,
		})
	}
	return out
}

func detectCoreServices() []string {
	systemctl, err := exec.LookPath("systemctl")
	if err != nil {
		return nil
	}
	candidates := []string{"NetworkManager", "systemd-resolved", "sshd", "bluetooth", "pipewire", "docker"}
	args := append([]string{"is-active"}, candidates...)
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	out, _ := exec.CommandContext(ctx, systemctl, args...).Output()
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != len(candidates) {
		return nil
	}
	var active []string
	for i, state := range lines {
		if strings.TrimSpace(state) == "active" {
			active = append(active, candidates[i])
		}
	}
	return active
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
