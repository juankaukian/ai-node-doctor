package collect

import (
	"os"
	"runtime"
	"strings"
)

func collectRuntime() RuntimeInfo {
	r := RuntimeInfo{}
	if out, ok := runReadOnly("docker", "--version"); ok {
		r.DockerInstalled = true
		r.DockerVersion = out
		r.Docker = DockerRuntimeInfo{Installed: true, Version: out, SuitableForLocalDev: true, Notes: []string{"Docker is suitable for local container development."}}
		if info, ok := runReadOnly("docker", "context", "show"); ok && strings.Contains(strings.ToLower(info), "desktop") {
			r.DockerDesktopDetected = true
		}
	}
	if runtime.GOOS == "darwin" && r.DockerInstalled {
		r.DockerDesktopDetected = true
	}
	if r.DockerDesktopDetected {
		r.DockerDesktop = DockerDesktopInfo{
			Installed:                    true,
			Version:                      r.DockerVersion,
			SuitableForLocalDev:          true,
			SuitableForProductionK8sNode: false,
			Notes:                        []string{"Docker Desktop is suitable for local development, not as a production Kubernetes node runtime."},
		}
	}
	if out, ok := runReadOnly("containerd", "--version"); ok {
		r.ContainerdInstalled = true
		r.ContainerdVersion = out
		r.Containerd = ContainerdInfo{Installed: true, Version: out, SuitableForLocalDev: true}
	}
	if runtime.GOOS == "linux" {
		if socket := detectCRISocket(); socket != "" {
			r.KubernetesCRI = KubernetesCRIInfo{Available: true, Socket: socket, Runtime: "containerd"}
			r.ContainerdCRIAvailable = true
		}
		if out, ok := runReadOnly("crictl", "info"); ok && strings.Contains(strings.ToLower(out), "runtime") {
			r.KubernetesCRI.Available = true
			r.KubernetesCRI.Runtime = "containerd"
			r.ContainerdCRIAvailable = r.ContainerdInstalled || strings.Contains(strings.ToLower(out), "containerd")
		}
	}
	if r.ContainerdInstalled {
		r.Containerd.SuitableForProductionK8sNode = runtime.GOOS == "linux" && r.ContainerdCRIAvailable
		if r.Containerd.SuitableForProductionK8sNode {
			r.Containerd.Notes = []string{"containerd with CRI is suitable for production Kubernetes nodes."}
		} else if runtime.GOOS == "darwin" {
			r.Containerd.Notes = []string{"containerd on macOS is not treated as a production Kubernetes CRI runtime."}
		}
	}
	if out, ok := runReadOnly("podman", "--version"); ok {
		r.PodmanInstalled = true
		r.PodmanVersion = out
		r.Podman = PodmanRuntimeInfo{Installed: true, Version: out, SuitableForLocalDev: true}
		if runtime.GOOS == "darwin" {
			r.Podman.Notes = []string{"Podman on macOS is suitable for local development, not as a production Kubernetes node runtime."}
		}
	}
	r.NvidiaContainerRuntimeInstalled = commandExists("nvidia-container-runtime")
	r.NvidiaContainerToolkitInstalled = commandExists("nvidia-ctk") || commandExists("nvidia-container-cli")
	r.NvidiaRuntimeAvailable = r.NvidiaContainerRuntimeInstalled || r.NvidiaContainerToolkitInstalled
	r.NvidiaContainerToolkit = NvidiaContainerToolkitInfo{Installed: r.NvidiaContainerToolkitInstalled, SuitableForLocalDev: r.NvidiaContainerToolkitInstalled, SuitableForProductionK8sNode: runtime.GOOS == "linux" && r.NvidiaContainerToolkitInstalled}
	r.SuitableForLocalDev = r.DockerInstalled || r.PodmanInstalled || r.DockerDesktopDetected
	r.SuitableForProductionK8sNode = runtime.GOOS == "linux" && r.KubernetesCRI.Available
	return r
}

func detectCRISocket() string {
	for _, path := range []string{"/run/containerd/containerd.sock", "/var/run/containerd/containerd.sock", "/var/run/crio/crio.sock"} {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}
