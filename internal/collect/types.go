package collect

type SystemInventory struct {
	OS         OSInfo         `json:"os"`
	CPU        CPUInfo        `json:"cpu"`
	Memory     MemoryInfo     `json:"memory"`
	Disk       DiskInfo       `json:"disk"`
	GPUs       []GPUInfo      `json:"gpus"`
	Runtime    RuntimeInfo    `json:"runtime"`
	Kubernetes KubernetesInfo `json:"kubernetes"`
	Warnings   []string       `json:"warnings,omitempty"`
}

type OSInfo struct {
	Name              string `json:"name"`
	Distro            string `json:"distro,omitempty"`
	Version           string `json:"version,omitempty"`
	Architecture      string `json:"architecture"`
	KernelVersion     string `json:"kernel_version"`
	KernelCommandLine string `json:"kernel_command_line,omitempty"`
	CgroupsVersion    string `json:"cgroups_version,omitempty"`
	InitSystem        string `json:"init_system,omitempty"`
}

type CPUInfo struct {
	Vendor  string   `json:"vendor,omitempty"`
	Model   string   `json:"model,omitempty"`
	Sockets int      `json:"sockets,omitempty"`
	Cores   int      `json:"cores"`
	Threads int      `json:"threads"`
	Flags   []string `json:"flags,omitempty"`
}

type MemoryInfo struct {
	TotalBytes           uint64         `json:"total_bytes"`
	AvailableBytes       uint64         `json:"available_bytes,omitempty"`
	SwapTotalBytes       uint64         `json:"swap_total_bytes"`
	SwapUsedBytes        uint64         `json:"swap_used_bytes,omitempty"`
	TotalGiB             float64        `json:"total_gib"`
	AvailableGiB         *float64       `json:"available_gib,omitempty"`
	UsedGiB              float64        `json:"used_gib,omitempty"`
	SwapTotalGiB         float64        `json:"swap_total_gib"`
	SwapUsedGiB          float64        `json:"swap_used_gib,omitempty"`
	SwapEnabled          bool           `json:"swap_enabled"`
	MemoryPressure       MemoryPressure `json:"memory_pressure,omitempty"`
	UnifiedMemory        bool           `json:"unified_memory"`
	AvailableMemoryKnown bool           `json:"available_memory_known"`
}

type MemoryPressure struct {
	Status  string `json:"status"`
	Raw     string `json:"raw,omitempty"`
	Details string `json:"details,omitempty"`
}

type DiskInfo struct {
	RootFilesystem string `json:"root_filesystem,omitempty"`
	TotalBytes     uint64 `json:"total_bytes"`
	FreeBytes      uint64 `json:"free_bytes"`
	NVMeDetected   bool   `json:"nvme_detected"`
}

type GPUInfo struct {
	Vendor                   string   `json:"vendor,omitempty"`
	Model                    string   `json:"model,omitempty"`
	Count                    int      `json:"count"`
	VRAMBytes                uint64   `json:"vram_bytes,omitempty"`
	DedicatedVRAMGiB         float64  `json:"dedicated_vram_gib,omitempty"`
	SharedMemoryGiB          float64  `json:"shared_memory_gib,omitempty"`
	MemoryType               string   `json:"memory_type,omitempty"`
	AccelerationAPI          string   `json:"acceleration_api,omitempty"`
	ProductionK8sGPUSuitable bool     `json:"production_k8s_gpu_suitable"`
	Notes                    []string `json:"notes,omitempty"`
	DriverVersion            string   `json:"driver_version,omitempty"`
	CUDAAvailable            bool     `json:"cuda_available"`
	ROCmAvailable            bool     `json:"rocm_available"`
	MetalAvailable           bool     `json:"metal_available"`
	MIGSupport               string   `json:"mig_support,omitempty"`
	NVLinkInfo               string   `json:"nvlink_info,omitempty"`
}

