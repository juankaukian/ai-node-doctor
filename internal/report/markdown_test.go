package report

import (
	"strings"
	"testing"

	"github.com/ai-node-doctor/ai-node-doctor/internal/capacity"
	"github.com/ai-node-doctor/ai-node-doctor/internal/classifier"
	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
	"github.com/ai-node-doctor/ai-node-doctor/internal/optimizer"
	"github.com/ai-node-doctor/ai-node-doctor/internal/score"
	"github.com/ai-node-doctor/ai-node-doctor/internal/upgrade"
	"github.com/ai-node-doctor/ai-node-doctor/internal/validate"
)

func TestMarkdownDoesNotRenderEmptyFields(t *testing.T) {
	inv := collect.SystemInventory{
		OS:     collect.OSInfo{Name: "macOS", Distro: "darwin", Version: "14.5", Architecture: "arm64", KernelVersion: "23.5.0"},
		CPU:    collect.CPUInfo{Vendor: "Apple", Model: "Apple M2 Max", Cores: 12, Threads: 12},
		Memory: collect.MemoryInfo{TotalBytes: 32 * 1024 * 1024 * 1024, TotalGiB: 32, AvailableMemoryKnown: false, UnifiedMemory: true, MemoryPressure: collect.MemoryPressure{Status: "unknown", Raw: "The system has 34359738368 (2097152 pages with a page size of 16384)."}},
		GPUs:   []collect.GPUInfo{{Vendor: "Apple", Model: "Apple M2 Max", MemoryType: "unified", SharedMemoryGiB: 32, AccelerationAPI: "Metal"}},
	}
	full := FullReport{
		Role:           optimizer.RoleAIInferenceNode,
		Inventory:      inv,
		Optimization:   optimizer.Optimize(inv, optimizer.RoleAIInferenceNode),
		Validation:     validate.Validate(inv, optimizer.RoleAIInferenceNode),
		Capacity:       capacity.Estimate(inv),
		Classification: classifier.Classify(inv),
		Score:          score.Calculate(inv),
		Upgrade:        upgrade.Recommend(inv, "local-ai"),
	}
	md := Markdown(full)
	for _, bad := range []string{"- Driver:", "- RuntimeClass:", "- Memory manager:", "VRAM 0.0 GiB", "34359738368", "mitigations=off", "intel_iommu", "amd_iommu"} {
		if strings.Contains(md, bad) {
			t.Fatalf("report rendered empty/misleading field %q\n%s", bad, md)
		}
	}
	if !strings.Contains(md, "Unified memory shared with system RAM") {
		t.Fatalf("expected unified memory wording\n%s", md)
	}
}

func TestMacOSReportAvoidsContradictoryOSSupport(t *testing.T) {
	inv := collect.SystemInventory{
		OS:     collect.OSInfo{Name: "macOS", Distro: "darwin", Version: "14.5", Architecture: "arm64", KernelVersion: "23.5.0"},
		CPU:    collect.CPUInfo{Vendor: "Apple", Model: "Apple M2 Max", Cores: 12, Threads: 12},
		Memory: collect.MemoryInfo{TotalBytes: 32 * 1024 * 1024 * 1024, TotalGiB: 32, UnifiedMemory: true},
		GPUs:   []collect.GPUInfo{{Vendor: "Apple", MemoryType: "unified", SharedMemoryGiB: 32}},
	}
	full := FullReport{Role: optimizer.RoleAIInferenceNode, Inventory: inv, Optimization: optimizer.Optimize(inv, optimizer.RoleAIInferenceNode), Validation: validate.Validate(inv, optimizer.RoleAIInferenceNode), Capacity: capacity.Estimate(inv), Classification: classifier.Classify(inv), Score: score.Calculate(inv), Upgrade: upgrade.Recommend(inv, "local-ai")}
	md := Markdown(full)
	if strings.Contains(md, "OS support:") || strings.Contains(md, "supported-for-local-inference") {
		t.Fatalf("report contains old OS support wording\n%s", md)
	}
}
