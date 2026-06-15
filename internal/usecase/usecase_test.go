package usecase

import (
	"testing"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
)

func TestM2MaxUseCases(t *testing.T) {
	res := Evaluate(collect.SystemInventory{
		OS:     collect.OSInfo{Distro: "darwin"},
		Memory: collect.MemoryInfo{TotalGiB: 32, UnifiedMemory: true},
		GPUs:   []collect.GPUInfo{{Vendor: "Apple", MemoryType: "unified", SharedMemoryGiB: 32}},
	})
	scores := map[string]int{}
	for _, u := range res.UseCases {
		scores[u.UseCase] = u.Score
	}
	if scores["local-chatbot"] < 85 || scores["rag-development"] < 85 || scores["ai-coding-assistant"] < 85 {
		t.Fatalf("expected excellent local use cases: %+v", scores)
	}
	if scores["production-kubernetes-gpu-serving"] > 20 {
		t.Fatalf("expected unsuitable production k8s gpu serving, got %d", scores["production-kubernetes-gpu-serving"])
	}
}

func TestNvidiaLinuxProductionK8sUseCase(t *testing.T) {
	res := Evaluate(collect.SystemInventory{
		OS:      collect.OSInfo{Distro: "ubuntu"},
		GPUs:    []collect.GPUInfo{{Vendor: "NVIDIA", CUDAAvailable: true}},
		Runtime: collect.RuntimeInfo{SuitableForProductionK8sNode: true, KubernetesCRI: collect.KubernetesCRIInfo{Available: true}},
	})
	for _, u := range res.UseCases {
		if u.UseCase == "production-kubernetes-gpu-serving" && u.Score < 85 {
			t.Fatalf("expected high production k8s score, got %+v", u)
		}
	}
}
