package optimizer

import "github.com/ai-node-doctor/ai-node-doctor/internal/collect"

func recommendRuntime(inv collect.SystemInventory, role string) ContainerRuntimeRecommendation {
	if inv.OS.Distro == "darwin" {
		return ContainerRuntimeRecommendation{
			RecommendedRuntime: "Docker Desktop or Podman for local development; Linux containerd for production Kubernetes nodes",
			ContainerdNotes:    []string{"macOS is suitable for local development clusters, not as a production Kubernetes node runtime."},
			DockerPodmanNotes:  []string{"Docker Desktop or Podman are acceptable local development runtimes on macOS."},
		}
	}
	return ContainerRuntimeRecommendation{
		RecommendedRuntime: "containerd",
		ContainerdNotes:    []string{"containerd is preferred for Kubernetes nodes."},
		DockerPodmanNotes:  []string{"Docker and Podman are useful for development, but Kubernetes should use a CRI runtime."},
	}
}
