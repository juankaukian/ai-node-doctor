package validate

import (
	"runtime"
	"strings"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
	"github.com/ai-node-doctor/ai-node-doctor/internal/optimizer"
)

func Validate(inv collect.SystemInventory, role string) ValidationResult {
	if role == "" {
		role = optimizer.RoleGPUWorker
	}
	v := validator{inv: inv, result: ValidationResult{Role: role}}
	v.common()
	switch role {
	case optimizer.RoleGPUWorker:
		v.gpuWorker()
	case optimizer.RoleControlPlane:
		v.controlPlane()
	case optimizer.RoleAIInferenceNode:
		v.aiInferenceNode()
	default:
		v.add("role", StatusWarn, "unknown role; only common checks were run")
	}
	return v.result
}

type validator struct {
	inv    collect.SystemInventory
	result ValidationResult
}

func (v *validator) common() {
	osSupported := strings.Contains(strings.ToLower(v.inv.OS.Name+" "+v.inv.OS.Distro), "ubuntu") ||
		strings.Contains(strings.ToLower(v.inv.OS.Name), "rhel") ||
		strings.Contains(strings.ToLower(v.inv.OS.Name), "rocky") ||
		v.inv.OS.Distro == "darwin"
	v.addBool("supported-os", osSupported, "supported or reviewable OS detected", "unsupported or unknown OS")
	arch := v.inv.OS.Architecture
	if arch == "" {
		arch = runtime.GOARCH
	}
	v.addBool("supported-architecture", arch == "amd64" || arch == "arm64", "supported CPU architecture", "unsupported CPU architecture")
	if v.inv.OS.Distro != "darwin" {
		v.addBool("cgroups-v2", v.inv.OS.CgroupsVersion == "v2", "cgroups v2 detected", "cgroups v2 not detected")
		v.addBool("swap-disabled", !v.inv.Memory.SwapEnabled, "swap disabled", "swap appears enabled")
	}
	v.addBool("kernel-version", v.inv.OS.KernelVersion != "", "kernel version detected", "kernel version missing")
	v.runtimeCheck()
	v.addBool("kubelet", v.inv.Kubernetes.KubeletInstalled, "kubelet installed", "kubelet not detected")
	v.addBool("kubectl", v.inv.Kubernetes.KubectlInstalled, "kubectl installed", "kubectl not detected")
}

func (v *validator) runtimeCheck() {
	r := v.inv.Runtime
	detected := detectedRuntime(r)
	if detected == "" {
		v.add("container-runtime", StatusWarn, "no container runtime detected")
		return
	}
	if v.inv.OS.Distro == "darwin" {
		v.add("container-runtime", StatusPass, "Docker Desktop and/or Podman detected for local development")
		if v.result.Role == optimizer.RoleGPUWorker || v.result.Role == optimizer.RoleControlPlane {
			v.add("production-cri", StatusWarn, "No production Kubernetes CRI runtime detected. This is expected on macOS.")
		}
		return
	}
	if productionCRIAvailable(r) {
		v.add("container-runtime", StatusPass, detected+" detected with production-oriented containerd path")
		return
	}
	if v.result.Role == optimizer.RoleAIInferenceNode && (r.DockerInstalled || r.PodmanInstalled || r.ContainerdInstalled || r.Docker.Installed || r.Podman.Installed || r.Containerd.Installed) {
		v.add("container-runtime", StatusPass, detected+" detected; suitable for local inference or development")
		return
	}
	if v.result.Role == optimizer.RoleGPUWorker || v.result.Role == optimizer.RoleControlPlane {
		v.add("container-runtime", StatusFail, detected+" detected, but production Kubernetes CRI/containerd is missing or not confirmed")
		return
	}
	v.add("container-runtime", StatusPass, detected+" detected; suitable for local development")
}

