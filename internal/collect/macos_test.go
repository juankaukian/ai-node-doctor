package collect

import "testing"

func TestEstimateMacAvailableIncludesUsefulPages(t *testing.T) {
	vmstat := `Mach Virtual Memory Statistics: (page size of 16384 bytes)
Pages free:                               100.
Pages inactive:                           200.
Pages speculative:                         50.
Pages occupied by compressor:              25.`
	got := estimateMacAvailable(vmstat)
	want := uint64(350 * 16384)
	if got != want {
		t.Fatalf("got %d want %d", got, want)
	}
}

func TestParseMacMemoryPressure(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want string
	}{
		{"normal", "System-wide memory free percentage: 42%", "normal"},
		{"warning", "System-wide memory free percentage: 15%", "warning"},
		{"critical", "System-wide memory free percentage: 4%", "critical"},
		{"unknown", "The system has 34359738368 (2097152 pages with a page size of 16384).", "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseMacMemoryPressure(tc.out)
			if got.Status != tc.want {
				t.Fatalf("got %s want %s", got.Status, tc.want)
			}
		})
	}
}

func TestAppleSiliconGPUUsesUnifiedMemory(t *testing.T) {
	gpu := AppleSiliconGPU("Apple M2 Max", 32*bytesPerGiB)
	if gpu.VRAMBytes != 0 {
		t.Fatalf("expected no dedicated VRAM bytes, got %d", gpu.VRAMBytes)
	}
	if gpu.MemoryType != "unified" || gpu.AccelerationAPI != "Metal" {
		t.Fatalf("unexpected GPU representation: %+v", gpu)
	}
	if gpu.SharedMemoryGiB != 32 {
		t.Fatalf("expected 32 GiB shared memory, got %.1f", gpu.SharedMemoryGiB)
	}
	if gpu.ProductionK8sGPUSuitable {
		t.Fatal("Apple Silicon should not be production Kubernetes GPU suitable")
	}
}
