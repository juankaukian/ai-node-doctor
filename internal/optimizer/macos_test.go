package optimizer

import (
	"testing"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
)

func TestMacOSOptimizerDoesNotEmitLinuxKernelParams(t *testing.T) {
	inv := collect.SystemInventory{OS: collect.OSInfo{Name: "macOS", Distro: "darwin", Architecture: "arm64"}, CPU: collect.CPUInfo{Vendor: "Apple", Model: "Apple M2 Max"}}
	got := Optimize(inv, RoleAIInferenceNode)
	if len(got.Kernel.KernelParameters) != 0 {
		t.Fatalf("expected no kernel params, got %+v", got.Kernel.KernelParameters)
	}
	if got.Kernel.THPSetting != "" {
		t.Fatalf("expected no THP recommendation, got %q", got.Kernel.THPSetting)
	}
	if got.Kernel.SysctlSettings != nil {
		t.Fatalf("expected no Linux sysctls, got %+v", got.Kernel.SysctlSettings)
	}
}