func (v *validator) gpuWorker() {
	hasGPU := len(v.inv.GPUs) > 0
	v.addBool("gpu-detected", hasGPU, "GPU detected", "no GPU detected")
	if !hasGPU {
		return
	}
	gpu := v.inv.GPUs[0]
	switch strings.ToLower(gpu.Vendor) {
	case "nvidia":
		v.add("gpu-support", StatusPass, "NVIDIA GPU support path detected")
		v.addBool("nvidia-driver", gpu.DriverVersion != "", "NVIDIA driver detected", "NVIDIA driver not detected")
		v.addBool("cuda", gpu.CUDAAvailable, "CUDA/NVIDIA management stack detected", "CUDA availability not detected")
		v.addBool("nvidia-container-toolkit", v.inv.Runtime.NvidiaContainerToolkitInstalled, "NVIDIA Container Toolkit detected", "NVIDIA Container Toolkit not detected")
	case "amd":
		v.add("gpu-support", StatusWarn, "AMD GPU detected; verify ROCm compatibility matrix")
	case "apple":
		v.add("gpu-support", StatusWarn, "Apple GPU is suitable for local Metal inference, not production Kubernetes GPU worker")
	default:
		v.add("gpu-support", StatusWarn, "unknown GPU vendor")
	}
	v.addBool("ram-basic-ai", v.inv.Memory.TotalBytes >= 16*GiB, "RAM is sufficient for basic AI workloads", "less than 16 GiB RAM detected")
	v.addBool("disk-free", v.inv.Disk.FreeBytes >= 50*GiB, "at least 50 GiB free disk", "less than 50 GiB free disk")
	if v.inv.Kubernetes.NodeStatus != "" {
		v.addBool("k8s-gpu-components", v.inv.Kubernetes.NvidiaDevicePluginDetected || v.inv.Kubernetes.GPUOperatorDetected || strings.ToLower(gpu.Vendor) != "nvidia", "Kubernetes GPU components detectable or not NVIDIA-specific", "NVIDIA Kubernetes GPU components not detected")
	}
}

func (v *validator) controlPlane() {
	v.add("gpu-required", StatusPass, "no GPU required for control-plane")
	v.addBool("control-plane-cpu", v.inv.CPU.Threads >= 2, "CPU sufficient for small control-plane", "fewer than 2 CPU threads")
	v.addBool("control-plane-ram", v.inv.Memory.TotalBytes >= 4*GiB, "RAM sufficient for small control-plane", "less than 4 GiB RAM")
	v.addBool("kubeadm", v.inv.Kubernetes.KubeadmInstalled, "kubeadm installed", "kubeadm not detected")
}

func (v *validator) aiInferenceNode() {
	v.addBool("inference-memory", v.inv.Memory.TotalBytes >= 8*GiB || totalVRAM(v.inv) >= 8*GiB, "memory available for small inference", "low memory for AI inference")
}

func (v *validator) addBool(id string, ok bool, pass, fail string) {
	if ok {
		v.add(id, StatusPass, pass)
		return
	}
	v.add(id, StatusWarn, fail)
}

func (v *validator) add(id, status, msg string) {
	severity := "info"
	if status == StatusWarn {
		severity = "warning"
	}
	if status == StatusFail {
		severity = "critical"
	}
	v.result.Checks = append(v.result.Checks, ValidationCheck{ID: id, Status: status, Message: msg, Severity: severity})
}

func totalVRAM(inv collect.SystemInventory) uint64 {
	var total uint64
	for _, gpu := range inv.GPUs {
		if gpu.MemoryType == "unified" {
			return inv.Memory.TotalBytes
		}
		count := gpu.Count
		if count == 0 {
			count = 1
		}
		total += gpu.VRAMBytes * uint64(count)
	}
	return total
}

const GiB = 1024 * 1024 * 1024

func detectedRuntime(r collect.RuntimeInfo) string {
	var parts []string
	if r.DockerInstalled {
		name := "Docker"
		if r.DockerDesktopDetected {
			name = "Docker Desktop"
		}
		if r.DockerVersion != "" {
			name += " (" + r.DockerVersion + ")"
		}
		parts = append(parts, name)
	}
	if r.ContainerdInstalled || r.Containerd.Installed {
		name := "containerd"
		if r.ContainerdVersion != "" {
			name += " (" + r.ContainerdVersion + ")"
		}
		if r.ContainerdCRIAvailable {
			name += " with CRI"
		}
		parts = append(parts, name)
	}
	if r.PodmanInstalled {
		name := "Podman"
		if r.PodmanVersion != "" {
			name += " (" + r.PodmanVersion + ")"
		}
		parts = append(parts, name)
	}
	return strings.Join(parts, ", ")
}

func productionCRIAvailable(r collect.RuntimeInfo) bool {
	return r.KubernetesCRI.Available || (r.ContainerdInstalled && r.ContainerdCRIAvailable) || r.Containerd.SuitableForProductionK8sNode
}
