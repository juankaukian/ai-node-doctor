package optimizer

import "github.com/ai-node-doctor/ai-node-doctor/internal/collect"

func recommendKernel(inv collect.SystemInventory, role string) KernelRecommendation {
	if inv.OS.Distro == "darwin" {
		return KernelRecommendation{
			RecommendedVersionRange: "macOS managed kernel",
			SwapGuidance:            "Linux Kubernetes swap guidance does not apply to local macOS inference.",
			NUMAGuidance:            "Not applicable on typical Apple Silicon workstations.",
			IOMMUGuidance:           "Linux kernel tuning does not apply to macOS managed kernel.",
		}
	}
	rec := KernelRecommendation{
		RecommendedVersionRange: "Linux >= 6.8 for Ubuntu 24.04 GPU workers; stable vendor kernel for control-plane",
		KernelParameters:        []string{},
		SysctlSettings: map[string]string{
			"vm.max_map_count": "262144",
		},
		THPSetting:          "madvise for mixed AI workloads",
		HugepagesGuidance:   "Use explicit hugepages only when the serving runtime and model workload benefit.",
		SwapGuidance:        "Disable swap for Kubernetes nodes.",
		CPUGovernorGuidance: "Use performance governor on dedicated inference servers.",
		NUMAGuidance:        "Use NUMA-aware placement on multi-socket or multi-GPU servers.",
		IOMMUGuidance:       iommuGuidance(inv),
	}
	if role == RoleControlPlane {
		rec.RecommendedVersionRange = "Stable distribution-supported kernel"
		rec.SysctlSettings = map[string]string{"net.ipv4.ip_forward": "1"}
		rec.THPSetting = "distribution default"
		rec.CPUGovernorGuidance = "Prefer stability over aggressive tuning."
		rec.NUMAGuidance = "Reserve CPU and memory for system and etcd reliability."
		rec.IOMMUGuidance = "No GPU-specific IOMMU tuning required."
	}
	return rec
}

func iommuGuidance(inv collect.SystemInventory) string {
	vendor := inv.CPU.Vendor + " " + inv.CPU.Model
	switch {
	case containsFold(vendor, "intel"):
		return "Enable IOMMU in BIOS/UEFI; use intel_iommu=on for Intel systems. Add iommu=pt only when passthrough/performance isolation is relevant."
	case containsFold(vendor, "amd"):
		return "Enable IOMMU in BIOS/UEFI; use amd_iommu=on for AMD systems. Add iommu=pt only when passthrough/performance isolation is relevant."
	default:
		return "Enable IOMMU in BIOS/UEFI when passthrough or strong device isolation is required; choose vendor-specific kernel parameters only after CPU vendor is confirmed."
	}
}
