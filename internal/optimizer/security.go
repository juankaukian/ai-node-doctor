package optimizer

func recommendSecurity(role string) SecurityRecommendation {
	return SecurityRecommendation{
		ProductionSafeDefaults: []string{
			"Keep CPU security mitigations enabled by default.",
			"Prefer production-safe Kubernetes isolation and explicit RuntimeClasses.",
			"Apply performance changes intentionally and test per workload.",
		},
		RiskyOptions: []string{
			"mitigations=off may improve performance but reduces security; private isolated lab only and never a default recommendation.",
		},
	}
}