type RuntimeInfo struct {
	Docker                          DockerRuntimeInfo          `json:"docker"`
	DockerDesktop                   DockerDesktopInfo          `json:"docker_desktop"`
	Containerd                      ContainerdInfo             `json:"containerd"`
	Podman                          PodmanRuntimeInfo          `json:"podman"`
	KubernetesCRI                   KubernetesCRIInfo          `json:"kubernetes_cri"`
	NvidiaContainerToolkit          NvidiaContainerToolkitInfo `json:"nvidia_container_toolkit"`
	DockerInstalled                 bool                       `json:"docker_installed"`
	DockerVersion                   string                     `json:"docker_version,omitempty"`
	DockerDesktopDetected           bool                       `json:"docker_desktop_detected"`
	ContainerdInstalled             bool                       `json:"containerd_installed"`
	ContainerdVersion               string                     `json:"containerd_version,omitempty"`
	ContainerdCRIAvailable          bool                       `json:"containerd_cri_available"`
	PodmanInstalled                 bool                       `json:"podman_installed"`
	PodmanVersion                   string                     `json:"podman_version,omitempty"`
	NvidiaContainerRuntimeInstalled bool                       `json:"nvidia_container_runtime_installed"`
	NvidiaContainerToolkitInstalled bool                       `json:"nvidia_container_toolkit_installed"`
	NvidiaRuntimeAvailable          bool                       `json:"nvidia_runtime_available"`
	SuitableForLocalDev             bool                       `json:"suitable_for_local_dev"`
	SuitableForProductionK8sNode    bool                       `json:"suitable_for_production_k8s_node"`
}

type DockerRuntimeInfo struct {
	Installed                    bool     `json:"installed"`
	Version                      string   `json:"version,omitempty"`
	SuitableForLocalDev          bool     `json:"suitable_for_local_dev"`
	SuitableForProductionK8sNode bool     `json:"suitable_for_production_k8s_node"`
	Notes                        []string `json:"notes,omitempty"`
}

type DockerDesktopInfo struct {
	Installed                    bool     `json:"installed"`
	Version                      string   `json:"version,omitempty"`
	SuitableForLocalDev          bool     `json:"suitable_for_local_dev"`
	SuitableForProductionK8sNode bool     `json:"suitable_for_production_k8s_node"`
	Notes                        []string `json:"notes,omitempty"`
}

type ContainerdInfo struct {
	Installed                    bool     `json:"installed"`
	Version                      string   `json:"version,omitempty"`
	SuitableForLocalDev          bool     `json:"suitable_for_local_dev"`
	SuitableForProductionK8sNode bool     `json:"suitable_for_production_k8s_node"`
	Notes                        []string `json:"notes,omitempty"`
}

type PodmanRuntimeInfo struct {
	Installed                    bool     `json:"installed"`
	Version                      string   `json:"version,omitempty"`
	SuitableForLocalDev          bool     `json:"suitable_for_local_dev"`
	SuitableForProductionK8sNode bool     `json:"suitable_for_production_k8s_node"`
	Notes                        []string `json:"notes,omitempty"`
}

type KubernetesCRIInfo struct {
	Available bool     `json:"available"`
	Socket    string   `json:"socket,omitempty"`
	Runtime   string   `json:"runtime,omitempty"`
	Notes     []string `json:"notes,omitempty"`
}

type NvidiaContainerToolkitInfo struct {
	Installed                    bool     `json:"installed"`
	Version                      string   `json:"version,omitempty"`
	SuitableForLocalDev          bool     `json:"suitable_for_local_dev"`
	SuitableForProductionK8sNode bool     `json:"suitable_for_production_k8s_node"`
	Notes                        []string `json:"notes,omitempty"`
}

type KubernetesInfo struct {
	KubectlInstalled             bool   `json:"kubectl_installed"`
	KubectlVersion               string `json:"kubectl_version,omitempty"`
	KubeletInstalled             bool   `json:"kubelet_installed"`
	KubeletVersion               string `json:"kubelet_version,omitempty"`
	KubeadmInstalled             bool   `json:"kubeadm_installed"`
	KubeadmVersion               string `json:"kubeadm_version,omitempty"`
	CrictlInstalled              bool   `json:"crictl_installed"`
	CrictlVersion                string `json:"crictl_version,omitempty"`
	NodeStatus                   string `json:"node_status,omitempty"`
	NvidiaDevicePluginDetected   bool   `json:"nvidia_device_plugin_detected"`
	GPUOperatorDetected          bool   `json:"gpu_operator_detected"`
	NodeFeatureDiscoveryDetected bool   `json:"node_feature_discovery_detected"`
}
