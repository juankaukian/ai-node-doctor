package collect

import "runtime"

func Collect() (SystemInventory, error) {
	inv := SystemInventory{}
	var err error

	switch runtime.GOOS {
	case "linux":
		inv, err = collectLinux()
	case "darwin":
		inv, err = collectMacOS()
	default:
		inv.OS.Name = runtime.GOOS
		inv.OS.Architecture = runtime.GOARCH
		inv.Warnings = append(inv.Warnings, "unsupported OS: partial inventory only")
	}
	if err != nil {
		inv.Warnings = append(inv.Warnings, err.Error())
	}

	inv.GPUs = collectGPUs(runtime.GOOS)
	for i := range inv.GPUs {
		if inv.GPUs[i].MemoryType == "unified" && inv.GPUs[i].SharedMemoryGiB == 0 {
			inv.GPUs[i].SharedMemoryGiB = inv.Memory.TotalGiB
		}
	}
	inv.Runtime = collectRuntime()
	inv.Kubernetes = collectKubernetes()
	return inv, nil
}
