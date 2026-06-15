package collect

import (
	"runtime"
	"strconv"
	"strings"
)

func collectGPUs(goos string) []GPUInfo {
	if gpus := collectNvidiaGPUs(); len(gpus) > 0 {
		return gpus
	}
	if gpus := collectAMDGPUs(goos); len(gpus) > 0 {
		return gpus
	}
	if goos == "darwin" {
		return collectAppleGPU()
	}
	return nil
}

func collectNvidiaGPUs() []GPUInfo {
	out, ok := runReadOnly("nvidia-smi", "--query-gpu=name,memory.total,driver_version,mig.mode.current", "--format=csv,noheader,nounits")
	if !ok || out == "" {
		return nil
	}
	var gpus []GPUInfo
	for _, line := range strings.Split(out, "\n") {
		parts := strings.Split(line, ",")
		if len(parts) < 3 {
			continue
		}
		vramMiB, _ := strconv.ParseUint(strings.TrimSpace(parts[1]), 10, 64)
		mig := ""
		if len(parts) > 3 {
			mig = strings.TrimSpace(parts[3])
		}
		gpus = append(gpus, GPUInfo{
			Vendor:                   "NVIDIA",
			Model:                    strings.TrimSpace(parts[0]),
			Count:                    1,
			VRAMBytes:                vramMiB * 1024 * 1024,
			DedicatedVRAMGiB:         float64(vramMiB) / 1024,
			MemoryType:               "dedicated",
			AccelerationAPI:          "CUDA",
			ProductionK8sGPUSuitable: true,
			DriverVersion:            strings.TrimSpace(parts[2]),
			CUDAAvailable:            commandExists("nvidia-smi"),
			MIGSupport:               mig,
		})
	}
	return gpus
}

func collectAMDGPUs(goos string) []GPUInfo {
	if out, ok := runReadOnly("rocm-smi", "--showproductname"); ok && out != "" {
		return []GPUInfo{{Vendor: "AMD", Model: compactFirstUsefulLine(out), Count: 1, MemoryType: "dedicated", AccelerationAPI: "ROCm", ROCmAvailable: true, ProductionK8sGPUSuitable: true}}
	}
	if goos == "linux" {
		if out, ok := runReadOnly("lspci"); ok && strings.Contains(strings.ToLower(out), "amd") && strings.Contains(strings.ToLower(out), "vga") {
			return []GPUInfo{{Vendor: "AMD", Model: "AMD GPU detected by lspci", Count: 1, MemoryType: "unknown", AccelerationAPI: "Unknown", ProductionK8sGPUSuitable: true}}
		}
	}
	return nil
}

func collectAppleGPU() []GPUInfo {
	model := appleSiliconModel()
	out, ok := runReadOnly("system_profiler", "SPDisplaysDataType")
	if !ok || out == "" {
		if runtime.GOARCH == "arm64" {
			return []GPUInfo{AppleSiliconGPU(model, 0)}
		}
		return nil
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "Chipset Model:") {
			model = strings.TrimSpace(strings.TrimPrefix(line, "Chipset Model:"))
			break
		}
	}
	return []GPUInfo{AppleSiliconGPU(model, 0)}
}

func AppleSiliconGPU(model string, totalMemoryBytes uint64) GPUInfo {
	if model == "" {
		model = "Apple M-series integrated GPU"
	}
	return GPUInfo{
		Vendor:                   "Apple",
		Model:                    model,
		Count:                    1,
		SharedMemoryGiB:          bytesToGiB(totalMemoryBytes),
		MemoryType:               "unified",
		AccelerationAPI:          "Metal",
		ProductionK8sGPUSuitable: false,
		MetalAvailable:           true,
		Notes: []string{
			"Apple Silicon uses unified memory shared with system RAM.",
			"Apple Silicon is good for local inference but not suitable as a production Kubernetes GPU worker accelerator.",
		},
	}
}

func appleSiliconModel() string {
	if out, ok := runReadOnly("sysctl", "-n", "machdep.cpu.brand_string"); ok && strings.TrimSpace(out) != "" {
		return strings.TrimSpace(out)
	}
	if out, ok := runReadOnly("sysctl", "-n", "hw.model"); ok && strings.TrimSpace(out) != "" {
		return strings.TrimSpace(out)
	}
	return "Apple M-series integrated GPU"
}

func compactFirstUsefulLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "=") {
			return line
		}
	}
	return ""
}
