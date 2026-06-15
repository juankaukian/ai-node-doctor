package report

import (
	"fmt"
	"strings"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
)

func Markdown(r FullReport) string {
	inv := r.Inventory
	var b strings.Builder
	best := bestRole(r)
	mainBlocker := firstNonEmpty(best.Blockers, r.Upgrade.CurrentBottlenecks, []string{"No major blocker identified by deterministic checks."})
	nextStep := r.Upgrade.BestNextUpgrade
	if nextStep == "" {
		nextStep = "Review WARN validation checks and re-run after manual changes."
	}

	fmt.Fprintf(&b, "# AI Node Doctor Report\n\n")
	fmt.Fprintf(&b, "## Executive Summary\n\n")
	fmt.Fprintf(&b, "- Best role: %s\n", best.Role)
	fmt.Fprintf(&b, "- Overall AI readiness: %d/100 (%s)\n", r.Score.OverallAIReadiness.Value, r.Score.OverallAIReadiness.Level)
	fmt.Fprintf(&b, "- Main blocker: %s\n", mainBlocker)
	fmt.Fprintf(&b, "- Highest-value next step: %s\n", nextStep)
	fmt.Fprintf(&b, "- Should this run production AI infrastructure?: %s\n", productionAnswer(inv, r))

	fmt.Fprintf(&b, "\n## AI Readiness Breakdown\n\n| Category | Score | Level | Explanation |\n|---|---:|---|---|\n")
	for _, row := range scoreRows(r) {
		fmt.Fprintf(&b, "| %s | %d | %s | %s |\n", row.name, row.value, row.level, row.explanation)
	}

	fmt.Fprintf(&b, "\n## Role Suitability\n\n| Role | Score | Rating | Reason |\n|---|---:|---|---|\n")
	for _, role := range r.Classification.Roles {
		reason := strings.Join(role.Reasons, " ")
		if reason == "" && len(role.Blockers) > 0 {
			reason = strings.Join(role.Blockers, " ")
		}
		if role.Recommended {
			reason = "Recommended. " + reason
		}
		fmt.Fprintf(&b, "| %s | %d | %s | %s |\n", role.Role, role.Score, role.Rating, reason)
	}

	fmt.Fprintf(&b, "\n## Use-Case Suitability\n\n| Use Case | Score | Rating | Runtime | Reason |\n|---|---:|---|---|---|\n")
	for _, uc := range r.UseCase.UseCases {
		fmt.Fprintf(&b, "| %s | %d | %s | %s | %s |\n", uc.UseCase, uc.Score, uc.Rating, uc.SuggestedRuntime, uc.Reasoning)
	}

	fmt.Fprintf(&b, "\n## AI Workload Capacity\n\n| Model | Quant | Fit | Performance | Memory | Runtime | Recommended Use |\n|---|---:|---|---|---:|---|---|\n")
	for _, c := range r.Capacity.Recommendations {
		fit := "no"
		if c.FitsInMemory {
			fit = "yes"
		}
		fmt.Fprintf(&b, "| %s | %s | %s (%s) | %s | %.1f / %.1f GiB | %s | %s |\n", c.ModelClass, c.Quantization, fit, c.Classification, c.ExpectedPerformance, c.MemoryRequiredGiB, c.AvailableMemoryGiB, c.ExpectedRuntimeFamily, c.RecommendedUse)
	}

	fmt.Fprintf(&b, "\n## Detected Hardware\n\n")
	addLine(&b, "OS", fmt.Sprintf("%s %s (%s), kernel %s", inv.OS.Name, inv.OS.Version, inv.OS.Architecture, inv.OS.KernelVersion))
	addLine(&b, "CPU", fmt.Sprintf("%s %s, %d cores / %d threads", inv.CPU.Vendor, inv.CPU.Model, inv.CPU.Cores, inv.CPU.Threads))
	if inv.Memory.AvailableMemoryKnown {
		addLine(&b, "Memory", fmt.Sprintf("%.1f GiB total, %.1f GiB available", inv.Memory.TotalGiB, availableGiB(inv.Memory)))
	} else {
		addLine(&b, "Memory", fmt.Sprintf("%.1f GiB total, available memory unknown", inv.Memory.TotalGiB))
	}
	if inv.Memory.UnifiedMemory {
		addLine(&b, "Memory type", "Unified memory")
	}
	if inv.Memory.MemoryPressure.Status != "" {
		addLine(&b, "Memory pressure", title(inv.Memory.MemoryPressure.Status))
	}
	addLine(&b, "Disk", fmt.Sprintf("%.1f GiB free of %.1f GiB, NVMe: %t", gib(inv.Disk.FreeBytes), gib(inv.Disk.TotalBytes), inv.Disk.NVMeDetected))
	if len(inv.GPUs) == 0 {
		addLine(&b, "GPU", "none detected")
	} else {
		for _, gpu := range inv.GPUs {
			addLine(&b, "GPU", gpuSummary(gpu))
			for _, note := range gpu.Notes {
				addLine(&b, "GPU note", note)
			}
		}
	}

	fmt.Fprintf(&b, "\n## Platform and Kubernetes Suitability\n\n")
	ps := r.Optimization.OS.PlatformSuitability
	addLine(&b, "Current platform local AI", title(ps.CurrentOSLocalAISuitability))
	addLine(&b, "Current platform production Kubernetes node", title(ps.CurrentOSProductionK8sSuitability))
	addLine(&b, "Current platform production inference server", title(ps.CurrentOSProductionInferenceSuitability))
	addLine(&b, "Recommended production platform", ps.RecommendedProductionPlatform)
	for _, line := range r.Optimization.Kubernetes.KubeletConfigRecommendations {
		fmt.Fprintf(&b, "- %s\n", line)
	}
	addLine(&b, "Device plugin", r.Optimization.Kubernetes.DevicePluginGuidance)
	addLine(&b, "RuntimeClass", r.Optimization.Kubernetes.RuntimeClassGuidance)
	addLine(&b, "Node Feature Discovery", r.Optimization.Kubernetes.NodeFeatureDiscovery)
	addLine(&b, "GPU Feature Discovery", r.Optimization.Kubernetes.GPUFeatureDiscovery)

	fmt.Fprintf(&b, "\n## GPU and Runtime Recommendations\n\n")
	addLine(&b, "Runtime", r.Optimization.ContainerRuntime.RecommendedRuntime)
	for _, line := range r.Optimization.ContainerRuntime.ContainerdNotes {
		fmt.Fprintf(&b, "- %s\n", line)
	}
	for _, line := range r.Optimization.ContainerRuntime.DockerPodmanNotes {
		fmt.Fprintf(&b, "- %s\n", line)
	}
	addLine(&b, "Driver", r.Optimization.GPU.RecommendedDriver)
	for _, line := range r.Optimization.GPU.CUDAOrROCmOrMetalNotes {
		fmt.Fprintf(&b, "- %s\n", line)
	}
	addLine(&b, "GPU Operator", r.Optimization.GPU.GPUOperatorRecommendation)
	addLine(&b, "MIG", r.Optimization.GPU.MIGGuidance)
	addLine(&b, "Persistence mode", r.Optimization.GPU.PersistenceModeGuidance)

	fmt.Fprintf(&b, "\n## Upgrade Recommendations\n\n")
	for _, item := range r.Upgrade.NoUpgradeNeededFor {
		fmt.Fprintf(&b, "- No upgrade needed for: %s\n", item)
	}
	for _, bottleneck := range r.Upgrade.CurrentBottlenecks {
		fmt.Fprintf(&b, "- Bottleneck: %s\n", bottleneck)
	}
	addLine(&b, "Next best action", r.Upgrade.NextBestAction)
	for _, option := range r.Upgrade.RecommendedUpgrades {
		fmt.Fprintf(&b, "- %s (%s): %s Expected improvement: %s\n", option.Title, option.Priority, option.Why, option.ExpectedImprovement)
	}
	for _, avoid := range r.Upgrade.AvoidSpendingOn {
		fmt.Fprintf(&b, "- Avoid spending on: %s\n", avoid)
	}
	for _, alt := range r.Upgrade.CloudAlternatives {
		fmt.Fprintf(&b, "- Cloud alternative: %s: %s\n", alt.Title, alt.Why)
	}

	fmt.Fprintf(&b, "\n## Validation\n\n| Check | Status | Message |\n|---|---|---|\n")
	for _, c := range r.Validation.Checks {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", c.ID, c.Status, c.Message)
	}

	if r.Advisor != nil {
		fmt.Fprintf(&b, "\n## LLM Advisor\n\n")
		if r.Advisor.Error != "" {
			fmt.Fprintf(&b, "Advisor unavailable: `%s`. Deterministic report shown above remains the source of truth.\n", r.Advisor.Error)
		} else {
			fmt.Fprintf(&b, "%s\n", r.Advisor.Content)
		}
	}

	fmt.Fprintf(&b, "\n## Technical Appendix\n\n")
	addLine(&b, "Current OS", inv.OS.Name)
	addLine(&b, "Recommended production OS", ps.RecommendedProductionOS)
	for _, note := range ps.Notes {
		addLine(&b, "Reason", note)
	}
	addLine(&b, "Kernel range", r.Optimization.Kernel.RecommendedVersionRange)
	if inv.OS.Distro != "darwin" {
		addLine(&b, "THP", r.Optimization.Kernel.THPSetting)
		addLine(&b, "Swap", r.Optimization.Kernel.SwapGuidance)
		addLine(&b, "CPU governor", r.Optimization.Kernel.CPUGovernorGuidance)
		addLine(&b, "NUMA", r.Optimization.Kernel.NUMAGuidance)
		addLine(&b, "IOMMU", r.Optimization.Kernel.IOMMUGuidance)
		for _, risk := range r.Optimization.Security.RiskyOptions {
			fmt.Fprintf(&b, "- Risk: %s\n", risk)
		}
	}
	return b.String()
}

