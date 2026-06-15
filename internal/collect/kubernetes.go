package collect

import "strings"

func collectKubernetes() KubernetesInfo {
	k := KubernetesInfo{}
	if out, ok := runReadOnly("kubectl", "version", "--client=true", "--output=yaml"); ok {
		k.KubectlInstalled = true
		k.KubectlVersion = firstLine(out)
	}
	if out, ok := runReadOnly("kubelet", "--version"); ok {
		k.KubeletInstalled = true
		k.KubeletVersion = out
	}
	if out, ok := runReadOnly("kubeadm", "version", "-o", "short"); ok {
		k.KubeadmInstalled = true
		k.KubeadmVersion = out
	}
	if out, ok := runReadOnly("crictl", "--version"); ok {
		k.CrictlInstalled = true
		k.CrictlVersion = out
	}
	if k.KubectlInstalled {
		if out, ok := runReadOnly("kubectl", "get", "nodes", "-o", "wide"); ok {
			k.NodeStatus = out
		}
		if out, ok := runReadOnly("kubectl", "get", "pods", "-A"); ok {
			lower := strings.ToLower(out)
			k.NvidiaDevicePluginDetected = strings.Contains(lower, "nvidia-device-plugin")
			k.GPUOperatorDetected = strings.Contains(lower, "gpu-operator")
			k.NodeFeatureDiscoveryDetected = strings.Contains(lower, "node-feature-discovery")
		}
	}
	return k
}

func firstLine(s string) string {
	lines := strings.Split(s, "\n")
	if len(lines) == 0 {
		return s
	}
	return strings.TrimSpace(lines[0])
}
