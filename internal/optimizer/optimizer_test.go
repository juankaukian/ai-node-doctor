package optimizer

import (
	"testing"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
)

func TestCompareVersions(t *testing.T) {
	if CompareVersions("6.8.0", "6.7.9") <= 0 {
		t.Fatal("expected 6.8.0 > 6.7.9")
	}
	if CompareVersions("v1.29.0", "1.29") != 0 {
		t.Fatal("expected v1.29.0 == 1.29")
	}
}

func TestNvidiaRecommendation(t *testing.T) {
	inv := collect.SystemInventory{GPUs: []collect.GPUInfo{{Vendor: "NVIDIA", Model: "H100"}}}
	rec := RecommendGPU(inv, RoleGPUWorker)
	if !rec.NvidiaContainerToolkitRecommended {
		t.Fatal("expected NVIDIA container toolkit recommendation")
	}
	if rec.RecommendedDriver == "" {
		t.Fatal("expected driver recommendation")
	}
}
