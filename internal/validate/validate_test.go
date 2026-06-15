package validate

import (
	"testing"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
	"github.com/ai-node-doctor/ai-node-doctor/internal/optimizer"
)

func TestControlPlaneNoGPURequired(t *testing.T) {
	res := Validate(collect.SystemInventory{
		OS:         collect.OSInfo{Name: "Ubuntu", Distro: "ubuntu", Architecture: "amd64", CgroupsVersion: "v2", KernelVersion: "6.8.0"},
		CPU:        collect.CPUInfo{Threads: 4},
		Memory:     collect.MemoryInfo{TotalBytes: 8 * GiB},
		Runtime:    collect.RuntimeInfo{ContainerdInstalled: true},
		Kubernetes: collect.KubernetesInfo{KubeletInstalled: true, KubectlInstalled: true, KubeadmInstalled: true},
	}, optimizer.RoleControlPlane)
	for _, c := range res.Checks {
		if c.ID == "gpu-required" && c.Status != StatusPass {
			t.Fatalf("expected no GPU required pass, got %s", c.Status)
		}
	}
}

func TestDockerDesktopMacOSIsNotProductionCRI(t *testing.T) {
	res := Validate(collect.SystemInventory{
		OS:      collect.OSInfo{Name: "macOS", Distro: "darwin", Architecture: "arm64", KernelVersion: "23.5.0"},
		Memory:  collect.MemoryInfo{TotalBytes: 32 * GiB, TotalGiB: 32},
		Runtime: collect.RuntimeInfo{DockerInstalled: true, DockerDesktopDetected: true, DockerDesktop: collect.DockerDesktopInfo{Installed: true, SuitableForLocalDev: true}},
	}, optimizer.RoleGPUWorker)
	if !hasCheck(res, "production-cri", StatusWarn) {
		t.Fatalf("expected production CRI warning, got %+v", res.Checks)
	}
}

func TestLinuxContainerdCRIIsProductionRuntime(t *testing.T) {
	res := Validate(collect.SystemInventory{
		OS:      collect.OSInfo{Name: "Ubuntu", Distro: "ubuntu", Architecture: "amd64", CgroupsVersion: "v2", KernelVersion: "6.8.0"},
		Memory:  collect.MemoryInfo{TotalBytes: 64 * GiB, TotalGiB: 64},
		Runtime: collect.RuntimeInfo{ContainerdInstalled: true, ContainerdCRIAvailable: true, SuitableForProductionK8sNode: true, KubernetesCRI: collect.KubernetesCRIInfo{Available: true}},
	}, optimizer.RoleGPUWorker)
	if !hasCheck(res, "container-runtime", StatusPass) {
		t.Fatalf("expected runtime pass, got %+v", res.Checks)
	}
}

func TestRuntimeValidationDiffersByRole(t *testing.T) {
	inv := collect.SystemInventory{
		OS:      collect.OSInfo{Name: "Ubuntu", Distro: "ubuntu", Architecture: "amd64", CgroupsVersion: "v2", KernelVersion: "6.8.0"},
		Memory:  collect.MemoryInfo{TotalBytes: 64 * GiB, TotalGiB: 64},
		Runtime: collect.RuntimeInfo{DockerInstalled: true, Docker: collect.DockerRuntimeInfo{Installed: true, SuitableForLocalDev: true}},
	}
	ai := Validate(inv, optimizer.RoleAIInferenceNode)
	gpu := Validate(inv, optimizer.RoleGPUWorker)
	if !hasCheck(ai, "container-runtime", StatusPass) {
		t.Fatalf("expected AI inference local runtime pass, got %+v", ai.Checks)
	}
	if !hasCheck(gpu, "container-runtime", StatusFail) {
		t.Fatalf("expected GPU worker production CRI fail, got %+v", gpu.Checks)
	}
}

func hasCheck(res ValidationResult, id, status string) bool {
	for _, c := range res.Checks {
		if c.ID == id && c.Status == status {
			return true
		}
	}
	return false
}
