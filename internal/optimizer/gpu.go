package optimizer

import (
	"strings"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
)

func RecommendGPU(inv collect.SystemInventory, role string) GPURecommendation {
	rec := GPURecommendation{}
	vendor := strings.ToLower(firstGPUVendor(inv))
	switch vendor {
	case "nvidia":
		rec.RecommendedDriver = "NVIDIA driver >= 550 for CUDA 12.x stacks"
		rec.CUDAOrROCmOrMetalNotes = []string{"Use CUDA >= 12.4 for modern inference stacks."}
		rec.NvidiaContainerToolkitRecommended = true
		rec.GPUOperatorRecommendation = "Use NVIDIA GPU Operator for Kubernetes; use NVIDIA device plugin if not using the operator."
		rec.MIGGuidance = "Use MIG only on supported datacenter GPUs such as A100/H100; do not expect MIG on consumer GPUs."
		rec.PersistenceModeGuidance = "Enable persistence mode on dedicated NVIDIA GPU servers."
	case "amd":
		rec.RecommendedDriver = "ROCm-compatible AMD driver stack"
		rec.CUDAOrROCmOrMetalNotes = []string{"Use ROCm and verify the exact GPU against AMD's compatibility matrix.", "Kubernetes AI ecosystem support is less standardized than NVIDIA."}
		rec.GPUOperatorRecommendation = "Use AMD GPU device plugin or vendor-supported operator where available."
	case "apple":
		rec.CUDAOrROCmOrMetalNotes = []string{"Use Metal-backed runtimes for local inference."}
		rec.MIGGuidance = "Not applicable to Apple Silicon."
		rec.PersistenceModeGuidance = "Not applicable to Apple Silicon."
	default:
		if role == RoleGPUWorker {
			rec.CUDAOrROCmOrMetalNotes = []string{"No supported GPU was detected in the scan."}
		}
	}
	return rec
}

func equalFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