func addLine(b *strings.Builder, label, value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	fmt.Fprintf(b, "- %s: %s\n", label, value)
}

func gpuSummary(gpu collect.GPUInfo) string {
	count := gpu.Count
	if count == 0 {
		count = 1
	}
	parts := []string{strings.TrimSpace(gpu.Vendor + " " + gpu.Model), fmt.Sprintf("count %d", count)}
	switch gpu.MemoryType {
	case "unified":
		if gpu.SharedMemoryGiB > 0 {
			parts = append(parts, fmt.Sprintf("Unified memory shared with system RAM (%.1f GiB system memory)", gpu.SharedMemoryGiB))
		} else {
			parts = append(parts, "Unified memory shared with system RAM")
		}
	case "dedicated":
		if gpu.DedicatedVRAMGiB > 0 {
			parts = append(parts, fmt.Sprintf("dedicated VRAM %.1f GiB", gpu.DedicatedVRAMGiB))
		} else if gpu.VRAMBytes > 0 {
			parts = append(parts, fmt.Sprintf("dedicated VRAM %.1f GiB", gib(gpu.VRAMBytes)))
		}
	case "shared":
		parts = append(parts, "shared memory")
	}
	if gpu.AccelerationAPI != "" {
		parts = append(parts, "API "+gpu.AccelerationAPI)
	}
	if gpu.DriverVersion != "" {
		parts = append(parts, "driver "+gpu.DriverVersion)
	}
	return strings.Join(parts, ", ")
}

