package optimizer

import (
	"strings"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
)

const (
	RoleGPUWorker       = "gpu-worker"
	RoleControlPlane    = "control-plane"
	RoleAIInferenceNode = "ai-inference-node"
)

func Optimize(inv collect.SystemInventory, role string) OptimizationResult {
	if role == "" {
		role = RoleGPUWorker
	}
	res := OptimizationResult{
		Role:             role,
		OS:               recommendOS(inv, role),
		Kernel:           recommendKernel(inv, role),
		GPU:              RecommendGPU(inv, role),
		ContainerRuntime: recommendRuntime(inv, role),
		Kubernetes:       recommendKubernetes(inv, role),
		Security:         recommendSecurity(role),
		AI:               recommendAI(inv, role),
	}
	return res
}

func hasGPUVendor(inv collect.SystemInventory, vendor string) bool {
	for _, gpu := range inv.GPUs {
		if equalFold(gpu.Vendor, vendor) {
			return true
		}
	}
	return false
}

func firstGPUVendor(inv collect.SystemInventory) string {
	if len(inv.GPUs) == 0 {
		return ""
	}
	return inv.GPUs[0].Vendor
}

func containsFold(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}
