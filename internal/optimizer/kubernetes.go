package optimizer

import "github.com/ai-node-doctor/ai-node-doctor/internal/collect"

func recommendKubernetes(inv collect.SystemInventory, role string) KubernetesRecommendation {
	if inv.OS.Distro == "darwin" {
		return KubernetesRecommendation{
			KubeletConfigRecommendations: []string{"Local Kubernetes through Docker Desktop or a local VM is acceptable for development and labs.", "macOS is not suitable as a production Kubernetes GPU worker."},
			DevicePluginGuidance:         "Production GPU scheduling is not applicable to Apple Silicon macOS.",
			NodeFeatureDiscovery:         "Not applicable for local macOS development unless testing cluster add-ons in a VM.",
		}
	}
	rec := KubernetesRecommendation{
		KubeletConfigRecommendations: []string{"Disable swap.", "Reserve CPU and memory for system daemons."},
		ReservedSystemCPUs:           "Reserve at least one CPU, more on busy nodes.",
		NodeLabels:                   map[string]string{},
	}
	switch role {
	case RoleGPUWorker:
		rec.CPUManagerPolicy = "static"
		rec.TopologyManagerPolicy = "single-numa-node"
		rec.MemoryManagerPolicy = "Static when appropriate for workload isolation"
		rec.NodeLabels["node-role.kubernetes.io/gpu"] = "true"
		vendor := firstGPUVendor(inv)
		if equalFold(vendor, "NVIDIA") {
			rec.NodeLabels["accelerator"] = "nvidia"
			rec.Taints = []string{"nvidia.com/gpu=true:NoSchedule"}
			rec.RuntimeClassGuidance = "Configure an nvidia RuntimeClass for NVIDIA workloads."
		} else if equalFold(vendor, "AMD") {
			rec.NodeLabels["accelerator"] = "amd"
			rec.Taints = []string{"amd.com/gpu=true:NoSchedule"}
		}
		rec.DevicePluginGuidance = "GPU device plugin is required for Kubernetes GPU scheduling."
		rec.NodeFeatureDiscovery = "Install Node Feature Discovery."
		rec.GPUFeatureDiscovery = "Install GPU Feature Discovery for accelerator labels."
	case RoleControlPlane:
		rec.KubeletConfigRecommendations = append(rec.KubeletConfigRecommendations, "Avoid AI workloads on control-plane except single-node/lab clusters.", "Use fast disk for etcd.")
		rec.NodeLabels["node-role.kubernetes.io/control-plane"] = "true"
	case RoleAIInferenceNode:
		rec.CPUManagerPolicy = "static for dedicated serving nodes"
		rec.TopologyManagerPolicy = "best-effort or single-numa-node for GPU-heavy nodes"
		rec.DevicePluginGuidance = "Required only when running Kubernetes GPU workloads."
	}
	return rec
}
