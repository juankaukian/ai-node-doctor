package collect

import (
	"bufio"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

func collectLinux() (SystemInventory, error) {
	inv := SystemInventory{}
	inv.OS.Name = "linux"
	inv.OS.Architecture = runtime.GOARCH
	if out, ok := runReadOnly("uname", "-r"); ok {
		inv.OS.KernelVersion = out
	}
	inv.OS.KernelCommandLine = readTrimmed("/proc/cmdline")
	inv.OS.CgroupsVersion = linuxCgroupVersion()
	inv.OS.InitSystem = linuxInitSystem()
	readOSRelease(&inv.OS)
	readCPUInfo(&inv.CPU)
	readMemInfo(&inv.Memory)
	readDiskInfo(&inv.Disk)
	return inv, nil
}

func readOSRelease(osinfo *OSInfo) {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return
	}
	defer f.Close()
	values := map[string]string{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		parts := strings.SplitN(scanner.Text(), "=", 2)
		if len(parts) == 2 {
			values[parts[0]] = strings.Trim(parts[1], `"`)
		}
	}
	osinfo.Distro = values["ID"]
	osinfo.Version = values["VERSION_ID"]
	if values["PRETTY_NAME"] != "" {
		osinfo.Name = values["PRETTY_NAME"]
	}
}

func readCPUInfo(cpu *CPUInfo) {
	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		cpu.Cores = runtime.NumCPU()
		cpu.Threads = runtime.NumCPU()
		return
	}
	defer f.Close()
	physicalIDs := map[string]bool{}
	coreIDs := map[string]bool{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		switch key {
		case "vendor_id":
			if cpu.Vendor == "" {
				cpu.Vendor = val
			}
		case "model name":
			if cpu.Model == "" {
				cpu.Model = val
			}
		case "flags", "Features":
			if len(cpu.Flags) == 0 {
				cpu.Flags = selectCPUFlags(strings.Fields(val))
			}
		case "physical id":
			physicalIDs[val] = true
		case "core id":
			coreIDs[val] = true
		}
	}
	cpu.Threads = runtime.NumCPU()
	cpu.Cores = len(coreIDs)
	if cpu.Cores == 0 {
		cpu.Cores = runtime.NumCPU()
	}
	cpu.Sockets = len(physicalIDs)
}

func selectCPUFlags(flags []string) []string {
	wanted := map[string]bool{"avx": true, "avx2": true, "avx512f": true, "amx_tile": true, "aes": true, "fma": true, "neon": true}
	var out []string
	for _, f := range flags {
		if wanted[f] {
			switch f {
			case "avx512f":
				out = append(out, "avx512")
			case "amx_tile":
				out = append(out, "amx")
			default:
				out = append(out, f)
			}
		}
	}
	return out
}

func readMemInfo(mem *MemoryInfo) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	var swapFree uint64
	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())
		if len(parts) < 2 {
			continue
		}
		kb, _ := strconv.ParseUint(parts[1], 10, 64)
		switch strings.TrimSuffix(parts[0], ":") {
		case "MemTotal":
			mem.TotalBytes = kb * 1024
		case "MemAvailable":
			mem.AvailableBytes = kb * 1024
		case "SwapTotal":
			mem.SwapTotalBytes = kb * 1024
			mem.SwapEnabled = kb > 0
		case "SwapFree":
			swapFree = kb * 1024
		}
	}
	if mem.SwapTotalBytes > swapFree {
		mem.SwapUsedBytes = mem.SwapTotalBytes - swapFree
	}
	mem.AvailableMemoryKnown = mem.AvailableBytes > 0
	fillMemoryGiB(mem)
}

func readDiskInfo(disk *DiskInfo) {
	var st syscall.Statfs_t
	if err := syscall.Statfs("/", &st); err == nil {
		disk.TotalBytes = st.Blocks * uint64(st.Bsize)
		disk.FreeBytes = st.Bavail * uint64(st.Bsize)
	}
	if out, ok := runReadOnly("findmnt", "-n", "-o", "FSTYPE", "/"); ok {
		disk.RootFilesystem = out
	}
	if entries, err := os.ReadDir("/sys/block"); err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "nvme") {
				disk.NVMeDetected = true
				break
			}
		}
	}
}

func linuxCgroupVersion() string {
	if _, err := os.Stat("/sys/fs/cgroup/cgroup.controllers"); err == nil {
		return "v2"
	}
	return "v1"
}

func linuxInitSystem() string {
	if commandExists("systemctl") {
		return "systemd"
	}
	return ""
}

func readTrimmed(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
