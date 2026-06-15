package score

import "github.com/ai-node-doctor/ai-node-doctor/internal/collect"

func Calculate(inv collect.SystemInventory) ScoreResult {
	b := breakdown(inv)
	overall := weighted(b, map[string]int{
		"compute": 15, "memory": 20, "accelerator": 20, "local": 15, "kubernetes": 15, "production": 10, "storage": 5,
	})
	local := weighted(b, map[string]int{"compute": 20, "memory": 25, "accelerator": 20, "local": 25, "storage": 10})
	prod := weighted(b, map[string]int{"compute": 15, "memory": 20, "accelerator": 25, "kubernetes": 20, "production": 20})
	return ScoreResult{
		OverallAIReadiness:          newScore(overall, "Weighted readiness across compute, memory, accelerator ecosystem, local inference, Kubernetes, production inference, and storage.", nil, nil),
		LocalAIScore:                newScore(local, "Weighted score for local AI workstation use.", nil, nil),
		KubernetesGPUWorkerScore:    newScore(b.KubernetesReadiness.Value, b.KubernetesReadiness.Explanation, nil, nil),
		ProductionInferenceScore:    newScore(prod, "Weighted score for production AI inference use.", nil, nil),
		LLMDevelopmentScore:         newScore((b.LocalInference.Value+b.Memory.Value+b.Compute.Value)/3, "LLM development readiness from local inference, memory, and compute.", nil, nil),
		KubernetesControlPlaneScore: newScore(controlPlaneValue(inv), "Kubernetes control-plane readiness.", nil, nil),
		Breakdown:                   b,
	}
}

func breakdown(inv collect.SystemInventory) ScoreBreakdown {
	return ScoreBreakdown{
		Compute:              item(computeValue(inv), computeExplanation(inv)),
		Memory:               item(memoryValue(inv), memoryExplanation(inv)),
		AcceleratorEcosystem: item(accelValue(inv), accelExplanation(inv)),
		LocalInference:       item(localInferenceValue(inv), localInferenceExplanation(inv)),
		KubernetesReadiness:  item(kubeValue(inv), kubeExplanation(inv)),
		ProductionInference:  item(prodValue(inv), prodExplanation(inv)),
		Storage:              item(storageValue(inv), storageExplanation(inv)),
	}
}

func item(value int, explanation string) ScoreItem {
	value = clamp(value)
	return ScoreItem{Value: value, Level: level(value), Explanation: explanation}
}

func weighted(b ScoreBreakdown, weights map[string]int) int {
	values := map[string]int{
		"compute": b.Compute.Value, "memory": b.Memory.Value, "accelerator": b.AcceleratorEcosystem.Value,
		"local": b.LocalInference.Value, "kubernetes": b.KubernetesReadiness.Value, "production": b.ProductionInference.Value, "storage": b.Storage.Value,
	}
	total, denom := 0, 0
	for k, w := range weights {
		total += values[k] * w
		denom += w
	}
	if denom == 0 {
		return 0
	}
	return total / denom
}

func computeValue(inv collect.SystemInventory) int {
	if inv.CPU.Threads >= 24 {
		return 90
	}
	if inv.CPU.Threads >= 12 {
		return 90
	}
	if inv.CPU.Threads >= 8 {
		return 70
	}
	return 45
}

func computeExplanation(inv collect.SystemInventory) string {
	return "CPU core/thread count supports orchestration, local development, and CPU-side model work."
}

func memoryValue(inv collect.SystemInventory) int {
	if inv.Memory.TotalGiB >= 128 {
		return 95
	}
	if inv.Memory.TotalGiB >= 64 {
		return 85
	}
	if inv.Memory.TotalGiB >= 32 {
		return 85
	}
	if inv.Memory.TotalGiB >= 16 {
		return 55
	}
	return 30
}

func memoryExplanation(inv collect.SystemInventory) string {
	if appleUnified(inv) {
		return "Unified memory is strong for local Metal inference but shared with the OS and applications."
	}
	return "System memory available for inference overhead, CPU fallback, and platform services."
}

func accelValue(inv collect.SystemInventory) int {
	if nvidia(inv) {
		return 92
	}
	if appleUnified(inv) {
		return 69
	}
	return 25
}

func accelExplanation(inv collect.SystemInventory) string {
	if nvidia(inv) {
		return "CUDA has the strongest production inference and Kubernetes GPU ecosystem."
	}
	if appleUnified(inv) {
		return "Metal is good locally, but the production AI/Kubernetes ecosystem is CUDA-oriented."
	}
	return "No production-grade AI accelerator ecosystem detected."
}

func localInferenceValue(inv collect.SystemInventory) int {
	if appleUnified(inv) {
		return 95
	}
	if nvidia(inv) {
		return 90
	}
	return 40
}

func localInferenceExplanation(inv collect.SystemInventory) string {
	if appleUnified(inv) {
		return "Ollama and llama.cpp with Metal are strong local inference paths."
	}
	if nvidia(inv) {
		return "CUDA enables strong local and server inference runtime choices."
	}
	return "Local inference is possible but likely CPU-bound."
}

func kubeValue(inv collect.SystemInventory) int {
	if appleUnified(inv) {
		return 12
	}
	if nvidia(inv) && inv.Runtime.SuitableForProductionK8sNode {
		return 88
	}
	if nvidia(inv) {
		return 65
	}
	return 25
}

func kubeExplanation(inv collect.SystemInventory) string {
	if appleUnified(inv) {
		return "macOS Apple Silicon is not a production Kubernetes GPU worker target."
	}
	if nvidia(inv) {
		return "Linux NVIDIA can be a Kubernetes GPU worker when CRI and GPU components are installed."
	}
	return "Production Kubernetes GPU readiness needs a Linux accelerator and CRI path."
}

func prodValue(inv collect.SystemInventory) int {
	if nvidia(inv) && inv.OS.Distro != "darwin" {
		return 88
	}
	if appleUnified(inv) {
		return 35
	}
	return 30
}

func prodExplanation(inv collect.SystemInventory) string {
	if nvidia(inv) && inv.OS.Distro != "darwin" {
		return "Linux NVIDIA is a strong production inference baseline."
	}
	if appleUnified(inv) {
		return "Good for local/prototype inference, weak for scalable multi-user production serving."
	}
	return "Production inference needs a stronger accelerator/runtime path."
}

func storageValue(inv collect.SystemInventory) int {
	free := float64(inv.Disk.FreeBytes) / (1024 * 1024 * 1024)
	if free >= 500 {
		return 90
	}
	if free >= 100 {
		return 75
	}
	if free >= 50 {
		return 60
	}
	return 35
}

func storageExplanation(inv collect.SystemInventory) string {
	return "Free disk capacity for models, containers, datasets, and logs."
}

func controlPlaneValue(inv collect.SystemInventory) int {
	if inv.OS.Distro == "darwin" {
		return 60
	}
	if inv.Runtime.SuitableForProductionK8sNode {
		return 80
	}
	return 48
}

func newScore(value int, explanation string, strengths, limitations []string) Score {
	return Score{Value: clamp(value), Level: level(value), Explanation: explanation, KeyStrengths: strengths, KeyLimitations: limitations}
}

func level(v int) string {
	switch {
	case v >= 85:
		return "excellent"
	case v >= 70:
		return "good"
	case v >= 50:
		return "fair"
	case v >= 25:
		return "weak"
	default:
		return "unsuitable"
	}
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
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
