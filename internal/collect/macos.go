package collect

import (
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

func collectMacOS() (SystemInventory, error) {
	inv := SystemInventory{}
	inv.OS.Name = "macOS"
	inv.OS.Distro = "darwin"
	inv.OS.Architecture = runtime.GOARCH
	if out, ok := runReadOnly("sw_vers", "-productVersion"); ok {
		inv.OS.Version = out
	}
	if out, ok := runReadOnly("uname", "-r"); ok {
		inv.OS.KernelVersion = out
	}
	inv.OS.CgroupsVersion = "not-applicable"
	inv.OS.InitSystem = "launchd"
	collectMacCPU(&inv.CPU)
	collectMacMemory(&inv.Memory)
	readMacDisk(&inv.Disk)
	return inv, nil
}

func collectMacCPU(cpu *CPUInfo) {
	if out, ok := runReadOnly("sysctl", "-n", "machdep.cpu.vendor"); ok {
		cpu.Vendor = out
	}
	if out, ok := runReadOnly("sysctl", "-n", "machdep.cpu.brand_string"); ok {
		cpu.Model = out
	}
	if out, ok := runReadOnly("sysctl", "-n", "hw.physicalcpu"); ok {
		cpu.Cores, _ = strconv.Atoi(strings.TrimSpace(out))
	}
	if out, ok := runReadOnly("sysctl", "-n", "hw.logicalcpu"); ok {
		cpu.Threads, _ = strconv.Atoi(strings.TrimSpace(out))
	}
	if cpu.Threads == 0 {
		cpu.Threads = runtime.NumCPU()
	}
	if cpu.Cores == 0 {
		cpu.Cores = cpu.Threads
	}
	if runtime.GOARCH == "arm64" {
		cpu.Flags = []string{"neon"}
	}
}

func collectMacMemory(mem *MemoryInfo) {
	if out, ok := runReadOnly("sysctl", "-n", "hw.memsize"); ok {
		mem.TotalBytes, _ = strconv.ParseUint(strings.TrimSpace(out), 10, 64)
	}
	if out, ok := runReadOnly("vm_stat"); ok {
		mem.AvailableBytes = estimateMacAvailable(out)
		mem.AvailableMemoryKnown = mem.AvailableBytes > 0
	}
	if out, ok := runReadOnly("sysctl", "-n", "vm.swapusage"); ok {
		mem.SwapTotalBytes, mem.SwapUsedBytes = parseMacSwapUsage(out)
		mem.SwapEnabled = mem.SwapUsedBytes > 0
	}
	if out, ok := runReadOnly("memory_pressure"); ok {
		mem.MemoryPressure = ParseMacMemoryPressure(out)
	} else {
		mem.MemoryPressure = MemoryPressure{Status: "unknown"}
	}
	mem.UnifiedMemory = runtime.GOARCH == "arm64"
	fillMemoryGiB(mem)
}

func estimateMacAvailable(vmstat string) uint64 {
	pageSize := parseMacPageSize(vmstat)
	var free, inactive, speculative uint64
	for _, line := range strings.Split(vmstat, "\n") {
		fields := strings.Fields(strings.ReplaceAll(line, ".", ""))
		if len(fields) < 2 {
			continue
		}
		n, _ := strconv.ParseUint(fields[len(fields)-1], 10, 64)
		if strings.HasPrefix(line, "Pages free") {
			free = n
		}
		if strings.HasPrefix(line, "Pages inactive") {
			inactive = n
		}
		if strings.HasPrefix(line, "Pages speculative") {
			speculative = n
		}
	}
	return (free + inactive + speculative) * pageSize
}

func parseMacPageSize(vmstat string) uint64 {
	for _, line := range strings.Split(vmstat, "\n") {
		if strings.Contains(line, "page size of") {
			fields := strings.Fields(line)
			for i, f := range fields {
				if f == "of" && i+1 < len(fields) {
					if n, err := strconv.ParseUint(fields[i+1], 10, 64); err == nil && n > 0 {
						return n
					}
				}
			}
		}
	}
	return 4096
}

func parseMacSwapUsage(s string) (total, used uint64) {
	parts := strings.Split(s, ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if strings.HasPrefix(p, "total =") {
			total = parseMacMemoryQuantity(p)
		}
		if strings.HasPrefix(p, "used =") {
			used = parseMacMemoryQuantity(p)
		}
	}
	return total, used
}

func parseMacMemoryQuantity(s string) uint64 {
	fields := strings.Fields(s)
	if len(fields) < 3 {
		return 0
	}
	raw := strings.TrimSpace(fields[2])
	multiplier := uint64(1)
	switch {
	case strings.HasSuffix(raw, "G"):
		multiplier = 1024 * 1024 * 1024
	case strings.HasSuffix(raw, "M"):
		multiplier = 1024 * 1024
	case strings.HasSuffix(raw, "K"):
		multiplier = 1024
	}
	raw = strings.TrimRight(raw, "GMK")
	f, _ := strconv.ParseFloat(raw, 64)
	return uint64(f * float64(multiplier))
}

func ParseMacMemoryPressure(out string) MemoryPressure {
	raw := strings.TrimSpace(out)
	pct, ok := parseMemoryFreePercentage(raw)
	if !ok {
		return MemoryPressure{Status: "unknown", Raw: raw}
	}
	status := "critical"
	if pct >= 20 {
		status = "normal"
	} else if pct >= 10 {
		status = "warning"
	}
	return MemoryPressure{Status: status, Raw: raw, Details: "System-wide memory free percentage: " + strconv.Itoa(pct) + "%"}
}

func parseMemoryFreePercentage(out string) (int, bool) {
	key := "System-wide memory free percentage:"
	idx := strings.Index(out, key)
	if idx < 0 {
		return 0, false
	}
	rest := strings.TrimSpace(out[idx+len(key):])
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return 0, false
	}
	value := strings.TrimSuffix(fields[0], "%")
	n, err := strconv.Atoi(value)
	return n, err == nil
}

func readMacDisk(disk *DiskInfo) {
	var st syscall.Statfs_t
	if err := syscall.Statfs("/", &st); err == nil {
		disk.TotalBytes = st.Blocks * uint64(st.Bsize)
		disk.FreeBytes = st.Bavail * uint64(st.Bsize)
	}
	if out, ok := runReadOnly("diskutil", "info", "/"); ok {
		disk.NVMeDetected = strings.Contains(strings.ToLower(out), "solid state")
	}
}
