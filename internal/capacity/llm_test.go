package capacity

import (
	"testing"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
)

func TestEstimateMemoryBytes(t *testing.T) {
	got := EstimateMemoryBytes(7, 2)
	want := uint64(16_800_000_000)
	if got != want {
		t.Fatalf("got %d want %d", got, want)
	}
}

func TestClassify(t *testing.T) {
	if classify(10, 14) != "excellent" {
		t.Fatal("expected excellent")
	}
	if classify(10, 10) != "possible" {
		t.Fatal("expected possible")
	}
	if classify(10, 9) != "not recommended" {
		t.Fatal("expected not recommended")
	}
}

func TestCapacityUsesUnifiedMemory(t *testing.T) {
	res := Estimate(collect.SystemInventory{
		Memory: collect.MemoryInfo{TotalBytes: 32 * GiB, TotalGiB: 32, UnifiedMemory: true},
		GPUs:   []collect.GPUInfo{{Vendor: "Apple", MemoryType: "unified", SharedMemoryGiB: 32}},
	})
	if res.AcceleratorSource != "unified memory" {
		t.Fatalf("expected unified memory source, got %q", res.AcceleratorSource)
	}
	if res.AvailableBytes != 32*GiB {
		t.Fatalf("expected 32 GiB available, got %d", res.AvailableBytes)
	}
}

func TestM2MaxCapacityPerformanceGuidance(t *testing.T) {
	res := Estimate(collect.SystemInventory{
		Memory: collect.MemoryInfo{TotalBytes: 32 * GiB, TotalGiB: 32, UnifiedMemory: true},
		GPUs:   []collect.GPUInfo{{Vendor: "Apple", MemoryType: "unified", SharedMemoryGiB: 32}},
	})
	var q4_32, q4_70, q4_7 ModelCapacityRecommendation
	for _, r := range res.Recommendations {
		if r.ModelClass == "32B" && r.Quantization == "Q4" {
			q4_32 = r
		}
		if r.ModelClass == "70B" && r.Quantization == "Q4" {
			q4_70 = r
		}
		if r.ModelClass == "7B/8B" && r.Quantization == "Q4" {
			q4_7 = r
		}
	}
	if q4_32.Classification == "excellent" {
		t.Fatal("32B Q4 on 32 GiB Apple Silicon should not be excellent")
	}
	if q4_70.Classification != "not recommended" {
		t.Fatalf("70B Q4 should not be recommended, got %s", q4_70.Classification)
	}
	if q4_7.Classification != "excellent" && q4_7.Classification != "good" {
		t.Fatalf("7B Q4 should be strong, got %s", q4_7.Classification)
	}
}

func TestNvidia24GBStrongQuantizedRecommendations(t *testing.T) {
	res := Estimate(collect.SystemInventory{
		Memory: collect.MemoryInfo{TotalBytes: 64 * GiB, TotalGiB: 64},
		GPUs:   []collect.GPUInfo{{Vendor: "NVIDIA", MemoryType: "dedicated", VRAMBytes: 24 * GiB, DedicatedVRAMGiB: 24, CUDAAvailable: true, AccelerationAPI: "CUDA"}},
	})
	var q4_14 ModelCapacityRecommendation
	for _, r := range res.Recommendations {
		if r.ModelClass == "14B" && r.Quantization == "Q4" {
			q4_14 = r
		}
	}
	if q4_14.Classification != "excellent" && q4_14.Classification != "good" {
		t.Fatalf("expected strong 14B Q4 recommendation, got %+v", q4_14)
	}
}
