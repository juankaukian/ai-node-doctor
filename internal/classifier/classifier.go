package classifier

import "github.com/ai-node-doctor/ai-node-doctor/internal/collect"

func Classify(inv collect.SystemInventory) ClassificationResult {
	roles := []RoleSuitability{
		localAI(inv),
		aiInference(inv),
		controlPlaneLab(inv),
		controlPlaneProd(inv),
		gpuWorkerLab(inv),
		gpuWorkerProd(inv),
		productionInference(inv),
	}
	best := 0
	for i := range roles {
		roles[i].Rating = rating(roles[i].Score)
		if roles[i].Score > roles[best].Score {
			best = i
		}
	}
	roles[best].Recommended = true
	return ClassificationResult{Roles: roles}
}

func localAI(inv collect.SystemInventory) RoleSuitability {
	score := 45
	reasons := []string{}
	if hasAppleUnified(inv) {
		score = 92
		reasons = append(reasons, "Apple Silicon unified memory with Metal is strong for local AI development.")
	}
	if hasNVIDIA(inv) {
		score = 90
		reasons = append(reasons, "NVIDIA GPU with CUDA is strong for local and server inference.")
	}
	if inv.Memory.TotalGiB >= 32 {
		score += 5
		reasons = append(reasons, "32 GiB or more memory supports practical local model work.")
	}
	return clampRole("local-ai-workstation", score, reasons, nil)
}

func aiInference(inv collect.SystemInventory) RoleSuitability {
	score := 40
	reasons := []string{"Can run inference if memory is sufficient."}
	if hasAppleUnified(inv) {
		score = 78
		reasons = []string{"Good local inference node with Metal-backed Ollama or llama.cpp."}
	}
	if hasNVIDIA(inv) {
		score = 88
		reasons = []string{"CUDA GPU is suitable for inference runtimes."}
	}
	return clampRole("ai-inference-node", score, reasons, nil)
}

func controlPlaneLab(inv collect.SystemInventory) RoleSuitability {
	score := 45
	reasons := []string{"Can be used for local/lab Kubernetes control-plane testing."}
	if inv.OS.Distro == "darwin" {
		score = 62
		reasons = append(reasons, "Docker Desktop or VM-based Kubernetes is suitable for local labs.")
	}
	if inv.Runtime.DockerInstalled || inv.Runtime.PodmanInstalled || inv.Runtime.ContainerdInstalled {
		score += 5
	}
	return clampRole("kubernetes-control-plane-lab", score, reasons, nil)
}

func controlPlaneProd(inv collect.SystemInventory) RoleSuitability {
	score := 45
	blockers := []string{}
	if inv.OS.Distro == "darwin" {
		score = 15
		blockers = append(blockers, "macOS is not a production Kubernetes node OS.")
	}
	if inv.Runtime.ContainerdInstalled && inv.Kubernetes.KubeletInstalled {
		score += 20
	}
	return clampRole("kubernetes-control-plane-production", score, []string{"Production control-plane prefers stable Linux, containerd, kubelet, and fast disk."}, blockers)
}

func gpuWorkerLab(inv collect.SystemInventory) RoleSuitability {
	score := 30
	blockers := []string{}
	if hasAppleUnified(inv) {
		score = 25
		blockers = append(blockers, "Apple GPU is not a Kubernetes GPU scheduling target.")
	}
	if hasNVIDIA(inv) {
		score = 75
	}
	return clampRole("kubernetes-gpu-worker-lab", score, []string{"GPU worker lab suitability depends on accelerator and Kubernetes runtime support."}, blockers)
}

func gpuWorkerProd(inv collect.SystemInventory) RoleSuitability {
	score := 10
	blockers := []string{}
	if hasNVIDIA(inv) && inv.OS.Distro != "darwin" {
		score = 82
	} else if hasAppleUnified(inv) {
		score = 10
		blockers = append(blockers, "Apple Silicon is not suitable as a production Kubernetes GPU worker accelerator.")
	}
	return clampRole("kubernetes-gpu-worker-production", score, []string{"Production GPU workers require Linux, production CRI, and schedulable GPU device plugins."}, blockers)
}

func productionInference(inv collect.SystemInventory) RoleSuitability {
	score := 35
	reasons := []string{"Production inference favors Linux with NVIDIA GPUs and managed runtime patterns."}
	if hasAppleUnified(inv) {
		score = 45
		reasons = []string{"Useful for light production-like testing, but not ideal for scalable production serving."}
	}
	if hasNVIDIA(inv) && inv.OS.Distro != "darwin" {
		score = 88
		reasons = []string{"Linux NVIDIA node is suitable for production inference serving."}
	}
	return clampRole("production-ai-inference-server", score, reasons, nil)
}

func clampRole(role string, score int, reasons, blockers []string) RoleSuitability {
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return RoleSuitability{Role: role, Score: score, Reasons: reasons, Blockers: blockers}
}

func rating(score int) string {
	switch {
	case score >= 85:
		return "excellent"
	case score >= 70:
		return "good"
	case score >= 50:
		return "possible"
	case score >= 25:
		return "poor"
	default:
		return "not-suitable"
	}
}

func hasAppleUnified(inv collect.SystemInventory) bool {
	for _, gpu := range inv.GPUs {
		if gpu.Vendor == "Apple" && gpu.MemoryType == "unified" {
			return true
		}
	}
	return false
}

func hasNVIDIA(inv collect.SystemInventory) bool {
	for _, gpu := range inv.GPUs {
		if gpu.Vendor == "NVIDIA" {
			return true
		}
	}
	return false
}
