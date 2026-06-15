package optimizer

import "github.com/ai-node-doctor/ai-node-doctor/internal/collect"

func recommendAI(inv collect.SystemInventory, role string) AIRecommendation {
	runtimes := []string{"vLLM", "Ollama", "llama.cpp", "Text Generation Inference", "Triton", "KServe", "Ray Serve"}
	notes := []string{"Place latency-sensitive GPU inference on labeled and tainted accelerator nodes."}
	if inv.OS.Distro == "darwin" {
		return AIRecommendation{
			RecommendedInferenceRuntimes: []string{"Ollama", "llama.cpp"},
			WorkloadPlacementNotes: []string{
				"Use Metal-backed local inference on Apple Silicon.",
				"vLLM, TGI, Triton, KServe, and Ray Serve are primarily production Linux/NVIDIA-oriented paths unless CPU-only or experimental support is intended.",
			},
		}
	}
	if role == RoleControlPlane {
		notes = []string{"Do not run AI workloads on control-plane nodes except in single-node/lab clusters."}
	}
	if hasGPUVendor(inv, "Apple") {
		notes = append(notes, "Apple Silicon is appropriate for local Metal inference, not production Kubernetes GPU workers.")
	}
	return AIRecommendation{RecommendedInferenceRuntimes: runtimes, WorkloadPlacementNotes: notes}
}
