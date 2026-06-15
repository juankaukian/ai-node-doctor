package optimizer

import (
	"strings"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
)

func recommendOS(inv collect.SystemInventory, role string) OSRecommendation {
	rec := OSRecommendation{RecommendedOS: "Ubuntu 24.04 LTS", SupportedStatus: "unknown"}
	distro := strings.ToLower(inv.OS.Distro + " " + inv.OS.Name + " " + inv.OS.Version)
	switch role {
	case RoleControlPlane:
		rec.RecommendedOS = "Ubuntu 24.04 LTS, Ubuntu 22.04 LTS, or enterprise Linux"
	case RoleAIInferenceNode:
		rec.RecommendedOS = "Linux with NVIDIA for production; macOS Apple Silicon is valid for local inference"
	}
	switch {
	case strings.Contains(distro, "ubuntu") && (strings.Contains(distro, "24.04") || strings.Contains(distro, "22.04")):
		rec.SupportedStatus = "supported"
	case strings.Contains(distro, "rhel"), strings.Contains(distro, "rocky"), strings.Contains(distro, "red hat"):
		rec.SupportedStatus = "acceptable"
		rec.Notes = append(rec.Notes, "Enterprise Linux is acceptable, with more driver and packaging friction for AI stacks.")
	case inv.OS.Distro == "darwin":
		if role == RoleGPUWorker {
			rec.SupportedStatus = "not-suitable"
			rec.Notes = append(rec.Notes, "macOS is not suitable as a production Kubernetes GPU worker.")
		} else {
			rec.SupportedStatus = "supported-for-local-inference"
			rec.Notes = append(rec.Notes, "Apple Silicon macOS is strong for local AI development and Metal inference.")
		}
	default:
		rec.SupportedStatus = "review-required"
	}
	rec.PlatformSuitability = platformSuitability(inv)
	return rec
}

func platformSuitability(inv collect.SystemInventory) PlatformSuitability {
	if inv.OS.Distro == "darwin" {
		return PlatformSuitability{
			CurrentOSLocalAISuitability:             "excellent",
			CurrentOSProductionK8sSuitability:       "unsuitable",
			CurrentOSProductionInferenceSuitability: "weak",
			RecommendedProductionOS:                 "Ubuntu 24.04 LTS",
			RecommendedProductionPlatform:           "Ubuntu 24.04 LTS + NVIDIA CUDA-capable GPU",
			Notes: []string{
				"Apple Silicon macOS is excellent for local AI development.",
				"Linux/NVIDIA ecosystem is the production standard for Kubernetes GPU serving.",
			},
		}
	}
	if hasGPUVendor(inv, "NVIDIA") {
		return PlatformSuitability{
			CurrentOSLocalAISuitability:             "excellent",
			CurrentOSProductionK8sSuitability:       "good",
			CurrentOSProductionInferenceSuitability: "good",
			RecommendedProductionOS:                 "Ubuntu 24.04 LTS",
			RecommendedProductionPlatform:           "Linux + NVIDIA CUDA-capable GPU",
			Notes:                                   []string{"Linux NVIDIA platform is suitable for production AI inference when runtime and Kubernetes components are configured."},
		}
	}
	return PlatformSuitability{
		CurrentOSLocalAISuitability:             "possible",
		CurrentOSProductionK8sSuitability:       "possible",
		CurrentOSProductionInferenceSuitability: "weak",
		RecommendedProductionOS:                 "Ubuntu 24.04 LTS",
		RecommendedProductionPlatform:           "Linux + NVIDIA CUDA-capable GPU",
	}
}
