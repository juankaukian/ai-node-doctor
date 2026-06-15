package optimizer

type OptimizationResult struct {
	Role             string                         `json:"role"`
	OS               OSRecommendation               `json:"os"`
	Kernel           KernelRecommendation           `json:"kernel"`
	GPU              GPURecommendation              `json:"gpu"`
	ContainerRuntime ContainerRuntimeRecommendation `json:"container_runtime"`
	Kubernetes       KubernetesRecommendation       `json:"kubernetes"`
	Security         SecurityRecommendation         `json:"security"`
	AI               AIRecommendation               `json:"ai_infrastructure"`
}

type OSRecommendation struct {
	RecommendedOS       string              `json:"recommended_os"`
	SupportedStatus     string              `json:"supported_status"`
	Notes               []string            `json:"notes,omitempty"`
	PlatformSuitability PlatformSuitability `json:"platform_suitability"`
}

type PlatformSuitability struct {
	CurrentOSLocalAISuitability             string   `json:"current_os_local_ai_suitability"`
	CurrentOSProductionK8sSuitability       string   `json:"current_os_production_k8s_suitability"`
	CurrentOSProductionInferenceSuitability string   `json:"current_os_production_inference_suitability"`
	RecommendedProductionOS                 string   `json:"recommended_production_os"`
	RecommendedProductionPlatform           string   `json:"recommended_production_platform"`
	Notes                                   []string `json:"notes,omitempty"`
}

type KernelRecommendation struct {
	RecommendedVersionRange string            `json:"recommended_version_range"`
	KernelParameters        []string          `json:"kernel_parameters,omitempty"`
	SysctlSettings          map[string]string `json:"sysctl_settings,omitempty"`
	THPSetting              string            `json:"thp_setting,omitempty"`
	HugepagesGuidance       string            `json:"hugepages_guidance,omitempty"`
	SwapGuidance            string            `json:"swap_guidance,omitempty"`
	CPUGovernorGuidance     string            `json:"cpu_governor_guidance,omitempty"`
	NUMAGuidance            string            `json:"numa_guidance,omitempty"`
	IOMMUGuidance           string            `json:"iommu_guidance,omitempty"`
}

type GPURecommendation struct {
	RecommendedDriver                 string   `json:"recommended_driver,omitempty"`
	CUDAOrROCmOrMetalNotes            []string `json:"cuda_rocm_metal_notes,omitempty"`
	NvidiaContainerToolkitRecommended bool     `json:"nvidia_container_toolkit_recommended"`
	GPUOperatorRecommendation         string   `json:"gpu_operator_recommendation,omitempty"`
	MIGGuidance                       string   `json:"mig_guidance,omitempty"`
	PersistenceModeGuidance           string   `json:"persistence_mode_guidance,omitempty"`
}

type ContainerRuntimeRecommendation struct {
	RecommendedRuntime string   `json:"recommended_runtime"`
	ContainerdNotes    []string `json:"containerd_notes,omitempty"`
	DockerPodmanNotes  []string `json:"docker_podman_notes,omitempty"`
}

type KubernetesRecommendation struct {
	KubeletConfigRecommendations []string          `json:"kubelet_config_recommendations,omitempty"`
	CPUManagerPolicy             string            `json:"cpu_manager_policy,omitempty"`
	TopologyManagerPolicy        string            `json:"topology_manager_policy,omitempty"`
	MemoryManagerPolicy          string            `json:"memory_manager_policy,omitempty"`
	ReservedSystemCPUs           string            `json:"reserved_system_cpus,omitempty"`
	NodeLabels                   map[string]string `json:"node_labels,omitempty"`
	Taints                       []string          `json:"taints,omitempty"`
	RuntimeClassGuidance         string            `json:"runtime_class_guidance,omitempty"`
	DevicePluginGuidance         string            `json:"device_plugin_guidance,omitempty"`
	NodeFeatureDiscovery         string            `json:"node_feature_discovery_guidance,omitempty"`
	GPUFeatureDiscovery          string            `json:"gpu_feature_discovery_guidance,omitempty"`
}

type SecurityRecommendation struct {
	ProductionSafeDefaults []string `json:"production_safe_defaults,omitempty"`
	RiskyOptions           []string `json:"risky_options,omitempty"`
}

type AIRecommendation struct {
	RecommendedInferenceRuntimes []string `json:"recommended_inference_runtimes,omitempty"`
	WorkloadPlacementNotes       []string `json:"workload_placement_notes,omitempty"`
}
