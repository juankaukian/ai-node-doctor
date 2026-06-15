package score

import (
	"testing"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
)

func TestM2MaxScores(t *testing.T) {
	res := Calculate(collect.SystemInventory{
		OS:     collect.OSInfo{Name: "macOS", Distro: "darwin", Architecture: "arm64"},
		CPU:    collect.CPUInfo{Vendor: "Apple", Model: "Apple M2 Max", Cores: 12, Threads: 12},
		Memory: collect.MemoryInfo{TotalGiB: 32, UnifiedMemory: true},
		Disk:   collect.DiskInfo{FreeBytes: 500 * 1024 * 1024 * 1024},
		GPUs:   []collect.GPUInfo{{Vendor: "Apple", MemoryType: "unified", SharedMemoryGiB: 32}},
	})
	if res.LocalAIScore.Value < 85 {
		t.Fatalf("expected strong local AI score, got %d", res.LocalAIScore.Value)
	}
	if res.KubernetesGPUWorkerScore.Value > 20 {
		t.Fatalf("expected weak Kubernetes GPU worker score, got %d", res.KubernetesGPUWorkerScore.Value)
	}
	if res.LLMDevelopmentScore.Value < 75 {
		t.Fatalf("expected good LLM development score, got %d", res.LLMDevelopmentScore.Value)
	}
	if res.Breakdown.LocalInference.Value < 85 {
		t.Fatalf("expected high local inference breakdown, got %d", res.Breakdown.LocalInference.Value)
	}
	for _, v := range []int{res.Breakdown.Compute.Value, res.Breakdown.Memory.Value, res.Breakdown.AcceleratorEcosystem.Value, res.Breakdown.KubernetesReadiness.Value} {
		if v < 0 || v > 100 {
			t.Fatalf("breakdown value out of range: %d", v)
		}
	}
}
