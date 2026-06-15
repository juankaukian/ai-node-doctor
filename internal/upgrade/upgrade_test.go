package upgrade

import (
	"strings"
	"testing"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
)

func TestAppleSiliconUpgradeRecommendation(t *testing.T) {
	rec := Recommend(collect.SystemInventory{
		OS:   collect.OSInfo{Distro: "darwin"},
		GPUs: []collect.GPUInfo{{Vendor: "Apple", MemoryType: "unified"}},
	}, "production-inference")
	joined := strings.Join(append(rec.CurrentBottlenecks, rec.RecommendedTargetProfiles...), " ")
	if !strings.Contains(joined, "no CUDA") {
		t.Fatalf("expected no CUDA bottleneck, got %+v", rec)
	}
	if !strings.Contains(joined, "RTX 4090/5090-class") {
		t.Fatalf("expected class phrasing, got %+v", rec.RecommendedTargetProfiles)
	}
	if len(rec.NoUpgradeNeededFor) == 0 {
		t.Fatal("expected local AI no-upgrade list")
	}
	if !strings.Contains(strings.Join(rec.AvoidSpendingOn, " "), "production Kubernetes GPU worker") {
		t.Fatalf("expected avoid spending warning, got %+v", rec.AvoidSpendingOn)
	}
}
