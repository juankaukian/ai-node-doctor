package capacity

import (
	"fmt"

	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
)

const GiB = 1024 * 1024 * 1024

func Estimate(inv collect.SystemInventory) CapacityResult {
	available, source := bestMemory(inv)
	result := CapacityResult{AcceleratorSource: source, AvailableBytes: available}
	models := []struct {
		name string
		b    int
	}{{"7B/8B", 8}, {"14B", 14}, {"32B", 32}, {"70B", 70}}
	quants := []struct {
		name     string
		bytesPer float64
	}{{"FP16", 2}, {"Q8", 1}, {"Q4", 0.5}}
	for _, m := range models {
		for _, q := range quants {
			required := EstimateMemoryBytes(m.b, q.bytesPer)
			class, perf, tps, use, caveats := assess(inv, source, m.b, q.name, required, available)
			result.Recommendations = append(result.Recommendations, ModelCapacityRecommendation{
				ModelClass:                    m.name,
				Quantization:                  q.name,
				ParametersBillions:            m.b,
				MemoryRequiredBytes:           required,
				AvailableMemoryBytes:          available,
				MemoryRequiredGiB:             float64(required) / GiB,
				AvailableMemoryGiB:            float64(available) / GiB,
				Classification:                class,
				Reasoning:                     fmt.Sprintf("%s %s requires about %.1f GiB including 20%% runtime/KV overhead; available %s is %.1f GiB.", m.name, q.name, float64(required)/GiB, source, float64(available)/GiB),
				ExpectedRuntimeFamily:         runtimeFamily(source, q.name),
				FitsInMemory:                  available >= required,
				ExpectedPerformance:           perf,
				EstimatedTokensPerSecondRange: tps,
				RecommendedUse:                use,
				Caveats:                       caveats,
			})
		}
	}
	return result
}

func EstimateMemoryBytes(parametersBillions int, bytesPerParameter float64) uint64 {
	base := float64(parametersBillions) * 1_000_000_000 * bytesPerParameter
	return uint64(base * 1.2)
}

func bestMemory(inv collect.SystemInventory) (uint64, string) {
	var vram uint64
	for _, gpu := range inv.GPUs {
		if gpu.MemoryType == "unified" {
			if inv.Memory.TotalBytes > 0 {
				return inv.Memory.TotalBytes, "unified memory"
			}
			if gpu.SharedMemoryGiB > 0 {
				return uint64(gpu.SharedMemoryGiB * GiB), "unified memory"
			}
		}
		count := gpu.Count
		if count == 0 {
			count = 1
		}
		vram += gpu.VRAMBytes * uint64(count)
	}
	if vram > 0 {
		return vram, "VRAM"
	}
	if inv.Memory.AvailableBytes > 0 {
		return inv.Memory.AvailableBytes, "RAM"
	}
	return inv.Memory.TotalBytes, "RAM"
}

func classify(required, available uint64) string {
	if available >= required*13/10 {
		return "excellent"
	}
	if available >= required {
		return "possible"
	}
	return "not recommended"
}

func assess(inv collect.SystemInventory, source string, params int, quant string, required, available uint64) (classification, performance, tps, use string, caveats []string) {
	if available < required {
		return "not recommended", "unusable", "not recommended", "Use a smaller or more quantized model.", []string{"Does not fit the selected memory budget with default overhead."}
	}
	headroom := float64(available) / float64(required)
	apple := source == "unified memory"
	nv := hasCUDA(inv)
	classification = "possible"
	performance = "moderate"
	tps = "usable"
	use = "experimentation and single-user workloads"
	if apple {
		switch {
		case params <= 8 && (quant == "Q4" || quant == "Q8"):
			classification, performance, tps, use = "excellent", "excellent", "20-60 tok/s heuristic", "interactive local chatbot, coding, and RAG development"
		case params <= 14 && quant != "FP16":
			classification, performance, tps, use = "good", "good", "8-25 tok/s heuristic", "local reasoning, coding, and RAG development"
		case params == 14:
			classification, performance, tps, use = "possible", "slow", "2-8 tok/s heuristic", "tight experimentation, not daily serving"
			caveats = append(caveats, "FP16 is memory-heavy on unified-memory Macs.")
		case params == 32 && quant == "Q4":
			classification, performance, tps, use = "possible", "moderate", "2-8 tok/s heuristic", "experimentation and local coding/reasoning, not multi-user serving"
			caveats = append(caveats, "Context length and other apps can push unified memory into pressure.")
		case params >= 70:
			classification, performance, tps, use = "not recommended", "slow", "not recommended", "Use a smaller model or a larger dedicated GPU system."
			caveats = append(caveats, "70B-class models are not practical on 32 GiB unified memory after context and runtime overhead.")
		}
		return
	}
	if nv {
		switch {
		case params <= 14 || (params <= 32 && quant == "Q4"):
			classification, performance, tps, use = "good", "good", "20-80 tok/s heuristic", "single-node inference with vLLM, TGI, Ollama, or llama.cpp"
			if headroom >= 1.3 {
				classification, performance = "excellent", "excellent"
			}
		case params >= 70:
			classification, performance, tps, use = "possible", "slow", "2-12 tok/s heuristic", "experimentation only unless using larger/multiple GPUs"
		}
		return
	}
	if headroom >= 1.3 {
		classification, performance = "good", "moderate"
	}
	return
}

func hasCUDA(inv collect.SystemInventory) bool {
	for _, gpu := range inv.GPUs {
		if gpu.CUDAAvailable || gpu.AccelerationAPI == "CUDA" {
			return true
		}
	}
	return false
}

func runtimeFamily(source, quant string) string {
	if source == "unified memory" {
		return "Ollama/llama.cpp with Metal"
	}
	if source == "VRAM" && quant == "FP16" {
		return "vLLM/TGI"
	}
	if source == "VRAM" {
		return "vLLM/Ollama/TGI"
	}
	return "llama.cpp/Ollama"
}
