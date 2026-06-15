package upgrade

import "github.com/ai-node-doctor/ai-node-doctor/internal/collect"

func Recommend(inv collect.SystemInventory, goal string) Recommendation {
	if goal == "" {
		goal = inferGoal(inv)
	}
	if appleUnified(inv) {
		rec := Recommendation{
			Goal:               goal,
			CurrentBottlenecks: []string{"no CUDA", "limited unified memory for 70B-class models", "not suitable for production Kubernetes GPU scheduling"},
			NoUpgradeNeededFor: []string{"local chatbot", "RAG development", "AI coding assistant", "local prototyping"},
			RecommendedUpgrades: []UpgradeOption{
				{Title: "Linux NVIDIA workstation", TargetProfile: "Linux workstation with NVIDIA RTX 4090/5090-class GPU", Why: "Adds CUDA and dedicated VRAM for serious local/prosumer inference.", ExpectedImprovement: "Broader runtime support and more predictable model placement.", Priority: "medium"},
				{Title: "Linux NVIDIA inference server", TargetProfile: "Single Linux server with 1-2 NVIDIA GPUs", Why: "Better fit for small production inference services.", ExpectedImprovement: "Enables production serving with vLLM/TGI and containerd.", Priority: "high"},
				{Title: "Managed GPU capacity", TargetProfile: "Managed GPU instance or managed Kubernetes GPU node pool", Why: "Good for bursty production workloads and benchmarks without buying hardware.", ExpectedImprovement: "Access to production CUDA infrastructure on demand.", Priority: "medium"},
			},
			AvoidSpendingOn: []string{"trying to make macOS a production Kubernetes GPU worker", "tuning macOS kernel parameters for Linux-only features", "buying more storage expecting it to solve CUDA/runtime limitations"},
			CloudAlternatives: []CloudAlternative{
				{Title: "managed GPU instance", Why: "Use for production-like inference tests or burst capacity."},
				{Title: "managed Kubernetes GPU node pool", Why: "Use when Kubernetes operations matter more than owning hardware."},
			},
			NextBestAction: "Keep this Mac for local AI development; use Linux NVIDIA/CUDA for production workloads.",
		}
		rec.BestNextUpgrade = rec.NextBestAction
		rec.RecommendedTargetProfiles = []string{rec.RecommendedUpgrades[0].TargetProfile, rec.RecommendedUpgrades[1].TargetProfile, rec.RecommendedUpgrades[2].TargetProfile}
		rec.ExpectedImprovementNotes = []string{"CUDA unlocks the broadest production inference runtime ecosystem.", "Dedicated VRAM improves predictable model placement versus shared unified memory."}
		return rec
	}
	if nvidia(inv) {
		rec := Recommendation{
			Goal:                goal,
			CurrentBottlenecks:  []string{"Confirm driver, CUDA, container toolkit, and Kubernetes GPU components are aligned."},
			NoUpgradeNeededFor:  []string{"local chatbot", "RAG development", "AI coding assistant", "model benchmarking within VRAM"},
			RecommendedUpgrades: []UpgradeOption{{Title: "Operational hardening", TargetProfile: "Linux NVIDIA node with containerd, GPU Operator/device plugin, monitoring", Why: "The hardware path is strong; production readiness depends on operations.", ExpectedImprovement: "Improves reliability and schedulability before scaling hardware.", Priority: "high"}},
			CloudAlternatives:   []CloudAlternative{{Title: "managed GPU instance", Why: "Use for overflow capacity and model benchmarking."}},
			NextBestAction:      "Harden the NVIDIA runtime and Kubernetes GPU path before buying more hardware.",
		}
		rec.BestNextUpgrade = rec.NextBestAction
		rec.RecommendedTargetProfiles = []string{"Scale out with matching NVIDIA GPU nodes when utilization is consistently high.", "Use H100/A100/L40S-class node pools for larger production inference fleets."}
		rec.ExpectedImprovementNotes = []string{"Operational readiness may matter more than raw hardware if the GPU path is already strong."}
		return rec
	}
	rec := Recommendation{
		Goal:                goal,
		CurrentBottlenecks:  []string{"no production AI accelerator detected"},
		RecommendedUpgrades: []UpgradeOption{{Title: "Linux NVIDIA system", TargetProfile: "Linux workstation or server with NVIDIA CUDA-capable GPU", Why: "Adds the production AI runtime ecosystem.", ExpectedImprovement: "Enables CUDA inference stacks and stronger model throughput.", Priority: "high"}},
		CloudAlternatives:   []CloudAlternative{{Title: "managed GPU instance", Why: "Use when hardware purchase is not justified."}},
		NextBestAction:      "Add or rent a Linux NVIDIA GPU environment for serious AI infrastructure work.",
	}
	rec.BestNextUpgrade = rec.NextBestAction
	rec.RecommendedTargetProfiles = []string{"Linux workstation with NVIDIA RTX 4090/5090-class GPU", "Single Linux NVIDIA GPU server for small production inference"}
	return rec
}

func inferGoal(inv collect.SystemInventory) string {
	if appleUnified(inv) {
		return "local-ai"
	}
	if nvidia(inv) {
		return "production-inference"
	}
	return "local-ai"
}

func appleUnified(inv collect.SystemInventory) bool {
	for _, gpu := range inv.GPUs {
		if gpu.Vendor == "Apple" && gpu.MemoryType == "unified" {
			return true
		}
	}
	return false
}

func nvidia(inv collect.SystemInventory) bool {
	for _, gpu := range inv.GPUs {
		if gpu.Vendor == "NVIDIA" {
			return true
		}
	}
	return false
}
