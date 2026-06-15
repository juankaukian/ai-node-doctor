package classifier

import (
	"testing"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
)

func TestClassifyM2MaxLikeSample(t *testing.T) {
	res := Classify(m2MaxInventory())
	best := ""
	scores := map[string]int{}
	for _, r := range res.Roles {
		scores[r.Role] = r.Score
		if r.Recommended {
			best = r.Role
		}
	}
	if best != "local-ai-workstation" {
		t.Fatalf("best role = %s", best)
	}
	if scores["local-ai-workstation"] < 90 {
		t.Fatalf("expected strong local AI score, got %d", scores["local-ai-workstation"])
	}
	if scores["kubernetes-gpu-worker-production"] > 20 {
		t.Fatalf("expected poor production GPU worker score, got %d", scores["kubernetes-gpu-worker-production"])
	}
}

func m2MaxInventory() collect.SystemInventory {
	return collect.SystemInventory{
		OS:      collect.OSInfo{Name: "macOS", Distro: "darwin", Architecture: "arm64"},
		Memory:  collect.MemoryInfo{TotalBytes: 32 * 1024 * 1024 * 1024, TotalGiB: 32, UnifiedMemory: true},
		GPUs:    []collect.GPUInfo{{Vendor: "Apple", Model: "Apple M2 Max", MemoryType: "unified", SharedMemoryGiB: 32, AccelerationAPI: "Metal"}},
		Runtime: collect.RuntimeInfo{DockerInstalled: true, DockerDesktopDetected: true},
	}
}