func gib(v uint64) float64 {
	return float64(v) / (1024 * 1024 * 1024)
}

func bestRole(r FullReport) roleLike {
	best := roleLike{Role: "unknown"}
	for _, role := range r.Classification.Roles {
		if role.Recommended {
			return roleLike{Role: role.Role, Score: role.Score, Rating: role.Rating, Reasons: role.Reasons, Blockers: role.Blockers}
		}
		if role.Score > best.Score {
			best = roleLike{Role: role.Role, Score: role.Score, Rating: role.Rating, Reasons: role.Reasons, Blockers: role.Blockers}
		}
	}
	return best
}

type roleLike struct {
	Role     string
	Score    int
	Rating   string
	Reasons  []string
	Blockers []string
}

func firstNonEmpty(groups ...[]string) string {
	for _, group := range groups {
		for _, v := range group {
			if strings.TrimSpace(v) != "" {
				return v
			}
		}
	}
	return ""
}

type scoreRow struct {
	name, level, explanation string
	value                    int
}

func scoreRows(r FullReport) []scoreRow {
	b := r.Score.Breakdown
	return []scoreRow{
		{"Compute", b.Compute.Level, b.Compute.Explanation, b.Compute.Value},
		{"Memory", b.Memory.Level, b.Memory.Explanation, b.Memory.Value},
		{"Accelerator ecosystem", b.AcceleratorEcosystem.Level, b.AcceleratorEcosystem.Explanation, b.AcceleratorEcosystem.Value},
		{"Local inference", b.LocalInference.Level, b.LocalInference.Explanation, b.LocalInference.Value},
		{"Kubernetes readiness", b.KubernetesReadiness.Level, b.KubernetesReadiness.Explanation, b.KubernetesReadiness.Value},
		{"Production inference", b.ProductionInference.Level, b.ProductionInference.Explanation, b.ProductionInference.Value},
		{"Storage", b.Storage.Level, b.Storage.Explanation, b.Storage.Value},
	}
}

func productionAnswer(inv collect.SystemInventory, r FullReport) string {
	if inv.OS.Distro == "darwin" {
		return "no for production Kubernetes GPU serving; yes for local AI development and prototypes"
	}
	if r.Score.ProductionInferenceScore.Value >= 70 {
		return "conditional yes, after runtime, security, and operational validation"
	}
	return "no, not without a stronger production accelerator/runtime path"
}

func title(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func availableGiB(mem collect.MemoryInfo) float64 {
	if mem.AvailableGiB != nil {
		return *mem.AvailableGiB
	}
	return gib(mem.AvailableBytes)
}
