package usecase

import "github.com/ai-node-doctor/ai-node-doctor/internal/collect"

func Evaluate(inv collect.SystemInventory) Result {
	var rows []Suitability
	if apple(inv) {
		rows = []Suitability{
			row("local-chatbot", 92, "Ollama/llama.cpp with Metal", "Excellent fit for interactive local chat with 7B/8B and quantized 14B models.", nil),
			row("rag-development", 90, "Ollama + Qdrant/Chroma", "Excellent local RAG development workstation.", nil),
			row("ai-coding-assistant", 90, "Ollama/llama.cpp with editor integration", "Excellent for local coding assistants with practical quantized models.", nil),
			row("agent-workflows", 78, "Ollama + local API services", "Good for single-user agent prototyping and tool workflows.", nil),
			row("local-api-prototyping", 78, "Ollama or llama.cpp server", "Good for local API prototypes, not production concurrency.", nil),
			row("small-team-shared-inference", 45, "Ollama/llama.cpp", "Possible for very small teams, but unified memory and thermals limit concurrency.", []string{"No CUDA", "Not designed for multi-user serving"}),
			row("production-multi-user-api", 30, "Linux NVIDIA + vLLM/TGI recommended", "Poor fit for production multi-user inference.", []string{"No CUDA production runtime ecosystem"}),
			row("production-kubernetes-gpu-serving", 5, "Linux NVIDIA Kubernetes", "Unsuitable as a production Kubernetes GPU serving node.", []string{"Apple GPU is not schedulable through Kubernetes GPU device plugins"}),
			row("fine-tuning-small-models", 55, "MLX/llama.cpp ecosystem", "Possible for small experiments, not a primary fine-tuning platform.", []string{"Limited unified memory"}),
			row("fine-tuning-large-models", 8, "Dedicated NVIDIA GPUs", "Unsuitable for large-model fine-tuning.", []string{"No CUDA", "Insufficient dedicated accelerator memory"}),
			row("batch-inference", 55, "Ollama/llama.cpp", "Possible for local batch jobs if latency is not critical.", []string{"Limited throughput"}),
			row("model-benchmarking", 74, "Ollama/llama.cpp/MLX", "Good for local Apple Silicon benchmarking, not CUDA production benchmarking.", nil),
		}
	} else if nvidia(inv) {
		rows = []Suitability{
			row("local-chatbot", 90, "Ollama/vLLM", "Excellent local chat and development platform.", nil),
			row("rag-development", 88, "Ollama/vLLM + vector database", "Excellent RAG development platform.", nil),
			row("ai-coding-assistant", 88, "Ollama/vLLM", "Excellent for coding assistant workloads.", nil),
			row("agent-workflows", 82, "vLLM/Ollama", "Good for agent workflow testing.", nil),
			row("local-api-prototyping", 85, "vLLM/TGI/Ollama", "Good API prototyping platform.", nil),
			row("small-team-shared-inference", 78, "vLLM/TGI", "Good for small shared inference if model fits VRAM.", nil),
			row("production-multi-user-api", 74, "vLLM/TGI", "Possible to good depending on GPU class and operational setup.", nil),
			row("production-kubernetes-gpu-serving", prodK8sScore(inv), "Kubernetes + NVIDIA GPU Operator", "Strong when Linux CRI and GPU components are present.", nil),
			row("fine-tuning-small-models", 72, "CUDA training stack", "Good for small fine-tuning jobs within VRAM.", nil),
			row("fine-tuning-large-models", 35, "multi-GPU NVIDIA training", "Poor unless multiple large GPUs are available.", []string{"Large fine-tuning requires more accelerator memory"}),
			row("batch-inference", 80, "vLLM/TGI", "Good for batch inference when model fits VRAM.", nil),
			row("model-benchmarking", 86, "vLLM/TGI/llama.cpp", "Excellent for CUDA production-style benchmarking.", nil),
		}
	} else {
		rows = []Suitability{
			row("local-chatbot", 45, "llama.cpp CPU", "Possible with small quantized models.", []string{"No supported accelerator detected"}),
			row("rag-development", 50, "CPU/Ollama if available", "Possible for development with small models.", nil),
			row("production-kubernetes-gpu-serving", 5, "Linux NVIDIA Kubernetes", "Unsuitable without a production GPU.", []string{"No production GPU detected"}),
		}
	}
	for i := range rows {
		rows[i].Rating = rating(rows[i].Score)
		rows[i].Recommended = rows[i].Score >= 70
	}
	return Result{UseCases: rows}
}

func row(name string, score int, runtime, reason string, blockers []string) Suitability {
	return Suitability{UseCase: name, Score: clamp(score), SuggestedRuntime: runtime, Reasoning: reason, Blockers: blockers}
}

func prodK8sScore(inv collect.SystemInventory) int {
	if inv.Runtime.SuitableForProductionK8sNode || inv.Runtime.KubernetesCRI.Available {
		return 88
	}
	return 68
}

func rating(score int) string {
	switch {
	case score >= 85:
		return "excellent"
	case score >= 70:
		return "good"
	case score >= 50:
		return "possible"
	case score >= 25:
		return "poor"
	default:
		return "unsuitable"
	}
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func apple(inv collect.SystemInventory) bool {
	for _, gpu := range inv.GPUs {
		if gpu.Vendor == "Apple" && gpu.MemoryType == "unified" {
			return true
		}
	}
	return false
}

func nvidia(inv collect.SystemInventory) bool {
	for _, gpu := range inv.GPUs {
		if gpu.Vendor == "NVIDIA" {
			return true
		}
	}
	return false
}
